package rpc

import (
	"context"
	"errors"
	"fmt"
	"net"
)

type Code int

const (
	CodeOK Code = iota
	CodeUnauthenticated
)

type statusError struct {
	code Code
	msg  string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("rpc error: code=%d msg=%s", e.code, e.msg)
}

func StatusUnauthenticated(msg string) error {
	return &statusError{code: CodeUnauthenticated, msg: msg}
}

func CodeOf(err error) Code {
	var se *statusError
	if errors.As(err, &se) {
		return se.code
	}
	return CodeOK
}

type UnaryHandler func(context.Context, interface{}) (interface{}, error)

type UnaryServerInfo struct {
	FullMethod string
}

type UnaryServerInterceptor func(context.Context, interface{}, *UnaryServerInfo, UnaryHandler) (interface{}, error)

type ServerOption func(*Server)

type MethodDesc struct {
	MethodName string
	Handler    UnaryHandler
}

type ServiceDesc struct {
	ServiceName string
	Methods     []MethodDesc
}

type Server struct {
	unaryInterceptor UnaryServerInterceptor
	services         []ServiceDesc
}

func NewServer(opts ...ServerOption) *Server {
	srv := &Server{}
	for _, opt := range opts {
		opt(srv)
	}
	return srv
}

func (s *Server) RegisterService(desc *ServiceDesc, _ interface{}) {
	if desc != nil {
		s.services = append(s.services, *desc)
	}
}

func (s *Server) Serve(_ net.Listener) error {
	return nil
}

func (s *Server) GracefulStop() {}

func UnaryInterceptor(interceptor UnaryServerInterceptor) ServerOption {
	return func(s *Server) {
		s.unaryInterceptor = interceptor
	}
}

func (s *Server) InvokeUnary(ctx context.Context, info *UnaryServerInfo, req interface{}, handler UnaryHandler) (interface{}, error) {
	if s.unaryInterceptor != nil {
		return s.unaryInterceptor(ctx, req, info, handler)
	}
	return handler(ctx, req)
}

type Metadata map[string][]string

type metadataKey struct{}

func MetadataFromIncomingContext(ctx context.Context) (Metadata, bool) {
	md, ok := ctx.Value(metadataKey{}).(Metadata)
	return md, ok
}

func NewIncomingContext(ctx context.Context, md Metadata) context.Context {
	return context.WithValue(ctx, metadataKey{}, md)
}

func (m Metadata) Get(key string) []string {
	if m == nil {
		return nil
	}
	return m[key]
}
