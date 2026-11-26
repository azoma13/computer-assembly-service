package zerologger

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// maxLogBody — лимит байт тела ответа
const maxLogBody = 2 * 1024 // 2KB

// responseWriter оборачивает http.ResponseWriter, чтобы перехватывать статус и тело ответа.
type responseWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
	body        bytes.Buffer
	maxBody     int
}

// newResponseWriter создаёт новый responseWriter, оборачивая http.ResponseWriter.
func newResponseWriter(w http.ResponseWriter, maxBody int) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
		maxBody:        maxBody,
	}
}

// WriteHeader фиксирует статус ответа и передаёт его нижележащему writer.
func (rw *responseWriter) WriteHeader(code int) {
	if rw.wroteHeader {
		return // защита от повторного WriteHeader
	}
	rw.wroteHeader = true
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Write фиксирует тело ответа (до maxBody байт) и передаёт его нижележащему writer
func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	if n := rw.maxBody - rw.body.Len(); n > 0 {
		if len(b) < n {
			n = len(b)
		}
		rw.body.Write(b[:n])
	}
	return rw.ResponseWriter.Write(b)
}

// Flush реализует http.Flusher, позволяя сбрасывать буферизированные данные в клиент.
func (rw *responseWriter) Flush() {
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Hijack реализует http.Hijacker (WebSocket, HTTP/2).
func (rw *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := rw.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, errors.New("zerologger: underlying ResponseWriter does not support http.Hijacker")
}

func (rw *responseWriter) Unwrap() http.ResponseWriter { return rw.ResponseWriter }

// LoggerMiddleware возвращает middleware для логирования HTTP-запросов и ответов.
func LoggerMiddleware(log *zerolog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		logger := log.With().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Str("remote_addr", r.RemoteAddr).
			Str("user_agent", r.UserAgent()).
			Logger()

		// TODO: Отключите захват тела запроса по умолчанию и передавайте идентификатор запроса (request ID) в логи gRPC.
		rw := newResponseWriter(w, maxLogBody)

		defer func() {
			if rec := recover(); rec != nil {
				logger.Error().
					Interface("panic", rec).
					Str("stack", string(debug.Stack())).
					Msg("recovered from panic")
				if !rw.wroteHeader {
					http.Error(rw, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}

			level := zerolog.InfoLevel
			switch {
			case rw.statusCode >= 500:
				level = zerolog.ErrorLevel
			case rw.statusCode >= 400:
				level = zerolog.WarnLevel
			}

			evt := logger.WithLevel(level).
				Int("status", rw.statusCode).
				Dur("duration", time.Since(start))
			if rw.body.Len() > 0 {
				evt = evt.Str("response_body", rw.body.String())
			}
			evt.Msg("request completed")
		}()

		next.ServeHTTP(rw, r)
	})
}

// UnaryLoggerInterceptor возвращает gRPC-перехватчик, логирующий каждый unary-вызов.
// Он логирует начало и завершение вызова, а также ошибки.
func UnaryLoggerInterceptor(log *zerolog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		start := time.Now()

		logger := log.With().
			Str("method", info.FullMethod).
			Str("remote_addr", peerAddr(ctx)).
			Logger()

		logger.Debug().Interface("request", req).Msg("gRPC request payload")

		resp, err := handler(ctx, req)
		dur := time.Since(start)

		if err != nil {
			code := codes.Unknown
			if st, ok := status.FromError(err); ok {
				code = st.Code()
			}
			logger.WithLevel(levelForCode(code)).
				Err(err).
				Dur("duration", dur).
				Str("status_code", code.String()).
				Msg("gRPC request failed")
			return resp, err
		}

		logger.Info().
			Dur("duration", dur).
			Str("status_code", codes.OK.String()).
			Msg("gRPC request completed")
		return resp, nil
	}
}

// StreamLoggerInterceptor возвращает gRPC-перехватчик, логирующий каждый stream-вызов.
// Он логирует начало и завершение стрима, а также ошибки.
func StreamLoggerInterceptor(log *zerolog.Logger) grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		start := time.Now()

		logger := log.With().
			Str("method", info.FullMethod).
			Str("remote_addr", peerAddr(ss.Context())).
			Logger()

		err := handler(srv, ss)
		dur := time.Since(start)

		if err != nil {
			code := codes.Unknown
			if st, ok := status.FromError(err); ok {
				code = st.Code()
			}
			logger.WithLevel(levelForCode(code)).
				Err(err).
				Dur("duration", dur).
				Str("status_code", code.String()).
				Msg("gRPC stream failed")
			return err
		}

		logger.Info().
			Dur("duration", dur).
			Str("status_code", codes.OK.String()).
			Msg("gRPC stream completed")
		return nil
	}
}

// levelForCode возвращает уровень логирования для gRPC-кода состояния.
//
//	Коды 4xx логируются как Warn, остальные как Error.
func levelForCode(code codes.Code) zerolog.Level {
	switch code {
	case codes.InvalidArgument, codes.NotFound, codes.AlreadyExists,
		codes.PermissionDenied, codes.Unauthenticated, codes.FailedPrecondition,
		codes.Canceled, codes.OutOfRange, codes.ResourceExhausted:
		return zerolog.WarnLevel
	default:
		return zerolog.ErrorLevel
	}
}

// peerAddr извлекает адрес клиента из контекста gRPC.
func peerAddr(ctx context.Context) string {
	if p, ok := peer.FromContext(ctx); ok {
		return p.Addr.String()
	}
	return "unknown"
}
