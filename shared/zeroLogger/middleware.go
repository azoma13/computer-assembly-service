package zeroLogger

import (
	"bytes"
	"context"
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{ResponseWriter: w}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	_, err := rw.body.Write(b)
	if err != nil {
		return 0, err
	}

	return rw.ResponseWriter.Write(b)
}

func LoggerMiddleware(log *zerolog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		logger := log.With().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Str("remote_addr", r.RemoteAddr).
			Str("user_agent", r.UserAgent()).Logger()

		responseWriter := newResponseWriter(w)

		defer func() {
			if rec := recover(); rec != nil {
				log.Error().Interface("panic", rec).Msg("recovered from panic")
				if responseWriter.statusCode == 0 {
					http.Error(responseWriter, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)

					return
				}
			}
			level := zerolog.InfoLevel
			if responseWriter.statusCode >= 400 {
				level = zerolog.ErrorLevel
			}
			logger.WithLevel(level).
				Int("status", responseWriter.statusCode).
				Dur("duration", time.Since(start)).
				Str("response_body", responseWriter.body.String()).
				Msg("request completed")
		}()

		next.ServeHTTP(responseWriter, r)
	})
}

// UnaryLoggerInterceptor возвращает gRPC-перехватчик, логирующий каждый unary-вызов.
func UnaryLoggerInterceptor(log *zerolog.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		start := time.Now()

		logger := log.With().
			Str("method", info.FullMethod).
			Str("remote_addr", peerAddr(ctx)).
			Interface("request", req).
			Logger()

		resp, err := handler(ctx, req)
		if err != nil {
			code := codes.Unknown
            if st, ok := status.FromError(err); ok {
                code = st.Code()
            }

            logger.Error().
                Err(err).
                Dur("duration", time.Since(start)).
                Int("status_code", int(code)).
                Msg("gRPC request failed")

			return resp, err
		}

		logger.Info().
			Dur("duration", time.Since(start)).
			Str("status_code", status.Code(err).String()).
			Msg("gRPC request completed")

		return resp, err
	}
}

// peerAddr извлекает адрес клиента из контекста.
func peerAddr(ctx context.Context) string {
	if p, ok := peer.FromContext(ctx); ok {
		return p.Addr.String()
	}
	return "unknown"
}
