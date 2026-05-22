package server

import (
	"crypto/tls"
	"time"
	"net/http"
)

type Server struct {
	Addr			string
	Handler			http.Handler
	ReadTimeout		time.Duration
	WriteTimout		time.Duration
	IdleTimeout		time.Duration
	MaxHeaderBytes	int
	TLSConfig		*tls.Config
}