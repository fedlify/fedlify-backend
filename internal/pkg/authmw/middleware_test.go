package authmw

import (
	"context"
	"testing"
	"time"

	"github.com/fedlify/fedlify-backend/internal/pkg/jwtutil"
	"github.com/fedlify/fedlify-backend/internal/pkg/rpc"
)

func TestUnaryServerInterceptorValidToken(t *testing.T) {
	key := []byte("secret")
	token, err := jwtutil.SignHS256(map[string]interface{}{
		"sub":   "user-1",
		"email": "user@example.com",
		"exp":   time.Now().Add(time.Minute).Unix(),
	}, key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	interceptor := UnaryServerInterceptor(key)
	md := rpc.Metadata{"authorization": {"Bearer " + token}}
	ctx := rpc.NewIncomingContext(context.Background(), md)
	handlerCalled := false
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		handlerCalled = true
		claims, ok := FromContext(ctx)
		if !ok {
			t.Fatalf("claims missing")
		}
		if claims.UserID != "user-1" {
			t.Fatalf("unexpected user id: %s", claims.UserID)
		}
		return "ok", nil
	}
	info := &rpc.UnaryServerInfo{FullMethod: "/fedlify.auth.v1.AuthService/WhoAmI"}
	if _, err := interceptor(ctx, nil, info, handler); err != nil {
		t.Fatalf("interceptor returned error: %v", err)
	}
	if !handlerCalled {
		t.Fatalf("handler not invoked")
	}
}

func TestUnaryServerInterceptorMissingMetadata(t *testing.T) {
	interceptor := UnaryServerInterceptor([]byte("secret"))
	info := &rpc.UnaryServerInfo{FullMethod: "test"}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) { return nil, nil }
	_, err := interceptor(context.Background(), nil, info, handler)
	if err == nil {
		t.Fatalf("expected error")
	}
	if code := rpc.CodeOf(err); code != rpc.CodeUnauthenticated {
		t.Fatalf("expected unauthenticated, got %v", code)
	}
}
