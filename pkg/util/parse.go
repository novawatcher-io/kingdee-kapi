package util

import (
	"encoding/json"
	"strconv"
)

// ParseInt64 将 JSON 数字或数字字符串解析为 int64；空值和 null 返回 0。
func ParseInt64(raw json.RawMessage) (int64, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, nil
	}
	var value string
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &value); err != nil {
			return 0, err
		}
	} else {
		value = string(raw)
	}
	return strconv.ParseInt(value, 10, 64)
}
