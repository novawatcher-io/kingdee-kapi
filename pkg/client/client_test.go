package client

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"kingdee-kapi/pkg/core"
)

type fakeFetcher struct {
	path        string
	params      any
	accessToken string
	paths       []string
	tokens      []string
	result      []byte
	err         error
}

func newFakeFetcher(result []byte) *fakeFetcher {
	return &fakeFetcher{
		paths:  []string{},
		tokens: []string{},
		result: result,
	}
}

func newTestClient(t *testing.T, fetcher core.Fetcher) *Client {
	t.Helper()
	requestCore, err := core.New(fetcher)
	if err != nil {
		t.Fatal(err)
	}
	client, err := New(requestCore)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func (f *fakeFetcher) Run(_ context.Context, path string, params any, accessToken string) ([]byte, error) {
	f.path, f.params = path, params
	f.accessToken = accessToken
	f.paths = append(f.paths, path)
	f.tokens = append(f.tokens, accessToken)
	return f.result, f.err
}

func TestGetAccessToken(t *testing.T) {
	response := []byte(`{
		"data": {
			"access_token": "token-value",
			"token_type": "Bearer",
			"expires_in": "7199000",
			"id_token_expires_in": 7198000
		},
		"errorCode": "0",
		"message": "",
		"status": true
	}`)
	fetcher := newFakeFetcher(response)
	client := newTestClient(t, fetcher)
	client.now = func() time.Time {
		return time.Date(2026, 12, 5, 8, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	}
	client.nonce = func() (string, error) { return "test-nonce", nil }

	token, err := client.GetAccessToken(context.Background(), TokenRequest{
		ClientID:     "app-id",
		ClientSecret: "secret",
		Username:     "operator",
		AccountID:    "dc-id",
		Language:     "zh_CN",
	})
	if err != nil {
		t.Fatal(err)
	}
	if fetcher.path != getTokenPath {
		t.Fatalf("path = %q, want %q", fetcher.path, getTokenPath)
	}
	body, err := json.Marshal(fetcher.params)
	if err != nil {
		t.Fatal(err)
	}
	var params map[string]any
	if err := json.Unmarshal(body, &params); err != nil {
		t.Fatal(err)
	}
	if _, ok := params["TokenRequest"]; ok {
		t.Fatalf("request body unexpectedly contains nested TokenRequest: %s", body)
	}
	for key, want := range map[string]string{
		"client_id": "app-id", "client_secret": "secret",
		"username": "operator", "accountId": "dc-id",
		"language": "zh_CN", "nonce": "test-nonce",
		"timestamp": "2026-12-05T00:00:00.000Z",
	} {
		if got, ok := params[key].(string); !ok || got != want {
			t.Errorf("%s = %v, want %q", key, params[key], want)
		}
	}
	tokenIsCorrect := token.AccessToken == "token-value"
	tokenTypeIsCorrect := token.TokenType == "Bearer"
	expiryIsCorrect := token.ExpiresIn == 7199000 && token.IDTokenExpires == 7198000
	tokenResponseIsInvalid := !tokenIsCorrect || !tokenTypeIsCorrect || !expiryIsCorrect
	if tokenResponseIsInvalid {
		t.Fatalf("unexpected token: %+v", token)
	}
	if fetcher.accessToken != "" {
		t.Fatalf("getToken bootstrap request unexpectedly carried access_token %q", fetcher.accessToken)
	}
	client.session.data.ExpiresAt = time.Now().Add(time.Hour)
	if _, err := client.Call(context.Background(), "/biz/service", map[string]any{"id": 1}); err != nil {
		t.Fatal(err)
	}
	if fetcher.path != "/biz/service" || fetcher.accessToken != "token-value" {
		t.Fatalf("business request did not use cached session: path=%q token=%q", fetcher.path, fetcher.accessToken)
	}
	client.now = time.Now
	client.session.data.ExpiresAt = time.Now().Add(-time.Second)
	if _, err := client.Call(context.Background(), "/biz/service", map[string]any{"id": 2}); err != nil {
		t.Fatal(err)
	}
	refreshSequenceIsCorrect := len(fetcher.paths) == 4 &&
		fetcher.paths[2] == getTokenPath &&
		fetcher.paths[3] == "/biz/service" &&
		fetcher.tokens[3] == "token-value"
	if !refreshSequenceIsCorrect {
		t.Fatalf(
			"expired session was not refreshed before the business request: paths=%v tokens=%v",
			fetcher.paths,
			fetcher.tokens,
		)
	}
}

func TestGetAccessTokenReturnsKingdeeError(t *testing.T) {
	response := []byte(`{
		"data": null,
		"errorCode": "401",
		"message": "invalid application",
		"status": false
	}`)
	fetcher := newFakeFetcher(response)
	client := newTestClient(t, fetcher)
	client.nonce = func() (string, error) { return "nonce", nil }
	_, err := client.GetAccessToken(context.Background(), TokenRequest{
		ClientID: "id", ClientSecret: "secret", Username: "user", AccountID: "account",
	})
	containsExpectedError := err != nil &&
		strings.Contains(err.Error(), "401") &&
		strings.Contains(err.Error(), "invalid application")
	if !containsExpectedError {
		t.Fatalf("expected Kingdee API error, got %v", err)
	}
}

func TestGetAccessTokenRequiresCredentials(t *testing.T) {
	client := newTestClient(t, &fakeFetcher{})
	if _, err := client.GetAccessToken(context.Background(), TokenRequest{}); err == nil {
		t.Fatal("expected missing credentials error")
	}
}

func TestNewRequiresFetcher(t *testing.T) {
	if _, err := New(nil); err == nil {
		t.Fatal("expected missing core error")
	}
}
