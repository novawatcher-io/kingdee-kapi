package client

import "fmt"

// APIError 表示金蝶 API 返回的失败响应。
type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("Kingdee API error %s", e.Code)
	}
	return fmt.Sprintf("Kingdee API error %s: %s", e.Code, e.Message)
}
