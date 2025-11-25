package auth

import (
	"context"
	"time"

	"golang.org/x/oauth2"
	models "thugcorp.io/alpaca/models/user"
)

type authService struct {
	auth oauth2.Config
}

type AuthService interface {
	BuildAuthURL(req *models.BuildAuthURLRequest) string
	ExchangeCodeForToken(ctx context.Context, code string) (*oauth2.Token, error)
}

func NewAuthService(auth oauth2.Config) AuthService {
	return &authService{
		auth: auth,
	}
}

func (a *authService) BuildAuthURL(req *models.BuildAuthURLRequest) string {
	authURL := a.auth.AuthCodeURL(req.State,
		oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("redirect_uri", req.RedirectURI),
		oauth2.SetAuthURLParam("scope", joinScopes(req.Scope)),
		oauth2.SetAuthURLParam("env", req.Env),
	)
	return authURL
}

func joinScopes(scopes []string) string {
	var scopeStr string
	for _, s := range scopes {
		scopeStr += s + " "
	}
	return scopeStr[:len(scopeStr)-1]
}


func (a *authService) ExchangeCodeForToken(ctx context.Context, code string) (*oauth2.Token, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	token, err := a.auth.Exchange(ctx, code)
	if err != nil {
		return nil, err
	}
	return token, nil
}
