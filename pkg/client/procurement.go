package client

import "context"

const getPurchaseApplyBillListPath = "/kapi/v2/pm/pm_purapplybill/getList"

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
func (p *procurement) GetPurchaseApplyBillList(ctx context.Context, params any) ([]byte, error) {
	return p.c.Call(ctx, getPurchaseApplyBillListPath, params)
}
