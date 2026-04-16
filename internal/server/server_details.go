package server

import (
	"net/http"
	"time"
)

type Server struct {
	Addr			string
	Handler			Handler
	ReadTimeout		time.Duration
	WriteTimout		time.Duration
	IdleTimeout		time.Duration
	MaxHeaderBytes	int
	TLSConfig		*tls.Config
}