# AgentWorks 服务

# 概述

本文档主要介绍 AgentWorks GO SDK 的使用。AgentWorks 是百度智能云的 Agent 托管平台，按 Agent 定义在沙箱里编排并驱动
opencode / codex 内核跑会话。使用本文档前，您需要先了解 AgentWorks 的基本概念并已开通该服务。

# 初始化

## 确认 Endpoint

AgentWorks 控制面（cp）与运行时（rt）共用同一服务域名，按路径区分，无需分别配置。

访问区域 | 对应 Endpoint | 协议
---|---|---
BJ | aw-harness.bj.baidubce.com | HTTP and HTTPS

若经控制台网关调用，需在路径前统一增加前缀 `/api/agentworks/harness`（见「网关前缀」小节）；直连服务域名时不带该前缀。

## 获取密钥

要使用 AgentWorks，您需要拥有一个有效的 AK（Access Key ID）和 SK（Secret Access Key）用于签名认证。
可通过如下步骤获得：

[注册百度云账号](https://login.bce.baidu.com/reg.html?tpl=bceplat&from=portal)

[创建 AK/SK](https://console.bce.baidu.com/iam/#/iam/accesslist)

## 新建 AgentWorks Client

通过 AK/SK 方式访问 AgentWorks，可参考如下代码新建一个 Client：

```go
import (
	"github.com/baidubce/bce-sdk-go/services/agentworks"
)

func main() {
	// 用户的 Access Key ID 和 Secret Access Key
	AK, SK := <your-access-key-id>, <your-secret-access-key>

	// 用户指定的 Endpoint，为空字符串时使用北京地域默认域名
	ENDPOINT := "aw-harness.bj.baidubce.com"

	agentworksClient, err := agentworks.NewClient(AK, SK, ENDPOINT)
	if err != nil {
		panic(err)
	}
}
```

# 配置 AgentWorks Client

创建 Client 后，可通过其内嵌的 `Config` 字段自定义代理、重试、超时与签名参数，用法与其它 BCE 产品一致。
请求级超时对 SSE 事件流与文件下载这类长连接影响较大，可按需调大 `ConnectionTimeoutInMillis`。

## 网关前缀

经控制台网关调用时，在路径前统一增加 `/api/agentworks/harness`：

```go
client.SetPathPrefix("/api/agentworks/harness")
```

直连服务域名时无需调用，或传空串恢复默认。

## 代员工操作

企业后端代员工操作时，可设置操作者标识，后续请求都会带上 `X-Agentworks-Actor-Id` 头。
携带后，Agent Def、模型服务、MCP 这类企业共享资产的写接口会返回 403，会话类接口的可见范围收窄到该员工。

```go
client.SetActorId("zhangsan")
```

# 错误处理

所有接口的错误统一以 `*agentworks.ServiceError` 返回，包含错误码、服务端文案、逐字段明细与 `requestId`：

```go
import "errors"

result, err := client.GetAgent(&agentworks.GetAgentArgs{AgentName: "my-agent"})
if err != nil {
	var serviceErr *agentworks.ServiceError
	if errors.As(err, &serviceErr) {
		// 按错误码分支处理，而不是只看 HTTP 状态码族
		switch serviceErr.Code {
		case agentworks.CodeAgentDefNotFound:
			// Agent 不存在
		default:
			// 其它错误，serviceErr.RequestID 可用于排查
		}
	}
	return
}
_ = result
```

状态码族约定：4xx 表示调用方可自行处理（改参数、换键、开通、等待）；424 表示下游依赖暂态失败、可重试；
429 表示限流需退避。调用方的重试策略应按 `Code` 而非仅按状态码族决定。

# 主要接口

## Agent 管理

### 创建 Agent

```go
result, err := client.CreateAgent(&agentworks.CreateAgentArgs{
	Metadata: agentworks.Metadata{Name: "my-agent", Description: "示例 Agent"},
	Spec: agentworks.Spec{
		HarnessType:  "opencode",
		Model:        &agentworks.Model{ModelId: "deepseek-v4.1-flash"},
		SystemPrompt: "你是 {{name}}，请帮助用户完成任务。",
		HarnessConfig: &agentworks.HarnessConfig{
			Tools: &agentworks.ToolsConfig{Builtin: []string{"bash", "file_ops"}},
		},
	},
})
```

### 更新 Agent

更新时的 `Network` 使用不含 `crossVpc` 的 `UpdateNetwork`——跨 VPC 只在创建时声明。

```go
result, err := client.UpdateAgent(&agentworks.UpdateAgentArgs{
	AgentId:  "ag-7f3c9b2e",
	Metadata: agentworks.Metadata{Name: "my-agent"},
	Spec: agentworks.UpdateSpec{
		Spec: agentworks.Spec{
			HarnessType: "opencode",
			Model:       &agentworks.Model{ModelId: "deepseek-v4.1-flash"},
		},
	},
})
```

### 查询 Agent 详情 / 列表 / 删除

```go
// 详情：agentName 与 agentId 至少传一个，同时传时按合取关系定位
detail, err := client.GetAgent(&agentworks.GetAgentArgs{AgentName: "my-agent"})

// 列表：支持名称前缀、内核类型与状态过滤
list, err := client.ListAgents(&agentworks.ListAgentsArgs{
	AgentNamePrefix: "my-",
	PageNo:          1,
	PageSize:        20,
})

// 删除：其下所有会话必须已结束，否则返回 409 AgentDefInUse
deleted, err := client.DeleteAgent(&agentworks.DeleteAgentArgs{AgentName: "my-agent"})
```

## 模型服务

```go
// 查询可选模型（星点模型 + 自定义接入点）
models, err := client.ListModels(&agentworks.ListModelsArgs{PageNo: 1, PageSize: 20})

// 新建自定义模型接入点
created, err := client.CreateModelService(&agentworks.CreateModelServiceArgs{
	Source:        agentworks.ModelSourceCustomEndpoint,
	ModelName:     "glm-5",
	BaseURL:       "https://your-gateway.example.com/v1",
	ApiKey:        "sk-xxxxxxxxxxxx",
	ContextWindow: 128000,
	MaxOutput:     16000,
})

// 检测接入点连通性
conn, err := client.CheckModelConnectivity(&agentworks.CheckModelConnectivityArgs{
	ServiceId: created.ServiceId,
})
```

## MCP 管理

```go
// 创建远程 MCP
mcp, err := client.CreateMcp(&agentworks.CreateMcpArgs{
	Name:       "my-tools",
	ServerType: agentworks.McpServerTypeRemote,
	Remote: &agentworks.McpRemote{
		Transport: agentworks.McpTransportStreamableHttp,
		Url:       "https://your-mcp.example.com/mcp",
	},
})

// 查询 MCP 工具列表
tools, err := client.ListMcpTools(&agentworks.ListMcpToolsArgs{McpId: mcp.McpId})
```

## 会话管理

创建会话是异步接口：返回 `status=CREATING`，需轮询到 `RUNNING` 且 `ended=false` 后才能发消息或建立事件流。

```go
// 1. 创建会话（建议传幂等键）
session, err := client.CreateSession(&agentworks.CreateSessionArgs{
	AgentName:      "my-agent",
	IdempotencyKey: "your-idempotency-key",
})

// 2. 轮询状态直到 RUNNING
detail, err := client.GetSession(&agentworks.GetSessionArgs{SessionId: session.SessionId})

// 3. 同步发消息，等待完整回复
reply, err := client.SendMessage(&agentworks.SendMessageArgs{
	SessionId: session.SessionId,
	Text:      "333*666等于多少?",
})

// 4. 删除并回收会话
_, err = client.DeleteSession(&agentworks.DeleteSessionArgs{SessionId: session.SessionId})
```

### 流式对话（SSE）

事件流接口把模型输出归一化为 OpenAI Chat Completions 的 chunk 帧，逐帧回调。只有收到 `finish_reason=stop`
且 `[DONE]` 才算本轮成功。

```go
err := client.StreamEvents(&agentworks.SendMessageArgs{
	SessionId: session.SessionId,
	Text:      "333*666等于多少?",
}, func(chunk *agentworks.ChatCompletionChunk) error {
	for _, choice := range chunk.Choices {
		if choice.Delta.Content != "" {
			fmt.Print(choice.Delta.Content)
		}
	}
	return nil
})
```

## 聊天记录

```go
// 按游标查询聊天记录
messages, err := client.ListMessages(&agentworks.ListMessagesArgs{
	SessionId: session.SessionId,
	MaxKeys:   50,
	Order:     agentworks.MessageOrderDesc,
})

// 查询单条记录完整内容（列表中被截断时使用）
msg, err := client.GetMessage(&agentworks.GetMessageArgs{
	SessionId: session.SessionId,
	MessageId: messages.List[0].MessageId,
})
```

## 文件管理

```go
// 上传本地文件
uploadArgs, err := agentworks.UploadFileFromPath("./report.pdf")
if err != nil {
	panic(err)
}
file, err := client.UploadFile(uploadArgs)

// 查询文件列表
files, err := client.ListFiles(&agentworks.ListFilesArgs{
	Source:   agentworks.FileSourceUserUpload,
	PageNo:   1,
	PageSize: 20,
})

// 下载文件到本地
_, err = client.DownloadFileToPath(&agentworks.DownloadFileArgs{FileId: file.FileId}, "./report-download.pdf")

// 删除文件
_, err = client.DeleteFile(&agentworks.DeleteFileArgs{FileId: file.FileId})
```

# 接口列表

| 分类 | 接口 | 方法 |
| --- | --- | --- |
| Agent 管理 | /v1/agents/create | CreateAgent |
| Agent 管理 | /v1/agents/update | UpdateAgent |
| Agent 管理 | /v1/agents/get | GetAgent |
| Agent 管理 | /v1/agents/list | ListAgents |
| Agent 管理 | /v1/agents/delete | DeleteAgent |
| 模型服务 | /v1/agents/models/list | ListModels |
| 模型服务 | /v1/agents/createModelService | CreateModelService |
| 模型服务 | /v1/agents/updateModelService | UpdateModelService |
| 模型服务 | /v1/agents/deleteModelService | DeleteModelService |
| 模型服务 | /v1/agents/checkModelConnectivity | CheckModelConnectivity |
| MCP 管理 | /v1/agents/mcps/create | CreateMcp |
| MCP 管理 | /v1/agents/mcps/update | UpdateMcp |
| MCP 管理 | /v1/agents/mcps/get | GetMcp |
| MCP 管理 | /v1/agents/mcps/list | ListMcps |
| MCP 管理 | /v1/agents/mcps/delete | DeleteMcp |
| MCP 管理 | /v1/agents/mcps/tools/list | ListMcpTools |
| 会话管理 | /v1/agents/sessions | CreateSession |
| 会话管理 | /v1/agents/sessions/message | SendMessage |
| 会话管理 | /v1/agents/sessions/events | StreamEvents |
| 会话管理 | /v1/agents/sessions/get | GetSession |
| 会话管理 | /v1/agents/sessions/list | ListSessions |
| 会话管理 | /v1/agents/sessions/delete | DeleteSession |
| 聊天记录 | /v1/agents/sessions/messages/list | ListMessages |
| 聊天记录 | /v1/agents/sessions/messages/get | GetMessage |
| 文件管理 | /v1/agents/files/upload | UploadFile |
| 文件管理 | /v1/agents/files/list | ListFiles |
| 文件管理 | /v1/agents/files/download | DownloadFile |
| 文件管理 | /v1/agents/files/delete | DeleteFile |
