package client

import (
	"context"
	"errors"
	"kingdee-kapi/pkg/api"
	"kingdee-kapi/pkg/core"
	"sync"
	"time"
)

type accessTokenSession struct {
	client *Client
	input  api.TokenRequest
	mu     sync.RWMutex
	data   *core.SessionData
	now    func() time.Time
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
	token, err := s.client.requestAccessToken(ctx, requestCore)
	if err != nil {
		return err
	}

	data := &core.SessionData{
		AccessToken: token.GetAccessToken(),
		ExpiresAt:   s.now().Add(time.Duration(token.GetExpiresIn()) * time.Millisecond),
		Payload:     token,
	}

	s.mu.Lock()
	s.data = data
	s.mu.Unlock()
	return nil
}

func (s *accessTokenSession) GetTokenRequest() api.TokenRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.input
}
