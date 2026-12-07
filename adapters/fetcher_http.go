// Package adapters 提供外部协议边界的具体实现。
package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"kingdee-kapi/pkg/api"
	"net/http"
	"net/url"
	"strings"
)

const maxResponseSize = 4 << 20

// FetcherHTTP 向金蝶 OpenAPI 发送 JSON POST 请求。
type FetcherHTTP struct {
	baseURL    string
	httpClient *http.Client
}

// NewFetcherHTTP 校验服务器 URL 并创建 HTTP adapter。
func NewFetcherHTTP(baseURL string, httpClient *http.Client) (*FetcherHTTP, error) {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return nil, errors.New("kingdee base URL must be an absolute http or https URL")
	}
	hasValidScheme := u.Scheme == "http" || u.Scheme == "https"
	if u.Host == "" || !hasValidScheme {
		return nil, errors.New("kingdee base URL must be an absolute http or https URL")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &FetcherHTTP{baseURL: strings.TrimRight(u.String(), "/"), httpClient: httpClient}, nil
}

// Run 将 params 编码为 JSON，发送 POST 请求并返回响应内容。
// 对于非 2xx 响应，返回错误且不暴露请求内容。
func (f *FetcherHTTP) Run(ctx context.Context, path string, params any, accessToken string, request api.TokenRequest) ([]byte, error) {
	return f.RunWithHeaders(ctx, path, accessToken, params, request, nil)
}

// RunWithHeaders 在标准请求头基础上附加调用方提供的请求头。
func (f *FetcherHTTP) RunWithHeaders(ctx context.Context, path string, accessToken string, params any, request api.TokenRequest, headers http.Header) ([]byte, error) {
	encoded, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("encode Kingdee request: %w", err)
	}

	requestURL := f.baseURL + "/" + strings.TrimLeft(path, "/")
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		requestURL,
		bytes.NewReader(encoded),
	)
	if err != nil {
		return nil, fmt.Errorf("create Kingdee request: %w", err)
	}

	req.Header = make(http.Header, len(headers)+2)
	for name, values := range headers {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if accessToken != "" {
		req.Header.Set("access_token", accessToken)
	}
	if request != nil && request.GetXAcgwIdentity() != "" {
		req.Header.Set("x-acgw-identity", request.GetXAcgwIdentity())
	}
	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send Kingdee request: %w", err)
	}

	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
	if err != nil {
		return nil, fmt.Errorf("read Kingdee response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("Kingdee returned HTTP %s", resp.Status)
	}

	return body, nil
}

func headerValue(headers http.Header, name string) string {
	for key, values := range headers {
		if strings.EqualFold(key, name) && len(values) > 0 {
			return values[0]
		}
	}
	return ""
}
