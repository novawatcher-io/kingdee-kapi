package core

import (
	"context"
	"errors"
	"testing"
	"time"
)

type testFetcher struct {
	path   string
	params any
	token  string
}

func (f *testFetcher) Run(_ context.Context, path string, params any, token string) ([]byte, error) {
	f.path, f.params, f.token = path, params, token
	return []byte("response"), nil
}

type testSession struct {
	data      *SessionData
	refreshed int
}

func (s *testSession) GetSession() (*SessionData, error) { return s.data, nil }

func (s *testSession) RefreshSession(_ context.Context, _ *Core) error {
	s.refreshed++
	s.data = &SessionData{AccessToken: "new-token", ExpiresAt: time.Now().Add(time.Hour)}
	return nil
}

func TestCallRefreshesExpiredSessionAndUsesToken(t *testing.T) {
	fetcher := &testFetcher{}
	core, err := New(fetcher)
	if err != nil {
		t.Fatal(err)
	}
	session := &testSession{data: &SessionData{AccessToken: "old-token", ExpiresAt: time.Now().Add(-time.Second)}}
	core.SetSession(session)

	params := map[string]string{"key": "value"}
	got, err := core.Call(context.Background(), "/service", params)
	if err != nil {
		t.Fatal(err)
	}
	responseIsCorrect := string(got) == "response"
	requestIsCorrect := fetcher.path == "/service" && fetcher.params != nil
	tokenIsCorrect := fetcher.token == "new-token"
	sessionWasRefreshedOnce := session.refreshed == 1
	callIsInvalid := !responseIsCorrect || !requestIsCorrect || !tokenIsCorrect || !sessionWasRefreshedOnce
	if callIsInvalid {
		t.Fatalf(
			"unexpected call: response=%q path=%q params=%v token=%q refreshed=%d",
			got,
			fetcher.path,
			fetcher.params,
			fetcher.token,
			session.refreshed,
		)
	}
}

func TestGetSessionDataUsesFreshSessionWithoutRefresh(t *testing.T) {
	fetcher, _ := New(&testFetcher{})
	session := &testSession{data: &SessionData{AccessToken: "cached-token", ExpiresAt: time.Now().Add(time.Hour)}}
	fetcher.SetSession(session)
	data, err := fetcher.GetSessionData(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if data.AccessToken != "cached-token" || session.refreshed != 0 {
		t.Fatalf("unexpected session: token=%q refreshed=%d", data.AccessToken, session.refreshed)
	}
}

func TestGetSessionDataReturnsRefreshError(t *testing.T) {
	fetcher, _ := New(&testFetcher{})
	session := &failingSession{err: errors.New("network error")}
	fetcher.SetSession(session)
	if _, err := fetcher.GetSessionData(context.Background()); err == nil {
		t.Fatal("expected refresh error")
	}
}

type failingSession struct{ err error }

func (s *failingSession) GetSession() (*SessionData, error)           { return nil, nil }
func (s *failingSession) RefreshSession(context.Context, *Core) error { return s.err }

func TestNewRequiresFetcher(t *testing.T) {
	if _, err := New(nil); err == nil {
		t.Fatal("expected missing fetcher error")
	}
}
