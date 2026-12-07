package client

import (
	"encoding/json"
	"fmt"
	"kingdee-kapi/pkg/util"
)

// TokenRequest 包含获取 access_token 所需的凭据。
// ClientSecret 会放在请求 Body 中发送；应使用 HTTPS 并妥善保护该密钥。
type TokenRequest struct {
	ClientID      string `json:"client_id"`
	ClientSecret  string `json:"client_secret"`
	Username      string `json:"username"`
	AccountID     string `json:"accountId"`
	Language      string `json:"language,omitempty"`
	XAcgwIdentity string `json:"x_acgw_identity,omitempty"`
}

func (t *TokenRequest) GetClientID() string {
	return t.ClientID
}
func (t *TokenRequest) GetClientSecret() string {
	return t.ClientSecret
}
func (t *TokenRequest) GetUsername() string {
	return t.Username
}
func (t *TokenRequest) GetAccountID() string {
	return t.AccountID
}
func (t *TokenRequest) GetLanguage() string {
	return t.Language
}

func (t *TokenRequest) GetXAcgwIdentity() string {
	return t.XAcgwIdentity
}

// Token 表示 getToken 返回的令牌数据，过期时间单位为毫秒。
type Token struct {
	AccessToken    string `json:"access_token"`
	TokenType      string `json:"token_type"`
	RefreshToken   string `json:"refresh_token"`
	Scope          string `json:"scope"`
	ExpiresIn      int64  `json:"expires_in"`
	IDToken        string `json:"id_token"`
	IDTokenExpires int64  `json:"id_token_expires_in"`
	Language       string `json:"language"`
}

// UnmarshalJSON 兼容以 JSON 数字或字符串编码的过期时间字段；
// 金蝶不同服务端版本及文档示例中都出现过这两种格式。
func (t *Token) UnmarshalJSON(data []byte) error {
	var raw struct {
		AccessToken    string          `json:"access_token"`
		TokenType      string          `json:"token_type"`
		RefreshToken   string          `json:"refresh_token"`
		Scope          string          `json:"scope"`
		ExpiresIn      json.RawMessage `json:"expires_in"`
		IDToken        string          `json:"id_token"`
		IDTokenExpires json.RawMessage `json:"id_token_expires_in"`
		Language       string          `json:"language"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	expires, err := util.ParseInt64(raw.ExpiresIn)
	if err != nil {
		return fmt.Errorf("expires_in: %w", err)
	}
	idExpires, err := util.ParseInt64(raw.IDTokenExpires)
	if err != nil {
		return fmt.Errorf("id_token_expires_in: %w", err)
	}
	*t = Token{
		AccessToken: raw.AccessToken, TokenType: raw.TokenType,
		RefreshToken: raw.RefreshToken, Scope: raw.Scope,
		ExpiresIn: expires, IDToken: raw.IDToken,
		IDTokenExpires: idExpires, Language: raw.Language,
	}
	return nil
}

func (t *Token) GetAccessToken() string {
	return t.AccessToken
}

func (t *Token) GetTokenType() string {
	return t.TokenType
}

func (t *Token) GetRefreshToken() string {
	return t.RefreshToken
}

func (t *Token) GetScope() string {
	return t.Scope
}

func (t *Token) GetExpiresIn() int64 {
	return t.ExpiresIn
}

func (t *Token) GetIDToken() string {
	return t.IDToken
}

func (t *Token) GetIDTokenExpires() int64 {
	return t.IDTokenExpires
}

func (t *Token) GetLanguage() string {
	return t.Language
}
