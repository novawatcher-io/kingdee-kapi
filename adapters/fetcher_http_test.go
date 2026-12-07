package adapters

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetcherHTTPRun(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/context/kapi/oauth2/getToken" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
			t.Fatalf("unexpected Content-Type: %q", got)
		}
		if got := r.Header.Get("access_token"); got != "test-token" {
			t.Errorf("access_token header = %q, want test-token", got)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["accountId"] != "dc-id" {
			t.Errorf("accountId = %q, want dc-id", body["accountId"])
		}
		_, _ = w.Write([]byte(`{"status":true}`))
	}))
	defer server.Close()
	fetcher, err := NewFetcherHTTP(server.URL+"/context/", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	_, err = fetcher.Run(
		context.Background(),
		"/kapi/oauth2/getToken",
		map[string]string{"accountId": "dc-id"},
		"test-token",
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestFetcherHTTPRejectsNon2xx(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "failure", http.StatusUnauthorized)
	}))
	defer server.Close()
	fetcher, err := NewFetcherHTTP(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fetcher.Run(context.Background(), "/kapi/oauth2/getToken", nil, ""); err == nil {
		t.Fatal("expected HTTP status error")
	}
}

func TestFetcherHTTPRunWithHeadersSetsIdentity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("x-acgw-identity"); got != "identity-value" {
			t.Errorf("x-acgw-identity header = %q, want identity-value", got)
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()

	fetcher, err := NewFetcherHTTP(server.URL, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	_, err = fetcher.RunWithHeaders(
		context.Background(),
		"/service",
		nil,
		"",
		http.Header{"x-acgw-identity": []string{"identity-value"}},
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewFetcherHTTPRejectsInvalidURL(t *testing.T) {
	if _, err := NewFetcherHTTP("/kapi", nil); err == nil {
		t.Fatal("expected invalid URL error")
	}
}
