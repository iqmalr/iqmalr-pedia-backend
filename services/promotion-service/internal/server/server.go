package server

import (
	"net/http"
)

type Server struct {
	*http.Server
}

func New(handler http.Handler, addr string) *Server {
	return &Server{
		Server: &http.Server{
			Addr:    addr,
			Handler: handler,
		},
	}
}
