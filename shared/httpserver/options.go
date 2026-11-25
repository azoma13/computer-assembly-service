package httpserver

import (
	"net"
	"time"
)

// Option — функция, применяющая настройки к Server.
type Option func(*Server)

// Port задаёт порт, на котором будет слушать сервер.
func Port(port string) Option {
	return func(s *Server) {
		s.server.Addr = net.JoinHostPort("", port)
	}
}

// Addr задаёт адрес и порт, на котором будет слушать сервер.
func Addr(addr string) Option {
	return func(s *Server) {
		s.server.Addr = addr
	}
}

// ReadTimeout задаёт таймаут чтения запроса.
func ReadTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.ReadTimeout = timeout
	}
}

// ReadHeaderTimeout задаёт таймаут чтения заголовков запроса.
func ReadHeaderTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.ReadHeaderTimeout = timeout
	}
}

// WriteTimeout задаёт таймаут записи ответа.
func WriteTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.WriteTimeout = timeout
	}
}

// IdleTimeout задаёт таймаут бездействия соединения.
func IdleTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.server.IdleTimeout = timeout
	}
}

// ShutdownTimeout задаёт таймаут завершения работы сервера.
func ShutdownTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = timeout
	}
}
