package kapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClientGetsTokenAndCallsService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("request method = %q, want POST", r.Method)
		}

		switch r.URL.Path {
		case "/kapi/oauth2/getToken":
			if got := r.Header.Get("access_token"); got != "" {
				t.Errorf("getToken request unexpectedly carried access_token %q", got)
			}

			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode getToken request: %v", err)
			}
			if got := body["client_id"]; got != "app-id" {
				t.Errorf("client_id = %v, want app-id", got)
			}

			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"data": {
					"access_token": "test-access-token",
					"token_type": "Bearer",
					"expires_in": 3600000
				},
				"errorCode": "0",
				"message": "",
				"status": true
			}`))

		case "/service/example":
			if got := r.Header.Get("access_token"); got != "test-access-token" {
				t.Errorf("business request access_token = %q, want test-access-token", got)
			}
			if got := r.Header.Get("Idempotency-Key"); got != "request-123" {
				t.Errorf("Idempotency-Key = %q, want request-123", got)
			}
			if got := r.Header.Get("x-acgw-identity"); got != "identity-value" {
				t.Errorf("x-acgw-identity = %q, want identity-value", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"result":"ok"}`))

		default:
			t.Errorf("unexpected request path %q", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, &TokenRequest{
		ClientID:     "app-id",
		ClientSecret: "app-secret",
		Username:     "operator",
		AccountID:    "data-center",
	}, server.Client())
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	token, err := client.GetSession().GetAccessToken(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if token.GetAccessToken() != "test-access-token" {
		t.Fatalf("access token = %q, want test-access-token", token.GetAccessToken())
	}

	response, err := client.CallWithHeaders(
		ctx,
		"/service/example",
		map[string]any{"id": 1},
		http.Header{
			"Idempotency-Key": []string{"request-123"},
			"X-Acgw-Identity": []string{"identity-value"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if string(response) != `{"result":"ok"}` {
		t.Fatalf("service response = %s, want {\"result\":\"ok\"}", response)
	}
}

func TestNewClientRejectsInvalidURL(t *testing.T) {
	if _, err := NewClient("/kapi", &TokenRequest{
		ClientID:     "app-id",
		ClientSecret: "app-secret",
		Username:     "operator",
		AccountID:    "data-center",
	}, nil); err == nil {
		t.Fatal("expected invalid base URL error")
	}
}
