package core

import (
	"context"
	"kingdee-kapi/pkg/api"
	"net/http"
)

// Fetcher 定义 Client 使用的传输边界。
type Fetcher interface {
	Run(ctx context.Context, path string, params any, token string, request api.TokenRequest) ([]byte, error)
}

// HeaderFetcher 支持在请求中附加调用方提供的 HTTP 请求头。
type HeaderFetcher interface {
	RunWithHeaders(ctx context.Context, path string, params any, accessToken string, headers http.Header) ([]byte, error)
}
