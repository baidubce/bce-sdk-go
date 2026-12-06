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

// agent.go - Agent 定义的增删改查接口
package agentworks

import "encoding/json"

// CreateAgentArgs 是 POST /v1/agents/create 的请求体。
//
// 同一账号下 Metadata.Name 已存在时返回 409 AgentDefAlreadyExists，不覆盖既有定义。
// 声明 Spec.Network.CrossVpc 的 Agent 为异步创建：响应 Status=creating，
// 需轮询 GetAgent 直到 Status=created 后才能创建会话。
type CreateAgentArgs struct {
	Metadata Metadata `json:"metadata"`
	Spec     Spec     `json:"spec"`
}

// CreateAgentResult 是 POST /v1/agents/create 的响应 result。
type CreateAgentResult struct {
	// AgentId 是平台分配的资源 ID，ag- 前缀。
	AgentId string `json:"agentId"`
	// AgentName 是 Agent 名称。
	AgentName string `json:"agentName"`
	// Version 是配置版本号，服务端自增。
	Version int64 `json:"version"`
	// HarnessType 是内核类型。
	HarnessType string `json:"harnessType"`
	// Status 是 Agent 状态：creating、created、failed、deleting。
	Status string `json:"status"`
}

// CreateAgent 创建一个新的 Agent 定义。
//
// PARAMS:
//   - args: 创建参数
//
// RETURNS:
//   - *CreateAgentResult: 创建结果
//   - error: nil 或 *ServiceError
func (c *Client) CreateAgent(args *CreateAgentArgs) (*CreateAgentResult, error) {
	if args == nil {
		return nil, newNilArgsError("CreateAgentArgs")
	}
	result := &CreateAgentResult{}
	if _, err := c.doJson(pathAgentCreate, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateAgentArgs 是 POST /v1/agents/update 的请求体。
//
// 不支持修改 Metadata.Name，它是稳定业务键。AgentId 是可选定位断言：与 Metadata.Name 合取，
// 对不上返回 404；按 AgentId 能找到但 Name 不一致时返回 400。
type UpdateAgentArgs struct {
	// AgentId 是可选定位断言（ag- 前缀）。
	AgentId  string     `json:"agentId,omitempty"`
	Metadata Metadata   `json:"metadata"`
	Spec     UpdateSpec `json:"spec"`
}

// UpdateAgentResult 是 POST /v1/agents/update 的响应 result。
type UpdateAgentResult struct {
	// AgentId 是平台分配的资源 ID，更新时保持不变。
	AgentId string `json:"agentId"`
	// AgentName 是 Agent 名称。
	AgentName string `json:"agentName"`
	// Version 是本次更新后的配置版本号。
	Version int64 `json:"version"`
	// HarnessType 是内核类型。
	HarnessType string `json:"harnessType"`
	// Status 保持更新前的值。
	Status string `json:"status"`
}

// UpdateAgent 更新一个已存在的 Agent 定义，覆盖 description、spec 及编译产物。
//
// PARAMS:
//   - args: 更新参数
//
// RETURNS:
//   - *UpdateAgentResult: 更新结果
//   - error: nil 或 *ServiceError
func (c *Client) UpdateAgent(args *UpdateAgentArgs) (*UpdateAgentResult, error) {
	if args == nil {
		return nil, newNilArgsError("UpdateAgentArgs")
	}
	result := &UpdateAgentResult{}
	if _, err := c.doJson(pathAgentUpdate, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetAgentArgs 是 POST /v1/agents/get 的请求体。
// AgentName 与 AgentId 至少传一个；同时传时是合取关系，对不上返回 404。
type GetAgentArgs struct {
	AgentName string `json:"agentName,omitempty"`
	AgentId   string `json:"agentId,omitempty"`
}

// AgentDetail 是 POST /v1/agents/get 的响应 result。
type AgentDetail struct {
	// AgentId 是资源 ID，ag- 前缀。
	AgentId string `json:"agentId"`
	// AgentName 是 Agent 名称。
	AgentName string `json:"agentName"`
	// Description 是 Agent 描述，可为空串。
	Description string `json:"description"`
	// Version 是配置版本。
	Version int64 `json:"version"`
	// HarnessType 是内核类型。
	HarnessType string `json:"harnessType"`
	// CreateTime 是创建时间，RFC3339 UTC。
	CreateTime string `json:"createTime"`
	// UpdateTime 是更新时间，RFC3339 UTC。
	UpdateTime string `json:"updateTime"`
	// Status 取值 creating、created、failed、deleting。
	Status string `json:"status"`
	// Def 是完整 Agent 定义原文，键名已归一为 lowerCamelCase。
	Def AgentDef `json:"def"`
}

// AgentDef 是查询详情回带的 Agent 定义原文，结构同创建请求的 metadata 与 spec。
type AgentDef struct {
	Metadata Metadata `json:"metadata"`
	// Spec 保持原始 JSON，因为不同内核的 harnessConfig 结构不同，交给调用方按需解码，
	// 例如 json.Unmarshal(detail.Def.Spec, &agentworks.Spec{})。
	Spec json.RawMessage `json:"spec"`
}

// GetAgent 查询单个 Agent 的完整定义与状态。
//
// PARAMS:
//   - args: 寻址参数，AgentName 与 AgentId 至少一个非空
//
// RETURNS:
//   - *AgentDetail: Agent 详情
//   - error: nil 或 *ServiceError
func (c *Client) GetAgent(args *GetAgentArgs) (*AgentDetail, error) {
	if args == nil {
		return nil, newNilArgsError("GetAgentArgs")
	}
	result := &AgentDetail{}
	if _, err := c.doJson(pathAgentGet, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListAgentsArgs 是 POST /v1/agents/list 的请求体。
type ListAgentsArgs struct {
	// AgentNamePrefix 是名称最左前缀匹配。
	AgentNamePrefix string `json:"agentNamePrefix,omitempty"`
	// HarnessType 等值过滤，不校验是否为已注册内核。
	HarnessType string `json:"harnessType,omitempty"`
	// Status 按状态过滤：creating、created、failed、deleting；空即不过滤。
	Status string `json:"status,omitempty"`
	// PageNo 页码，默认 1；负数返回 400。
	PageNo int `json:"pageNo,omitempty"`
	// PageSize 每页条数，默认 20，上限 100。
	PageSize int `json:"pageSize,omitempty"`
}

// AgentBrief 是列表项，不含 Def 原文。
type AgentBrief struct {
	AgentId     string `json:"agentId"`
	AgentName   string `json:"agentName"`
	Description string `json:"description"`
	Version     int64  `json:"version"`
	HarnessType string `json:"harnessType"`
	Status      string `json:"status"`
	// CreateTime 是创建时间，RFC3339 UTC，零值为空串。
	CreateTime string `json:"createTime"`
	// UpdateTime 是更新时间，RFC3339 UTC，零值为空串。
	UpdateTime string `json:"updateTime"`
}

// ListAgentsResult 是 POST /v1/agents/list 的响应 result。
type ListAgentsResult struct {
	// Total 是满足筛选条件的总条数。
	Total int64 `json:"total"`
	// Size 是本页实际条数。
	Size int `json:"size"`
	// List 是列表项数组，按创建时间倒序。
	List []AgentBrief `json:"list"`
}

// ListAgents 分页查询当前账号下的 Agent，支持按名称前缀、内核类型和状态过滤。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *ListAgentsResult: 列表结果
//   - error: nil 或 *ServiceError
func (c *Client) ListAgents(args *ListAgentsArgs) (*ListAgentsResult, error) {
	if args == nil {
		args = &ListAgentsArgs{}
	}
	args.PageNo = pageNoOrDefault(args.PageNo)
	args.PageSize = pageSizeOrDefault(args.PageSize)
	result := &ListAgentsResult{}
	if _, err := c.doJson(pathAgentList, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteAgentArgs 是 POST /v1/agents/delete 的请求体。
// AgentName 与 AgentId 至少传一个；同时传时是合取关系。
type DeleteAgentArgs struct {
	AgentName string `json:"agentName,omitempty"`
	AgentId   string `json:"agentId,omitempty"`
}

// DeleteAgentResult 是 POST /v1/agents/delete 的响应 result，回带被删除记录的身份供审计对账。
type DeleteAgentResult struct {
	AgentId   string `json:"agentId"`
	AgentName string `json:"agentName"`
}

// DeleteAgent 删除一个 Agent 定义。其下所有会话必须已结束，否则返回 409 AgentDefInUse。
//
// PARAMS:
//   - args: 寻址参数
//
// RETURNS:
//   - *DeleteAgentResult: 被删除记录的身份
//   - error: nil 或 *ServiceError
func (c *Client) DeleteAgent(args *DeleteAgentArgs) (*DeleteAgentResult, error) {
	if args == nil {
		return nil, newNilArgsError("DeleteAgentArgs")
	}
	result := &DeleteAgentResult{}
	if _, err := c.doJson(pathAgentDelete, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}
