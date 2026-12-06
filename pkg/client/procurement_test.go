package client

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"kingdee-kapi/pkg/core"
)

type procurementTestFetcher struct {
	path   string
	params any
	token  string
	result []byte
	err    error
}

func (f *procurementTestFetcher) Run(_ context.Context, path string, params any, token string) ([]byte, error) {
	f.path, f.params, f.token = path, params, token
	return f.result, f.err
}

type procurementTestSession struct{}

func (procurementTestSession) GetSession() (*core.SessionData, error) {
	return &core.SessionData{
		AccessToken: "test-token",
		ExpiresAt:   time.Now().Add(time.Hour),
	}, nil
}

func (procurementTestSession) RefreshSession(context.Context, *core.Core) error {
	return errors.New("unexpected session refresh")
}

func TestProcurementGetPurchaseApplyBillList(t *testing.T) {
	wantResponse := []byte(`{"data":[{"billno":"CGSQ-001"}]}`)
	fetcher := &procurementTestFetcher{result: wantResponse}
	requestCore, err := core.New(fetcher)
	if err != nil {
		t.Fatal(err)
	}
	requestCore.SetSession(procurementTestSession{})
	procurementClient := newProcurement(&Client{core: requestCore})
	params := map[string]any{
		"page":     1,
		"pageSize": 20,
		"filter":   map[string]any{"billno": "CGSQ-001"},
	}

	got, err := procurementClient.GetPurchaseApplyBillList(context.Background(), params)
	if err != nil {
		t.Fatalf("GetPurchaseApplyBillList() error = %v", err)
	}
	if string(got) != string(wantResponse) {
		t.Fatalf("response = %s, want %s", got, wantResponse)
	}
	if fetcher.path != getPurchaseApplyBillListPath {
		t.Errorf("request path = %q, want %q", fetcher.path, getPurchaseApplyBillListPath)
	}
	if fetcher.token != "test-token" {
		t.Errorf("access token = %q, want %q", fetcher.token, "test-token")
	}
	gotJSON, err := json.Marshal(fetcher.params)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("request params = %s, want %s", gotJSON, wantJSON)
	}
}
