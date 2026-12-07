// Package kapi 提供金蝶苍穹 OpenAPI 的 Go 客户端。
package kapi

import (
	"kingdee-kapi/pkg/api"
	"net/http"

	"kingdee-kapi/adapters"
	"kingdee-kapi/pkg/client"
	"kingdee-kapi/pkg/core"
)

// Client 从 Client 包重新导出公共类型，调用方可以直接使用根包，
// 无需依赖内部包的目录结构。
type Client = client.Client
type TokenRequest = client.TokenRequest
type Token = client.Token
type APIError = client.APIError

// NewClient 根据金蝶服务器 URL 创建客户端，例如
// https://kingdee.example.com。URL 可以包含部署时使用的上下文路径。
// httpClient 为 nil 时使用 http.DefaultClient。
func NewClient(baseURL string, input api.TokenRequest, httpClient *http.Client) (*Client, error) {
	fetcher, err := adapters.NewFetcherHTTP(baseURL, httpClient)
	if err != nil {
		return nil, err
	}
	requestCore, err := core.New(fetcher)
	if err != nil {
		return nil, err
	}
	return client.New(requestCore, input)
}
