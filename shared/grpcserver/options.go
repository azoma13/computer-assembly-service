package grpcserver

import "time"

// Option определяет функцию для конфигурации Server.
type Option func(*Server)

// Port задаёт порт для прослушивания.
func Port(port string) Option {
	return func(s *Server) {
		s.addr = ":" + port
	}
}

// Addr задаёт полный адрес прослушивания (например, ":50051" или "0.0.0.0:50051").
func Addr(addr string) Option {
	return func(s *Server) {
		s.addr = addr
	}
}

// ShutdownTimeout устанавливает таймаут graceful остановки.
func ShutdownTimeout(d time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = d
	}
}
