# kingdee-kapi

一个用于调用金蝶 AI 苍穹 OpenAPI 的 Go 客户端。当前提供增强型认证的 access_token 获取能力。

## 获取 access_token

```go
package main

import (
	"context"
	"fmt"
	"log"

	kapi "kingdee-kapi"
)

func main() {
	client, err := kapi.NewClient("https://kingdee.example.com", nil)
	if err != nil {
		log.Fatal(err)
	}

	token, err := client.GetAccessToken(context.Background(), kapi.TokenRequest{
		ClientID:     "third-party-app-id",
		ClientSecret: "access-token-secret",
		Username:     "proxy-user",
		AccountID:    "data-center-id",
		Language:     "zh_CN",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("access_token acquired; expires in milliseconds:", token.ExpiresIn)
}
```

客户端会向 `POST /kapi/oauth2/getToken` 发送 JSON，自动生成密码学安全的 `nonce` 和 UTC `timestamp`。请妥善保管 `ClientSecret` 并使用 HTTPS。`Core` 会缓存已获取的令牌；令牌缺失或 30 秒内过期时，会重新调用 `getToken` 获取新令牌，业务请求通过 `access_token` 请求头携带令牌。`GetAccessToken` 返回的令牌仍可由调用方按需自行缓存。金蝶文档说明令牌默认有效两小时，获取接口限制为每分钟 30 次；当前版本不支持 `refresh_token` 接口。`ExpiresIn` 和 `IDTokenExpires` 的单位为毫秒。

通过 `client.Call(ctx, servicePath, params)` 调用其他苍穹 OpenAPI 服务。该方法从 Core 会话中取得令牌并由 HTTP adapter 写入 `access_token` 请求头；调用方应为每个凭据/数据中心使用独立客户端，避免并发切换认证身份。

需要传递幂等键或调用身份等自定义请求头时，使用 `client.CallWithHeaders(ctx, servicePath, params, headers)`，例如传入 `http.Header{"Idempotency-Key": {"request-id"}, "x-acgw-identity": {"identity"}}`。客户端仍会自动设置 JSON `Content-Type` 和会话 `access_token`。

来源：[金蝶 AI 苍穹 OpenAPI 获取 access_token](https://vip.kingdee.com/knowledge/489812471545485056?productLineId=29&isKnowledge=2&lang=zh-CN)。
