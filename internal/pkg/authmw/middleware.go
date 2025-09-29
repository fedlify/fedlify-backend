package authmw

import (
	"context"
	"strings"
	"time"

	"github.com/fedlify/fedlify-backend/internal/pkg/jwtutil"
	"github.com/fedlify/fedlify-backend/internal/pkg/rpc"
)

type Claims struct {
	UserID    string `json:"sub"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	ExpiresAt int64  `json:"exp"`
}

func UnaryServerInterceptor(signingKey []byte) rpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *rpc.UnaryServerInfo, handler rpc.UnaryHandler) (interface{}, error) {
		md, ok := rpc.MetadataFromIncomingContext(ctx)
		if !ok {
			return nil, rpc.StatusUnauthenticated("missing metadata")
		}
		vals := md.Get("authorization")
		if len(vals) == 0 {
			return nil, rpc.StatusUnauthenticated("missing authorization")
		}
		token := strings.TrimPrefix(vals[0], "Bearer ")
		if token == "" {
			return nil, rpc.StatusUnauthenticated("missing bearer token")
		}
		claims := &Claims{}
		if err := jwtutil.ParseHS256(token, claims, signingKey); err != nil {
			return nil, rpc.StatusUnauthenticated("invalid token")
		}
		if claims.ExpiresAt > 0 && time.Unix(claims.ExpiresAt, 0).Before(time.Now()) {
			return nil, rpc.StatusUnauthenticated("token expired")
		}
		ctx = context.WithValue(ctx, ctxKey{}, claims)
		return handler(ctx, req)
	}
}

func FromContext(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(ctxKey{}).(*Claims)
	return claims, ok
}

type ctxKey struct{}
