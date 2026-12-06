package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"kingdee-kapi/pkg/api"
	"kingdee-kapi/pkg/core"
	"kingdee-kapi/pkg/util"
	"strings"
	"sync"
	"time"
)

type session struct {
	sessionMu    sync.Mutex
	session      *accessTokenSession
	sessionInput api.TokenRequest
	c            *Client
	nonce        func() (string, error)
	now          func() time.Time
}

func newSession(c *Client) api.Session {
	return &session{
		sessionInput: &TokenRequest{},
		now:          time.Now,
		nonce:        util.RandomNonce,
		c:            c,
	}
}

func (s *session) validateTokenRequest(input api.TokenRequest) error {
	if strings.TrimSpace(input.GetClientID()) == "" {
		return errors.New("client_id, client_secret, username, and accountId are required")
	}
	if input.GetClientSecret() == "" {
		return errors.New("client_id, client_secret, username, and accountId are required")
	}
	if strings.TrimSpace(input.GetUsername()) == "" {
		return errors.New("client_id, client_secret, username, and accountId are required")
	}
	if strings.TrimSpace(input.GetAccountID()) == "" {
		return errors.New("client_id, client_secret, username, and accountId are required")
	}
	return nil
}

// GetAccessToken 返回当前会话令牌；令牌缺失或临近过期时会调用增强型认证接口重新获取。
// 重新获取时会生成 nonce 和 UTC 时间戳。金蝶接受与服务端时间相差不超过五分钟的时间戳，
// 且该接口每分钟最多调用 30 次。
func (s *session) GetAccessToken(ctx context.Context, input api.TokenRequest) (api.Token, error) {
	if s == nil {
		return nil, errors.New("kingdee client is nil")
	}

	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()

	if err := s.validateTokenRequest(input); err != nil {
		return nil, err
	}

	if s.session == nil || s.sessionInput != input {
		s.sessionInput = input
		s.session = &accessTokenSession{
			client: s.c,
			input:  input,
			now:    s.now,
		}
		s.c.core.SetSession(s.session)
	}

	data, err := s.c.core.GetSessionData(ctx)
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

func (s *session) requestAccessToken(ctx context.Context, requestCore *core.Core, input api.TokenRequest) (api.Token, error) {
	nonce, err := s.nonce()
	if err != nil {
		return nil, fmt.Errorf("generate token nonce: %w", err)
	}

	body := struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
		Username     string `json:"username"`
		AccountID    string `json:"accountId"`
		Language     string `json:"language,omitempty"`
		Nonce        string `json:"nonce"`
		Timestamp    string `json:"timestamp"`
	}{
		ClientID:     input.GetClientID(),
		ClientSecret: input.GetClientSecret(),
		Username:     input.GetUsername(),
		AccountID:    input.GetAccountID(),
		Language:     input.GetLanguage(),
		Nonce:        nonce,
		Timestamp:    s.now().UTC().Format("2006-01-02T15:04:05.000Z"),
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
