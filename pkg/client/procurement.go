package client

import (
	"context"
	"encoding/json"
	"kingdee-kapi/pkg/model/response"
	"time"

	"kingdee-kapi/pkg/model/request"
)

const getPurchaseApplyBillListPath = "/kapi/v2/pm/pm_purorderbill/getList"

type procurement struct {
	c *Client
}

func newProcurement(c *Client) *procurement {
	return &procurement{
		c: c,
	}
}

// GetPurchaseApplyBillList 查询采购申请单列表。
// params 按金蝶 getList 接口定义传入；响应原样返回，便于调用方按需解析字段。
func (p *procurement) GetPurchaseApplyBillList(ctx context.Context, params *request.ProcurementGetListRequest) (*response.ProcurementGetListResponse, error) {
	if params != nil {
		now := time.Now()
		if params.Data.StartBiztime == "" {
			params.Data.StartBiztime = now.AddDate(0, -24, 0).Format("2006-01-02 15:04:05")
		}
		if params.Data.EndBiztime == "" {
			params.Data.EndBiztime = now.Format("2006-01-02 15:04:05")
		}
		if params.PageNo <= 0 {
			params.PageNo = 1
		}
		if params.PageSize <= 0 {
			params.PageSize = 10
		}
	}
	respData, err := p.c.Call(ctx, getPurchaseApplyBillListPath, params)
	if err != nil {
		return nil, err
	}

	var resp *response.ProcurementGetListResponse
	err = json.Unmarshal(respData, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
