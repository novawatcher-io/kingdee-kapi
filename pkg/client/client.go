// Package client 提供面向调用方的金蝶 OpenAPI 操作。
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"kingdee-kapi/pkg/core"
	"kingdee-kapi/pkg/util"
)

const getTokenPath = "/kapi/oauth2/getToken"

// Client 提供金蝶 OpenAPI 操作。
type Client struct {
	core         *core.Core
	now          func() time.Time
	nonce        func() (string, error)
	sessionMu    sync.Mutex
	sessionInput TokenRequest
	session      *accessTokenSession
}

// New 使用传入的 Core 创建客户端。
func New(c *core.Core) (*Client, error) {
	if c == nil {
		return nil, errors.New("core is required")
	}
	return &Client{core: c, now: time.Now, nonce: util.RandomNonce}, nil
}

// TokenRequest 包含获取 access_token 所需的凭据。
// ClientSecret 会放在请求 Body 中发送；应使用 HTTPS 并妥善保护该密钥。
type TokenRequest struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	Username     string `json:"username"`
	AccountID    string `json:"accountId"`
	Language     string `json:"language,omitempty"`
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

// APIError 表示金蝶 API 返回的失败响应。
type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("Kingdee API error %s", e.Code)
	}
	return fmt.Sprintf("Kingdee API error %s: %s", e.Code, e.Message)
}

// GetAccessToken 返回当前会话令牌；令牌缺失或临近过期时会调用增强型认证接口重新获取。
// 重新获取时会生成 nonce 和 UTC 时间戳。金蝶接受与服务端时间相差不超过五分钟的时间戳，
// 且该接口每分钟最多调用 30 次。
func (c *Client) GetAccessToken(ctx context.Context, input TokenRequest) (*Token, error) {
	if c == nil {
		return nil, errors.New("Kingdee client is nil")
	}

	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()

	if err := validateTokenRequest(input); err != nil {
		return nil, err
	}

	if c.session == nil || c.sessionInput != input {
		c.sessionInput = input
		c.session = &accessTokenSession{client: c, input: input}
		c.core.SetSession(c.session)
	}

	data, err := c.core.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}

	token, ok := data.Payload.(*Token)
	if !ok || token == nil {
		return nil, errors.New("session did not contain token response data")
	}

	tokenCopy := *token
	return &tokenCopy, nil
}

// Call 使用当前令牌调用任意苍穹 OpenAPI 服务。
// 如果令牌缺失或临近过期，Core 会先通过 getToken 重新获取。
func (c *Client) Call(ctx context.Context, servicePath string, params any) ([]byte, error) {
	if c == nil {
		return nil, errors.New("Kingdee client is nil")
	}

	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()

	return c.core.Call(ctx, servicePath, params)
}

type accessTokenSession struct {
	client *Client
	input  TokenRequest
	mu     sync.RWMutex
	data   *core.SessionData
}

func (s *accessTokenSession) GetSession() (*core.SessionData, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.data == nil {
		return nil, errors.New("access token is not loaded")
	}
	data := *s.data
	return &data, nil
}

func (s *accessTokenSession) RefreshSession(ctx context.Context, requestCore *core.Core) error {
	token, err := s.client.requestAccessToken(ctx, requestCore, s.input)
	if err != nil {
		return err
	}

	data := &core.SessionData{
		AccessToken: token.AccessToken,
		ExpiresAt:   s.client.now().Add(time.Duration(token.ExpiresIn) * time.Millisecond),
		Payload:     token,
	}

	s.mu.Lock()
	s.data = data
	s.mu.Unlock()
	return nil
}

func validateTokenRequest(input TokenRequest) error {
	if strings.TrimSpace(input.ClientID) == "" {
		return errors.New("client_id, client_secret, username, and accountId are required")
	}
	if input.ClientSecret == "" {
		return errors.New("client_id, client_secret, username, and accountId are required")
	}
	if strings.TrimSpace(input.Username) == "" {
		return errors.New("client_id, client_secret, username, and accountId are required")
	}
	if strings.TrimSpace(input.AccountID) == "" {
		return errors.New("client_id, client_secret, username, and accountId are required")
	}
	return nil
}

func (c *Client) requestAccessToken(ctx context.Context, requestCore *core.Core, input TokenRequest) (*Token, error) {
	nonce, err := c.nonce()
	if err != nil {
		return nil, fmt.Errorf("generate token nonce: %w", err)
	}

	body := struct {
		TokenRequest
		Nonce     string `json:"nonce"`
		Timestamp string `json:"timestamp"`
	}{
		TokenRequest: input,
		Nonce:        nonce,
		Timestamp:    c.now().UTC().Format("2006-01-02T15:04:05.000Z"),
	}

	response, err := requestCore.Request(ctx, getTokenPath, body)
	if err != nil {
		return nil, fmt.Errorf("get access token: %w", err)
	}

	var envelope struct {
		Data      json.RawMessage `json:"data"`
		ErrorCode string          `json:"errorCode"`
		Message   string          `json:"message"`
		Status    bool            `json:"status"`
	}
	if err := json.Unmarshal(response, &envelope); err != nil {
		return nil, fmt.Errorf("decode getToken response: %w", err)
	}

	errorCodeIsFailure := envelope.ErrorCode != "" && envelope.ErrorCode != "0"
	if !envelope.Status || errorCodeIsFailure {
		return nil, &APIError{Code: envelope.ErrorCode, Message: envelope.Message}
	}

	var token Token
	if err := json.Unmarshal(envelope.Data, &token); err != nil {
		return nil, fmt.Errorf("decode getToken data: %w", err)
	}
	if token.AccessToken == "" {
		return nil, errors.New("getToken response did not contain access_token")
	}

	return &token, nil
}
