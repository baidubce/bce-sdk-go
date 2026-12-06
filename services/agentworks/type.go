/*
 * Copyright 2026 Baidu, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License"); you may not use this file
 * except in compliance with the License. You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software distributed under the
 * License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the specific language governing permissions
 * and limitations under the License.
 */

// type.go - AgentWorks 多个接口共用的数据结构定义
package agentworks

// Metadata 是 Agent 元数据，创建与更新共用。
type Metadata struct {
	// Name 是 Agent 名称，不超过 128 字符。保留名 plan、build、general、explore、title、
	// summary、compaction 不可用。创建后不可修改。
	Name string `json:"name"`
	// Description 是 Agent 描述，不超过 512 字符，可选。
	Description string `json:"description,omitempty"`
}

// Spec 是 Agent 业务定义，描述内核、模型、工具权限等全部配置。创建接口使用本结构。
type Spec struct {
	// HarnessType 是内核类型，可选值：opencode、codex。
	HarnessType string `json:"harnessType"`
	// HarnessVersion 是内核版本，可选。省略时使用平台默认版本。
	HarnessVersion string `json:"harnessVersion,omitempty"`
	// Model 是模型配置，必填。
	Model *Model `json:"model,omitempty"`
	// SystemPrompt 是自定义系统提示词，支持 {{name}} 引用 Agent 名称。
	SystemPrompt string `json:"systemPrompt,omitempty"`
	// Skills 是技能引用列表，格式为 registry://<namespaceKey>/<skillId>@<x.y.z>。
	Skills []string `json:"skills,omitempty"`
	// SetupScript 是与 Agent 绑定的初始化脚本，建会话时在沙盒内、内核启动前执行。
	SetupScript string `json:"setupScript,omitempty"`
	// Capabilities 是声明式能力扩展，如 browser、docx、pdf、xlsx、pptx、knowledge。
	Capabilities []string `json:"capabilities,omitempty"`
	// Limits 是会话级限额。
	Limits *Limits `json:"limits,omitempty"`
	// Network 是沙盒出网策略。创建时可声明 crossVpc；更新时请使用 UpdateSpec。
	Network *Network `json:"network,omitempty"`
	// MemorySpaces 是绑定的长期记忆空间。
	MemorySpaces []MemorySpaceBinding `json:"memorySpaces,omitempty"`
	// McpServers 是绑定的 MCP 资源 ID 列表（mcp- 前缀）。
	McpServers []string `json:"mcpServers,omitempty"`
	// HarnessConfig 是内核特有配置，缺省按空对象处理。
	HarnessConfig *HarnessConfig `json:"harnessConfig,omitempty"`
}

// UpdateSpec 是更新 Agent 时的 spec。字段结构与 Spec 完全一致，
// 唯一差异是 network 使用不含 crossVpc 的 UpdateNetwork——跨 VPC 只在创建时声明。
type UpdateSpec struct {
	Spec
	// Network 覆盖内嵌 Spec.Network：JSON 只认外层这个 network。
	Network *UpdateNetwork `json:"network,omitempty"`
}

// Model 是模型配置。
type Model struct {
	// ModelId 是模型 ID，取值来自「查询模型列表」接口。
	ModelId string `json:"modelId"`
	// BaseURL 是自定义模型网关地址，需带 http:// 或 https:// 前缀。
	// 为空时走平台 Model Gateway；非空时创建会话必须传 apiKey。
	BaseURL string `json:"baseURL,omitempty"`
	// Params 是模型调用参数。
	Params *ModelParams `json:"params,omitempty"`
}

// ModelParams 是模型调用参数。使用指针以区分「显式传 0」与「未设置」。
type ModelParams struct {
	// Temperature 是采样温度。
	Temperature *float64 `json:"temperature,omitempty"`
	// TopP 是核采样 topP。
	TopP *float64 `json:"topP,omitempty"`
}

// Limits 是会话级限额。字符串时长支持 30m、2h、90s 或裸秒数。
type Limits struct {
	// MaxLifetime 是会话总 TTL，从创建时计算。
	MaxLifetime string `json:"maxLifetime,omitempty"`
	// IdleTimeout 是空闲超时，从最后活跃时间起算；传 -1 表示永不空闲到期。
	IdleTimeout string `json:"idleTimeout,omitempty"`
	// MaxTurns 是单会话最大轮数。
	MaxTurns *int `json:"maxTurns,omitempty"`
}

// Network 是沙盒出网策略，仅在支持出网策略的沙箱平台上生效。
type Network struct {
	// AllowInternetAccess 表示是否放行公网。省略时沿用平台默认；显式 true 且 AllowOut 含域名时返回 400。
	AllowInternetAccess *bool `json:"allowInternetAccess,omitempty"`
	// AllowOut 是出网放行名单，元素为 IPv4、IPv4 CIDR、域名或通配域名，最多 100 条。
	AllowOut []string `json:"allowOut,omitempty"`
	// DenyOut 是出网拒绝名单，元素只能是 IPv4 或 IPv4 CIDR，最多 100 条。
	DenyOut []string `json:"denyOut,omitempty"`
	// CrossVpc 声明沙盒经隧道访问用户 VPC，仅创建时可设。
	CrossVpc *CrossVpc `json:"crossVpc,omitempty"`
}

// UpdateNetwork 是更新 Agent 时可写的 network：只有出网三项，不含 crossVpc。
type UpdateNetwork struct {
	AllowInternetAccess *bool    `json:"allowInternetAccess,omitempty"`
	AllowOut            []string `json:"allowOut,omitempty"`
	DenyOut             []string `json:"denyOut,omitempty"`
}

// CrossVpc 声明沙盒经 WireGuard 隧道访问指定用户 VPC。创建后不可开启、关闭或修改。
type CrossVpc struct {
	// VpcId 是用户 VPC ID，必须属于当前鉴权账号。
	VpcId string `json:"vpcId"`
	// SubnetId 是子网 ID，必须属于该 VPC，剩余可用 IP 不少于网关副本数。
	SubnetId string `json:"subnetId"`
	// SecurityGroupId 是安全组 ID，必须属于该 VPC。
	SecurityGroupId string `json:"securityGroupId"`
	// RouteAllTraffic 为 true 时全部出向流量走用户 VPC，默认只有访问该 VPC 网段的流量走隧道。
	RouteAllTraffic *bool `json:"routeAllTraffic,omitempty"`
}

// MemorySpaceBinding 是绑定的长期记忆空间。当前每个 Agent 最多绑 1 个。
type MemorySpaceBinding struct {
	// MemorySpaceId 是空间资源 ID（ms- 前缀）。
	MemorySpaceId string `json:"memorySpaceId"`
	// AccessMode 取值 read_write（默认）或 read_only。
	AccessMode string `json:"accessMode,omitempty"`
}

// HarnessConfig 是内核特有配置，结构随 HarnessType 变化，严格解析。
type HarnessConfig struct {
	// Tools 是工具准入规则。
	Tools *ToolsConfig `json:"tools,omitempty"`
}

// ToolsConfig 是工具准入规则。
type ToolsConfig struct {
	// Builtin 是放行的抽象工具名，如 bash、file_ops、web_fetch、web_search、search、lsp、todo。
	Builtin []string `json:"builtin,omitempty"`
	// Deny 是强制拒绝的工具名，优先级高于 Builtin。
	Deny []string `json:"deny,omitempty"`
	// Bash 是 bash 命令细化规则，键是命令 pattern，值是 allow 或 deny。
	Bash map[string]string `json:"bash,omitempty"`
}

// McpRemote 是远端 MCP 服务的连接配置，内核直连。
type McpRemote struct {
	// Transport 取值 STREAMABLE_HTTP 或 SSE。
	Transport string `json:"transport"`
	// Url 是远程 MCP 服务地址。
	Url string `json:"url"`
	// Headers 是请求头列表，值加密存储，详情只返回脱敏值。
	Headers []KeyValue `json:"headers,omitempty"`
}

// McpLocal 是本地命令方式运行的 MCP，在会话沙箱内以 stdio 拉起。
type McpLocal struct {
	// Command 是启动命令，如 npx、uvx。
	Command string `json:"command"`
	// Args 是命令参数数组。
	Args []string `json:"args,omitempty"`
	// Env 是环境变量列表，值加密存储，详情只返回脱敏值。
	Env []KeyValue `json:"env,omitempty"`
}

// KeyValue 是 MCP 的请求头或环境变量项。
type KeyValue struct {
	// Name 是键名。
	Name string `json:"name"`
	// Value 是键值，加密存储。详情接口只返回屏蔽后的 Masked。
	Value string `json:"value,omitempty"`
	// Masked 是详情接口返回的脱敏值，只读，不会在请求中发送。
	Masked string `json:"masked,omitempty"`
}
