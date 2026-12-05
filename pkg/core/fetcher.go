package core

import "context"

// Fetcher 定义 Client 使用的传输边界。
type Fetcher interface {
	Run(ctx context.Context, path string, params any, accessToken string) ([]byte, error)
}
