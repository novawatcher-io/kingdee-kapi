// Package client 提供面向调用方的金蝶 OpenAPI 操作。
package client

import (
	"context"
	"errors"
	"kingdee-kapi/pkg/api"
	"sync"

	"kingdee-kapi/pkg/core"
)

const getTokenPath = "/kapi/oauth2/getToken"

// Client 提供金蝶 OpenAPI 操作。
type Client struct {
	core    *core.Core
	session api.Session
	mtx     sync.Mutex
}

// New 使用传入的 Core 创建客户端。
func New(c *core.Core) (*Client, error) {
	if c == nil {
		return nil, errors.New("core is required")
	}
	return &Client{
		core: c,
	}, nil
}

// Call 使用当前令牌调用任意苍穹 OpenAPI 服务。
// 如果令牌缺失或临近过期，Core 会先通过 getToken 重新获取。
func (c *Client) Call(ctx context.Context, servicePath string, params any) ([]byte, error) {
	if c == nil {
		return nil, errors.New("Kingdee client is nil")
	}

	c.mtx.Lock()
	defer c.mtx.Unlock()

	return c.core.Call(ctx, servicePath, params)
}

func (c *Client) requestAccessToken(ctx context.Context, requestCore *core.Core, input api.TokenRequest) (api.Token, error) {
	c.mtx.Lock()
	defer c.mtx.Unlock()
	var s *session
	var ok bool
	if c.session == nil {
		c.session = newSession(c)
	}
	s, ok = c.session.(*session)
	if !ok {
		return nil, errors.New("session convert error")
	}
	return s.requestAccessToken(ctx, requestCore, input)
}

func (c *Client) GetSession() api.Session {
	if c.session == nil {
		c.session = newSession(c)
	}
	return c.session
}
