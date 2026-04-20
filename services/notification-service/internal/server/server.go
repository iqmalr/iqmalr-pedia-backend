package server

import (
	"net/http"
)

// Server wraps the standard http.Server for graceful shutdown support.
type Server struct {
	*http.Server
}

// New constructs a Server bound to addr with the given handler.
func New(handler http.Handler, addr string) *Server {
	return &Server{
		Server: &http.Server{
			Addr:    addr,
			Handler: handler,
		},
	}
}
