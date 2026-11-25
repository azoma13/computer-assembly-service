package grpcserver

import (
	"strings"
	"time"
)

// Option — функция, применяющая настройки к Server.
type Option func(*Server)

// Port задаёт порт, на котором будет слушать gRPC-сервер.
func Port(port string) Option {
	return func(s *Server) {
		s.addr = ":" + strings.TrimPrefix(port, ":")
	}
}

// Addr задаёт адрес и порт, на котором будет слушать gRPC-сервер.
func Addr(addr string) Option {
	return func(s *Server) {
		s.addr = addr
	}
}

// ShutdownTimeout задаёт таймаут завершения работы gRPC-сервера.
func ShutdownTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = timeout
	}
}
