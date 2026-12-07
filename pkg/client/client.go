// Package client 提供面向调用方的金蝶 OpenAPI 操作。
package client

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"kingdee-kapi/pkg/api"
	"kingdee-kapi/pkg/core"
)

const getTokenPath = "/kapi/oauth2/getToken"

// Client 提供金蝶 OpenAPI 操作。
type Client struct {
	core    *core.Core
	input   api.TokenRequest
	session api.Session
	mtx     sync.Mutex
}

// New 使用传入的 Core 创建客户端。
func New(c *core.Core, input api.TokenRequest) (*Client, error) {
	if c == nil {
		return nil, errors.New("core is required")
	}
	return &Client{
		core:  c,
		input: input,
	}, nil
}

// Call 使用当前令牌调用任意苍穹 OpenAPI 服务。
// 如果令牌缺失或临近过期，Core 会先通过 getToken 重新获取。
func (c *Client) Call(ctx context.Context, servicePath string, params any) ([]byte, error) {
	if c == nil {
		return nil, errors.New("Kingdee client is nil")
	}

	c.ensureSession()

	return c.core.Call(ctx, servicePath, params)
}

// CallWithHeaders 使用当前令牌调用苍穹 OpenAPI 服务，并附加调用方提供的请求头。
func (c *Client) CallWithHeaders(ctx context.Context, servicePath string, params any, headers http.Header) ([]byte, error) {
	if c == nil {
		return nil, errors.New("Kingdee client is nil")
	}

	c.ensureSession()

	return c.core.CallWithHeaders(ctx, servicePath, params, headers)
}

func (c *Client) ensureSession() {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	if c.session == nil && hasTokenRequest(c.input) {
		c.session = newSession(c, c.input)
	}
}

func hasTokenRequest(input api.TokenRequest) bool {
	if input == nil {
		return false
	}
	return input.GetClientID() != "" || input.GetClientSecret() != "" || input.GetUsername() != "" || input.GetAccountID() != ""
}

func (c *Client) requestAccessToken(ctx context.Context, requestCore *core.Core) (api.Token, error) {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	var s *session
	var ok bool
	if c.session == nil {
		c.session = newSession(c, c.input)
	}
	s, ok = c.session.(*session)
	if !ok {
		return nil, errors.New("session convert error")
	}
	return s.requestAccessToken(ctx, requestCore, c.input)
}

func (c *Client) GetSession() api.Session {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	if c.session == nil {
		c.session = newSession(c, c.input)
	}
	return c.session
}
