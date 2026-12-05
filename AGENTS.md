# 项目架构约定

本文档说明本仓库的目录职责和 Go 包依赖规则。架构参考成熟的 Kingdee Go SDK 分层方式，但目录名和层数应服务于当前代码规模，不要求为了套用结构而提前拆包。

## 当前结构

当前项目提供一个聚焦的苍穹 OpenAPI 客户端，access_token 获取是主要能力。根包负责公开稳定入口和组合具体 adapter；`pkg/client` 管理调用方 API、参数映射和响应处理；`adapters` 实现 HTTP 传输。保持公共 API 简洁：

```text
.
├── .agents/                   # Codex 技能等代理指引，不放 Go 包源码
├── AGENTS.md                  # 本项目架构与开发约定
├── README.md                  # 安装、使用和协议说明
├── kingdee.go                 # 根包公共入口和依赖组合
├── adapters/
│   ├── fetcher_http.go        # HTTP/JSON 传输实现
│   └── fetcher_http_test.go
├── pkg/core/
│   ├── core.go                # 请求协调层，调用 Fetcher
│   ├── core_test.go
│   └── fetcher.go             # client 与传输 adapter 之间的接口
├── pkg/client/
│   ├── client.go              # 对外操作、协议参数和响应处理，依赖 Core
│   └── client_test.go         # client 行为测试
├── pkg/util/
│   ├── parse.go               # JSON 数值解析
│   └── random.go              # nonce 生成
└── go.mod
```

若后续 API、认证方式或业务流程增加，再按职责逐步拆分。建议的扩展布局如下：

```text
.
├── adapters/                  # 外部服务协议的具体实现，如 HTTP、不同认证方式
├── pkg/
│   ├── client/                # 面向调用方的业务 API 和参数映射
│   ├── core/                  # 共享请求编排、会话管理、刷新和有界重试策略
│   ├── methods/               # 基于基础 client API 的复合操作，如分页查询
│   ├── consts/                 # 服务路径、协议常量
│   └── utils/                  # 无业务状态的通用小工具
├── README.md
└── go.mod
```

不要为了与示例树一致而创建空目录。新增包时应有明确的职责和调用边界；只有一个实现且没有测试替换或扩展需要的代码，不必仅为抽象而新增接口。

## 包职责与依赖方向

- 根包负责组合具体实现并提供简洁入口，调用链为 `adapters → core → client`；`pkg/client` 负责公开稳定、易理解的调用 API，并将业务参数映射到服务端请求格式。避免把 HTTP 细节泄漏给调用方。
- `core` 负责协调 client 与 Fetcher 的服务调用、会话读取和令牌过期刷新；不负责具体业务字段或 HTTP 细节。当前苍穹 OpenAPI 版本不支持 `refresh_token`，令牌过期后应由 Session 重新调用 `getToken`。
- `adapters` 负责协议和基础设施细节，例如 URL 拼接、HTTP 请求、JSON 编解码及具体认证流程。具体实现依赖其需要满足的窄接口，不让核心逻辑反向依赖某个具体 HTTP adapter。
- `methods` 只组合已有 client 能力形成更高层工作流，例如分页。单次 API 调用和纯请求映射留在 client 层。
- `consts` 和 `utils` 保持精简。常量按协议或业务域归类；工具函数保持无副作用，不把业务流程塞进通用工具包。
- 依赖从调用入口指向业务/协调逻辑，再指向抽象边界；具体 adapter 在组合入口处接入。避免循环依赖和无必要的跨层访问。

## API 与协议约定

- 优先保持兼容性：公开 API 采用清晰命名，已有方法需要改名时优先新增正确名称并保留旧方法转发。
- 请求、响应结构体按具体协议定义。只有领域语义或生命周期不同时，才拆分传输模型、领域模型或持久化模型。
- 所有网络请求传播 `context.Context`，复用调用方传入的 `http.Client`，并为错误补充操作上下文。
- 不在 URL 中传输密钥或令牌；不记录敏感请求内容。认证信息由调用方提供，不存入包级全局状态。
- 令牌获取等受限流的操作不做隐式无限重试。明确重试次数、适用错误以及操作是否可安全重放。
- 拥有 goroutine、ticker、连接池等资源的组件必须定义清晰且可安全调用的关闭生命周期。

## 测试与验证

- 使用 `httptest` 验证 HTTP 方法、路径、请求头、请求体、成功响应和服务端错误响应等外部可观察行为。
- 核心策略可通过小型 fake 测试；不要让测试绑定无关的私有实现细节。
- 修改 Go 源码后运行 `gofmt`、`go test ./...` 和 `go vet ./...`。
- `.agents/` 等以点开头的目录用于代理指引或辅助资料。Go 工具的常规包通配查找会忽略这些目录，不要把可构建的 Go 包放入其中。
