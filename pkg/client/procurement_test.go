package client

import (
	"context"
	"encoding/json"
	"errors"
	"kingdee-kapi/pkg/api"
	"kingdee-kapi/pkg/model/request"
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

func (f *procurementTestFetcher) Run(_ context.Context, path string, params any, token string, input api.TokenRequest) ([]byte, error) {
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

func (procurementTestSession) GetTokenRequest() api.TokenRequest {
	return nil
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
	got, err := procurementClient.GetPurchaseApplyBillList(context.Background(), &request.ProcurementGetListRequest{})
	if err != nil {
		t.Fatalf("GetPurchaseApplyBillList() error = %v", err)
	}
	if got != nil {
		t.Fatalf("response = %v, want %s", got, wantResponse)
	}
	if fetcher.path != getPurchaseApplyBillListPath {
		t.Errorf("request path = %q, want %q", fetcher.path, getPurchaseApplyBillListPath)
	}
	if fetcher.token != "test-token" {
		t.Errorf("access token = %q, want %q", fetcher.token, "test-token")
	}
	requestParams, ok := fetcher.params.(*request.ProcurementGetListRequest)
	if !ok {
		t.Fatalf("request params type = %T, want *request.GetListRequest", fetcher.params)
	}
	if requestParams.Data.StartBiztime == "" || requestParams.Data.EndBiztime == "" {
		t.Errorf("default business time range was not populated: start=%q end=%q", requestParams.Data.StartBiztime, requestParams.Data.EndBiztime)
	}
	gotJSON, err := json.Marshal(fetcher.params)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(&request.ProcurementGetListRequest{
		Data: request.GetListRequestData{
			StartBiztime: requestParams.Data.StartBiztime,
			EndBiztime:   requestParams.Data.EndBiztime,
		},
		CommonReq: request.CommonReq{PageSize: 10, PageNo: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if string(gotJSON) != string(wantJSON) {
		t.Errorf("request params = %s, want %s", gotJSON, wantJSON)
	}
}
