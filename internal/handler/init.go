package handler

import (
	"net"

	"github.com/OhmSuphanat/go-pgpool/internal/core/port"
)

type handler struct {
	Listener net.Listener
}

func New(listener net.Listener) port.Handler {
	return &handler{
		Listener: listener,
	}
}
