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

// mcp.go - MCP（Model Context Protocol）配置管理接口
package agentworks

// MCP 服务类型与传输方式取值。
const (
	// McpServerTypeRemote 表示远程 MCP，内核直连。
	McpServerTypeRemote = "REMOTE"
	// McpServerTypeLocal 表示本地命令方式运行的 MCP，在沙箱内以 stdio 拉起。
	McpServerTypeLocal = "LOCAL"

	// McpTransportStreamableHttp 表示 Streamable HTTP 传输。
	McpTransportStreamableHttp = "STREAMABLE_HTTP"
	// McpTransportSse 表示 SSE 传输。
	McpTransportSse = "SSE"
	// McpTransportStdio 表示 stdio 传输（本地命令）。
	McpTransportStdio = "STDIO"
)

// CreateMcpArgs 是 POST /v1/agents/mcps/create 的请求体。
//
// Name 创建后不可修改，会拼进工具名 mcp__<name>__<tool>，因此只能用小写字母、数字与中划线，
// 不得含下划线。ServerType 为 REMOTE 时填 Remote，为 LOCAL 时填 Local。
type CreateMcpArgs struct {
	// Name 是 MCP 名称，1~32 字符，以字母或数字开头，只含小写字母、数字与中划线。
	Name string `json:"name"`
	// Description 是描述，不超过 512 字符。
	Description string `json:"description,omitempty"`
	// ServerType 取值 REMOTE 或 LOCAL，创建后不可修改。
	ServerType string `json:"serverType"`
	// Enabled 表示是否启用。
	Enabled *bool `json:"enabled,omitempty"`
	// Remote 是远程配置，ServerType 为 REMOTE 时填写。
	Remote *McpRemote `json:"remote,omitempty"`
	// Local 是本地配置，ServerType 为 LOCAL 时填写。
	Local *McpLocal `json:"local,omitempty"`
}

// McpWriteResult 是创建/更新 MCP 的响应 result。
type McpWriteResult struct {
	// McpId 是 MCP 资源 ID，mcp- 前缀。
	McpId string `json:"mcpId"`
	// Name 是 MCP 名称。
	Name string `json:"name"`
	// Version 是配置版本，创建时为 1，每次更新自增。
	Version int64 `json:"version"`
}

// CreateMcp 创建一个 MCP 配置。本账号本地域已有同名 MCP 时返回 409 McpAlreadyExists。
//
// PARAMS:
//   - args: 创建参数
//
// RETURNS:
//   - *McpWriteResult: 创建结果
//   - error: nil 或 *ServiceError
func (c *Client) CreateMcp(args *CreateMcpArgs) (*McpWriteResult, error) {
	if args == nil {
		return nil, newNilArgsError("CreateMcpArgs")
	}
	result := &McpWriteResult{}
	if _, err := c.doJson(pathMcpCreate, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateMcpArgs 是 POST /v1/agents/mcps/update 的请求体。
//
// Name 与 ServerType 创建后不可修改，本结构不提供这两个字段。Version 为乐观锁：
// 需传入读取到的版本，期间被他人修改时返回 409 McpVersionConflict。凭证字段传空或省略表示保留原值。
type UpdateMcpArgs struct {
	// McpId 是 MCP 资源 ID（mcp- 前缀）。
	McpId string `json:"mcpId"`
	// Version 是乐观锁版本号，传入读取到的版本。
	Version int64 `json:"version"`
	// Description 是描述，不超过 512 字符。
	Description string `json:"description,omitempty"`
	// Enabled 表示是否启用。
	Enabled *bool `json:"enabled,omitempty"`
	// Remote 是远程配置，与创建时的 remote 结构相同。
	Remote *McpRemote `json:"remote,omitempty"`
	// Local 是本地配置，与创建时的 local 结构相同。
	Local *McpLocal `json:"local,omitempty"`
}

// UpdateMcp 更新一个已存在的 MCP 配置。
//
// PARAMS:
//   - args: 更新参数
//
// RETURNS:
//   - *McpWriteResult: 更新结果
//   - error: nil 或 *ServiceError
func (c *Client) UpdateMcp(args *UpdateMcpArgs) (*McpWriteResult, error) {
	if args == nil {
		return nil, newNilArgsError("UpdateMcpArgs")
	}
	result := &McpWriteResult{}
	if _, err := c.doJson(pathMcpUpdate, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetMcpArgs 是 POST /v1/agents/mcps/get 的请求体。
type GetMcpArgs struct {
	// McpId 是 MCP 资源 ID（mcp- 前缀）。
	McpId string `json:"mcpId"`
}

// McpDetail 是 POST /v1/agents/mcps/get 的响应 result。凭证只返回脱敏值。
type McpDetail struct {
	McpId       string `json:"mcpId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// ServerType 取值 REMOTE 或 LOCAL。
	ServerType string `json:"serverType"`
	// Transport 取值 STREAMABLE_HTTP、SSE 或 STDIO。
	Transport string `json:"transport"`
	Enabled   bool   `json:"enabled"`
	Version   int64  `json:"version"`
	// Endpoint 是一行摘要，远程为 url，本地为命令行。
	Endpoint string `json:"endpoint"`
	// BoundAgentNum 是绑定该 MCP 的 Agent 数。
	BoundAgentNum int64  `json:"boundAgentNum"`
	CreateTime    string `json:"createTime"`
	UpdateTime    string `json:"updateTime"`
	// Remote 是远程配置，含 transport、url 与脱敏后的 headers；仅 REMOTE 时有值。
	Remote *McpRemoteDetail `json:"remote,omitempty"`
	// Local 是本地配置，含 command、args 与脱敏后的 env；仅 LOCAL 时有值。
	Local *McpLocalDetail `json:"local,omitempty"`
}

// McpRemoteDetail 是详情回带的远程配置，headers 为脱敏值。
type McpRemoteDetail struct {
	Transport string     `json:"transport"`
	Url       string     `json:"url"`
	Headers   []KeyValue `json:"headers,omitempty"`
}

// McpLocalDetail 是详情回带的本地配置，env 为脱敏值。
type McpLocalDetail struct {
	Command string     `json:"command"`
	Args    []string   `json:"args,omitempty"`
	Env     []KeyValue `json:"env,omitempty"`
}

// GetMcp 按 McpId 查询单个 MCP 的完整配置，凭证只返回脱敏值。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *McpDetail: MCP 详情
//   - error: nil 或 *ServiceError
func (c *Client) GetMcp(args *GetMcpArgs) (*McpDetail, error) {
	if args == nil {
		return nil, newNilArgsError("GetMcpArgs")
	}
	result := &McpDetail{}
	if _, err := c.doJson(pathMcpGet, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListMcpsArgs 是 POST /v1/agents/mcps/list 的请求体。
type ListMcpsArgs struct {
	// NamePrefix 名称最左前缀匹配。
	NamePrefix string `json:"namePrefix,omitempty"`
	// ServerType 按类型过滤：REMOTE 或 LOCAL。
	ServerType string `json:"serverType,omitempty"`
	// PageNo 页码，默认 1；负数返回 400。
	PageNo int `json:"pageNo,omitempty"`
	// PageSize 每页条数，默认 20，上限 100。
	PageSize int `json:"pageSize,omitempty"`
}

// McpBrief 是 MCP 列表项，不含 Remote、Local 完整配置。
type McpBrief struct {
	McpId         string `json:"mcpId"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	ServerType    string `json:"serverType"`
	Transport     string `json:"transport"`
	Enabled       bool   `json:"enabled"`
	Version       int64  `json:"version"`
	Endpoint      string `json:"endpoint"`
	BoundAgentNum int64  `json:"boundAgentNum"`
	CreateTime    string `json:"createTime"`
	UpdateTime    string `json:"updateTime"`
}

// ListMcpsResult 是 POST /v1/agents/mcps/list 的响应 result。
type ListMcpsResult struct {
	Total int64      `json:"total"`
	Size  int        `json:"size"`
	List  []McpBrief `json:"list"`
}

// ListMcps 分页查询当前账号下的 MCP，支持按名称前缀和 ServerType 过滤。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *ListMcpsResult: 列表结果
//   - error: nil 或 *ServiceError
func (c *Client) ListMcps(args *ListMcpsArgs) (*ListMcpsResult, error) {
	if args == nil {
		args = &ListMcpsArgs{}
	}
	args.PageNo = pageNoOrDefault(args.PageNo)
	args.PageSize = pageSizeOrDefault(args.PageSize)
	result := &ListMcpsResult{}
	if _, err := c.doJson(pathMcpList, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteMcpArgs 是 POST /v1/agents/mcps/delete 的请求体。
type DeleteMcpArgs struct {
	// McpId 是 MCP 资源 ID（mcp- 前缀）。
	McpId string `json:"mcpId"`
}

// DeleteMcp 删除一个 MCP 配置。MCP 仍被 Agent 绑定时返回 409 McpInUse。
//
// PARAMS:
//   - args: 删除参数
//
// RETURNS:
//   - *McpWriteResult: 被删除记录的 mcpId、name 与版本
//   - error: nil 或 *ServiceError
func (c *Client) DeleteMcp(args *DeleteMcpArgs) (*McpWriteResult, error) {
	if args == nil {
		return nil, newNilArgsError("DeleteMcpArgs")
	}
	result := &McpWriteResult{}
	if _, err := c.doJson(pathMcpDelete, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListMcpToolsArgs 是 POST /v1/agents/mcps/tools/list 的请求体。
//
// 传 McpId 时查询已保存的 MCP；也可传临时 Remote 配置在创建弹窗中预览工具，此时不落库。
type ListMcpToolsArgs struct {
	// McpId 查询已保存的 MCP，与 Remote 二选一。
	McpId string `json:"mcpId,omitempty"`
	// Remote 是临时远程配置，用于创建前预览工具，不落库。
	Remote *McpRemote `json:"remote,omitempty"`
}

// McpTool 是 MCP 提供的单个工具定义。
type McpTool struct {
	// Name 是工具名。
	Name string `json:"name"`
	// Description 是工具描述。
	Description string `json:"description"`
	// InputSchema 是入参 JSON Schema，保持原始 JSON 交由调用方按需解码。
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// MCP 工具列表来源取值。
const (
	// McpToolsSourceRemote 表示实时拉取成功。
	McpToolsSourceRemote = "REMOTE"
	// McpToolsSourceUnavailable 表示本地命令需在会话沙箱中运行，无法预先获取。
	McpToolsSourceUnavailable = "UNAVAILABLE"
)

// ListMcpToolsResult 是 POST /v1/agents/mcps/tools/list 的响应 result。
type ListMcpToolsResult struct {
	// Source 取值 REMOTE（实时拉取成功）或 UNAVAILABLE（本地命令无法预先获取）。
	Source string `json:"source"`
	// Tools 是工具定义列表；Source 为 UNAVAILABLE 时为空。
	Tools []McpTool `json:"tools"`
}

// ListMcpTools 查询一个 MCP 提供的工具列表。
//
// 远程 MCP 拉取失败时返回 424 McpConnectFailed。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *ListMcpToolsResult: 工具列表
//   - error: nil 或 *ServiceError
func (c *Client) ListMcpTools(args *ListMcpToolsArgs) (*ListMcpToolsResult, error) {
	if args == nil {
		return nil, newNilArgsError("ListMcpToolsArgs")
	}
	result := &ListMcpToolsResult{}
	if _, err := c.doJson(pathMcpToolsList, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}
