package api

import "context"

type Token interface {
	GetAccessToken() string
	GetTokenType() string
	GetRefreshToken() string
	GetScope() string
	GetExpiresIn() int64
	GetIDToken() string
	GetIDTokenExpires() int64
	GetLanguage() string
}

// TokenRequest 包含获取 access_token 所需的凭据。
// ClientSecret 会放在请求 Body 中发送；应使用 HTTPS 并妥善保护该密钥。
type TokenRequest interface {
	GetClientID() string
	GetClientSecret() string
	GetUsername() string
	GetAccountID() string
	GetLanguage() string
	GetXAcgwIdentity() string
}

type Session interface {
	GetAccessToken(ctx context.Context) (Token, error)
}
