package authv1

import (
	context "context"

	"github.com/fedlify/fedlify-backend/internal/pkg/rpc"
)

type LoginURLRequest struct {
	RedirectUri   string `json:"redirect_uri,omitempty"`
	CodeChallenge string `json:"code_challenge,omitempty"`
}

type LoginURLResponse struct {
	Url string `json:"url,omitempty"`
}

type OAuthCallbackRequest struct {
	State string `json:"state,omitempty"`
	Code  string `json:"code,omitempty"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	ExpiresIn    int64  `json:"expires_in,omitempty"`
}

type UserProfile struct {
	Id       string `json:"id,omitempty"`
	Email    string `json:"email,omitempty"`
	Name     string `json:"name,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
	Provider string `json:"provider,omitempty"`
}

type WhoAmIResponse struct {
	User *UserProfile `json:"user,omitempty"`
}

type AuthServiceServer interface {
	LoginURL(context.Context, *LoginURLRequest) (*LoginURLResponse, error)
	OAuthCallback(context.Context, *OAuthCallbackRequest) (*TokenPair, error)
	WhoAmI(context.Context, *WhoAmIRequest) (*WhoAmIResponse, error)
}

type WhoAmIRequest struct{}

func RegisterAuthServiceServer(s *rpc.Server, srv AuthServiceServer) {
	s.RegisterService(&rpc.ServiceDesc{
		ServiceName: "fedlify.auth.v1.AuthService",
		Methods: []rpc.MethodDesc{
			{
				MethodName: "LoginURL",
				Handler: func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.LoginURL(ctx, req.(*LoginURLRequest))
				},
			},
			{
				MethodName: "OAuthCallback",
				Handler: func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.OAuthCallback(ctx, req.(*OAuthCallbackRequest))
				},
			},
			{
				MethodName: "WhoAmI",
				Handler: func(ctx context.Context, req interface{}) (interface{}, error) {
					return srv.WhoAmI(ctx, req.(*WhoAmIRequest))
				},
			},
		},
	}, srv)
}
