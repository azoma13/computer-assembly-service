package grpcserver

import (
	"context"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
)

const (
	defaultAddr            = ":50051"
	defaultShutdownTimeout = 5 * time.Second
)

// Server обёртка над grpc.Server с поддержкой graceful shutdown.
type Server struct {
	grpcServer *grpc.Server
	notify     chan error
	lis        net.Listener
	addr       string

	shutdownTimeout time.Duration
}

// New создаёт новый экземпляр gRPC-сервера.
func New(grpcSrv *grpc.Server, opts ...Option) (*Server, error) {
	s := &Server{
		grpcServer:      grpcSrv,
		addr:            defaultAddr,
		shutdownTimeout: defaultShutdownTimeout,
		notify:          make(chan error, 1),
	}

	for _, opt := range opts {
		opt(s)
	}

	lc := net.ListenConfig{}
	lis, err := lc.Listen(context.Background(), "tcp", s.addr)
	if err != nil {
		return nil, fmt.Errorf("grpcserver - failed to listen on %s: %w", s.addr, err)
	}
	s.lis = lis

	s.start()

	return s, nil
}

// Notify возвращает канал, по которому приходят фатальные ошибки сервера.
func (s *Server) Notify() <-chan error {
	return s.notify
}

// Shutdown выполняет корректную остановку сервера с заданным таймаутом.
func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	done := make(chan struct{})
	var err error

	go func() {
		s.grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		s.grpcServer.Stop()
		err = ctx.Err()
	}

	<-s.notify
	return err
}

// start запускает gRPC-сервер в фоновой горутине.
func (s *Server) start() {
	go func() {
		defer close(s.notify)
		if err := s.grpcServer.Serve(s.lis); err != nil {
			if err != grpc.ErrServerStopped {
				s.notify <- err
			}
		}
	}()
}
