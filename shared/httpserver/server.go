package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	defaultReadTimeout       = 5 * time.Second // таймаут чтения запроса
	defaultWriteTimeout      = 5 * time.Second // таймаут записи ответа
	defaultAddr              = ":80"           // адрес и порт сервера
	defaultShutdownTimeout   = 3 * time.Second // таймаут закрытия сервера
	defaultReadHeaderTimeout = 3 * time.Second // таймаут чтения заголовков запроса
	defaultIdleTimeout       = time.Minute     // таймаут бездействия соединения
)

type Server struct {
	server          *http.Server  // http.Server, который оборачивается
	notify          chan error    // канал уведомлений о критических ошибках сервера
	done            chan struct{} // канал уведомлений о завершении работы сервера
	shutdownTimeout time.Duration // таймаут завершения работы сервера
	stopOnce        sync.Once     // защита от повторного вызова Shutdown
}

// New создаёт и возвращает новый экземпляр Server, оборачивающий http.Handler.
// Параметры сервера задаются через опции Option.
func New(handler http.Handler, opts ...Option) *Server {
	httpServer := &http.Server{
		Handler:           handler,
		ReadTimeout:       defaultReadTimeout,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		WriteTimeout:      defaultWriteTimeout,
		IdleTimeout:       defaultIdleTimeout,
		Addr:              defaultAddr,
	}

	s := &Server{
		server:          httpServer,
		notify:          make(chan error, 1),
		done:            make(chan struct{}),
		shutdownTimeout: defaultShutdownTimeout,
	}
	for _, opt := range opts {
		opt(s)
	}
	s.start()
	return s
}

// start запускает сервер в отдельной горутине и обрабатывает ошибки.
func (s *Server) start() {
	go func() {
		defer close(s.done)
		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			select {
			case s.notify <- err:
			default:
			}
		}
	}()
}

// Notify возвращает канал уведомлений о критических ошибках сервера.
func (s *Server) Notify() <-chan error { return s.notify }

// Shutdown завершает работу сервера с таймаутом.
// Если сервер уже завершил работу, возвращается nil.
func (s *Server) Shutdown() error {
	var err error
	s.stopOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
		defer cancel()
		if shutErr := s.server.Shutdown(ctx); shutErr != nil {
			err = fmt.Errorf("httpserver: shutdown: %w", shutErr)
		}
		<-s.done
		close(s.notify)
	})
	return err
}
