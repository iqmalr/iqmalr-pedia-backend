package server

import (
	"net/http"
)

// Server wraps the standard http.Server to allow graceful shutdown.
type Server struct {
	*http.Server
}

// New constructs a Server with the given handler and listening address.
func New(handler http.Handler, addr string) *Server {
	return &Server{
		Server: &http.Server{
			Addr:    addr,
			Handler: handler,
		},
	}
}
