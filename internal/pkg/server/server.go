package server

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/fedlify/fedlify-backend/internal/pkg/rpc"
)

type GRPCServer struct {
	Server   *rpc.Server
	Listener net.Listener
}

func NewGRPCServer(port int, opts ...rpc.ServerOption) (*GRPCServer, error) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	return &GRPCServer{Server: rpc.NewServer(opts...), Listener: lis}, nil
}

func (s *GRPCServer) Start() error {
	return s.Server.Serve(s.Listener)
}

func (s *GRPCServer) Shutdown() {
	s.Server.GracefulStop()
}

type HTTPServer struct {
	Server *http.Server
}

func NewHTTPServer(port int, handler http.Handler) *HTTPServer {
	return &HTTPServer{Server: &http.Server{Addr: fmt.Sprintf(":%d", port), Handler: handler}}
}

func (s *HTTPServer) Start() error {
	return s.Server.ListenAndServe()
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.Server.Shutdown(ctx)
}
