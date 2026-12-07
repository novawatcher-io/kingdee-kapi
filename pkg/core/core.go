// Package core 协调 client 与底层传输实现之间的请求调用。
package core

import (
	"context"
	"errors"
	"fmt"
	"kingdee-kapi/pkg/api"
	"net/http"
	"sync"
	"time"
)

// Session 定义令牌会话的读取与刷新行为。
type Session interface {
	GetSession() (*SessionData, error)
	RefreshSession(context.Context, *Core) error
	GetTokenRequest() api.TokenRequest
}

// SessionData 保存 access_token 及其过期时间，Payload 可保存上层需要的令牌响应。
type SessionData struct {
	AccessToken string
	ExpiresAt   time.Time
	Payload     any
}

// Core 协调会话令牌、令牌刷新和底层服务请求。
type Core struct {
	fetcher Fetcher
	session Session
	mu      sync.Mutex
}

// New 使用传入的 Fetcher 创建 Core。
func New(fetcher Fetcher) (*Core, error) {
	if fetcher == nil {
		return nil, errors.New("fetcher is required")
	}
	return &Core{
		fetcher: fetcher,
	}, nil
}

// SetSession 设置负责获取和刷新令牌的会话实现。
func (c *Core) SetSession(session Session) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.session = session
	c.mu.Unlock()
}

// GetSessionData 返回当前令牌；令牌缺失或将在 30 秒内过期时会先刷新。
func (c *Core) GetSessionData(ctx context.Context) (*SessionData, error) {
	if c == nil {
		return nil, errors.New("core is nil")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.session == nil {
		return nil, errors.New("session is undefined")
	}

	data, err := c.session.GetSession()
	tokenIsPresent := data != nil && data.AccessToken != ""
	tokenExpiresAfterRefreshWindow := tokenIsPresent && data.ExpiresAt.After(time.Now().Add(30*time.Second))
	if err == nil && tokenExpiresAfterRefreshWindow {
		return data, nil
	}

	if err := c.session.RefreshSession(ctx, c); err != nil {
		return nil, fmt.Errorf("refresh access token: %w", err)
	}

	data, err = c.session.GetSession()
	if err != nil {
		return nil, fmt.Errorf("get refreshed session: %w", err)
	}
	if data == nil || data.AccessToken == "" {
		return nil, errors.New("refreshed session did not contain access_token")
	}

	return data, nil
}

// Request 通过底层 Fetcher 直接发送请求，不读取或附加当前会话令牌。
// 用于 getToken 等认证引导请求。
func (c *Core) Request(ctx context.Context, servicePath string, params any) ([]byte, error) {
	if c == nil || c.fetcher == nil {
		return nil, errors.New("core fetcher is undefined")
	}
	return c.fetcher.Run(ctx, servicePath, params, "", c.session.GetTokenRequest())
}

// Call 获取当前会话令牌后调用指定服务，并返回原始响应内容。
func (c *Core) Call(ctx context.Context, servicePath string, params any) ([]byte, error) {
	if c == nil || c.fetcher == nil {
		return nil, errors.New("core fetcher is undefined")
	}

	data, err := c.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}

	request := c.session.GetTokenRequest()

	return c.fetcher.Run(ctx, servicePath, params, data.AccessToken, request)
}

// CallWithHeaders 获取当前会话令牌后调用指定服务，并附加调用方提供的请求头。
func (c *Core) CallWithHeaders(ctx context.Context, servicePath string, params any, headers http.Header) ([]byte, error) {
	if c == nil || c.fetcher == nil {
		return nil, errors.New("core fetcher is undefined")
	}

	data, err := c.GetSessionData(ctx)
	if err != nil {
		return nil, err
	}

	fetcher, ok := c.fetcher.(HeaderFetcher)
	if !ok {
		return nil, errors.New("core fetcher does not support custom headers")
	}
	return fetcher.RunWithHeaders(ctx, servicePath, params, data.AccessToken, headers)
}
