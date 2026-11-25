package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"google.golang.org/grpc"
)

const (
	defaultAddr            = ":50051"
	defaultShutdownTimeout = 5 * time.Second
)

// Server обёртка над grpc.Server с поддержкой graceful shutdown.
type Server struct {
	grpcServer      *grpc.Server
	lis             net.Listener
	notify          chan error
	done            chan struct{}
	addr            string
	shutdownTimeout time.Duration
	startOnce       sync.Once
	stopOnce        sync.Once
}

// New создаёт новый экземпляр gRPC-сервера.
func New(grpcSrv *grpc.Server, opts ...Option) (*Server, error) {
	if grpcSrv == nil {
		return nil, errors.New("grpcserver: grpc.Server must not be nil")
	}
	s := &Server{
		grpcServer:      grpcSrv,
		addr:            defaultAddr,
		shutdownTimeout: defaultShutdownTimeout,
		notify:          make(chan error, 1),
		done:            make(chan struct{}),
	}
	for _, opt := range opts {
		opt(s)
	}
	lis, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", s.addr)
	if err != nil {
		return nil, fmt.Errorf("grpcserver: listen %s: %w", s.addr, err)
	}
	s.lis = lis
	return s, nil
}

func (s *Server) Addr() net.Addr { return s.lis.Addr() }

// Notify возвращает канал, по которому приходят фатальные ошибки сервера.
func (s *Server) Notify() <-chan error { return s.notify }

// Shutdown корректно останавливает сервер.
func (s *Server) Shutdown() error {
	var err error
	s.startOnce.Do(func() {
		_ = s.lis.Close()
		close(s.done)
	})

	s.stopOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
		defer cancel()

		stopped := make(chan struct{})
		go func() {
			s.grpcServer.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
		case <-ctx.Done():
			s.grpcServer.Stop()
			err = fmt.Errorf("grpcserver: graceful stop timeout: %w", ctx.Err())
		}
		<-s.done
		close(s.notify)
	})
	return err
}

// Start запускает serve в фоновой горутине.
func (s *Server) Start() {
	s.startOnce.Do(func() {
		go func() {
			defer close(s.done)
			if err := s.grpcServer.Serve(s.lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
				select {
				case s.notify <- err:
				default:
				}
			}
		}()
	})
}
