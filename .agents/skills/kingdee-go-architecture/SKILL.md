---
name: kingdee-go-architecture
description: 为 Go SDK 和集成客户端设计、实现或评审架构，重点关注客户端边界、认证、HTTP 传输、请求与响应模型及可复用 API。
---

# 金蝶 Go 架构

当任务涉及 Go SDK、API 集成客户端或类似库的架构时使用本技能。先遵循目标仓库的项目指引，再检查 `go.mod`、现有包结构、导出 API 和测试。遵循目标项目使用的 Go 版本和约定；只有在能够形成清晰、实用的边界时，才新增包或抽象。

## 架构原则

对于需要认证并调用外部服务的 Go SDK，可按职责划分边界：公共 client 暴露调用方需要的操作；协调层管理跨请求策略，例如 session、刷新与有界重试；传输 adapter 处理 HTTP 或其他协议细节；更高层的方法封装分页等多步业务流程。按现有项目选择合适的包名和层数，不要机械套用固定目录结构。小型库可以只保留一个清晰的公共入口，随着复杂度增长再拆分。

应用这些原则时：

- 将调用方使用的操作和对应请求、响应类型放在 client API 中。
- 新增或修改 Go 注释时使用中文；导出类型、函数和方法的文档注释也使用中文完整描述其用途。协议字段名、标准库术语和代码标识符保留原文，不翻译成不准确的名称。
- 将 URL 构造、HTTP 传输、JSON 编解码和 HTTP 状态处理放在 HTTP 边界。
- 测试需要时，用窄小的内部接口或函数封装 nonce、时间戳等协议值的生成，使行为可确定地测试。
- 不要在包级全局变量中保存调用方凭据或 access_token。不要记录密钥，也不要在错误中返回请求 Body。
- 将 `context.Context` 传递给外部 HTTP 请求；为错误补充操作上下文，并保留取消行为。
- 使用 Core 的会话读取与刷新流程缓存 access_token；令牌缺失或临近过期时，根据 `expires_in` 重新调用 `getToken`。获取接口受限流，不要对网络失败做无界或隐式重试；只有明确知道请求未被处理且重放安全时，才考虑有限重试。
- 在公共操作附近校验必填凭据。使用明确的协议类型表示响应，并兼容已知的服务端版本差异，例如过期时间既可能是数字，也可能是字符串。
- 明确资源所有权。调用方传入 `http.Client` 时应复用它；不要为每次请求新建 HTTP Transport。
- 代理技能或项目指引目录应与 Go 源码包分开。Go 的常规包通配查找会忽略以点开头的目录，因此可执行源码应放在普通包目录中。

## 示例：金蝶 access_token 协议

苍穹 OpenAPI 增强型认证的获取令牌接口为 `POST /kapi/oauth2/getToken`。JSON Body 必填字段为 `client_id`、`client_secret`、`username`、`accountId`、`nonce` 和 `timestamp`；`language` 为可选字段。使用密码学安全随机数生成 nonce，并生成服务端可接受的 UTC 时间戳（与服务端时间相差不超过五分钟）。请求使用 UTF-8 JSON。该接口每分钟最多调用 30 次，access_token 通常有效两小时。响应是包含 `data`、`errorCode`、`message` 和 `status` 的 envelope；状态失败或错误码表示失败时，必须返回错误。

金蝶当前版本的 `refreshToken` 接口已下架，`refresh_token` 暂不支持。令牌到期后应重新调用 `getToken`；`verifyToken` 可用于查询令牌有效性和剩余有效时间。不要把验证接口当成续期接口，也不要使用已下架的刷新接口。

按文档将 `accountId` 放入请求 Body。绝不要把 `client_secret` 或 access_token 放入 URL。提醒调用方使用 HTTPS，并缓存令牌，避免每次业务请求都重新获取。

参考：[金蝶 AI 苍穹 OpenAPI 获取 access_token 文档](https://vip.kingdee.com/knowledge/489812471545485056?productLineId=29&isKnowledge=2&lang=zh-CN)。

## 验证要求

行为变更时，使用 `httptest` 测试外部可观察的契约：HTTP 方法和路径、必填 Body 字段、Content-Type、成功响应解析、服务端错误响应、畸形响应，以及适用时的请求取消行为。最终运行 `gofmt`、`go test ./...` 和 `go vet ./...`。避免只复刻私有实现细节的测试。
