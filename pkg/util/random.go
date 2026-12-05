package util

import (
	"crypto/rand"
	"encoding/hex"
)

// RandomNonce 使用密码学安全随机数生成十六进制 nonce。
func RandomNonce() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}
