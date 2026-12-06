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

// model.go - 模型服务（模型列表、自定义模型接入点）接口
package agentworks

// 模型来源取值。
const (
	// ModelSourceStarpoint 表示平台预置的星点模型，只读、不可编辑与删除。
	ModelSourceStarpoint = "STARPOINT"
	// ModelSourceCustomEndpoint 表示账号自建的自定义模型接入点。
	ModelSourceCustomEndpoint = "CUSTOM_ENDPOINT"
)

// 模型连通性取值。
const (
	// ConnectivityNone 表示尚未检测。
	ConnectivityNone = "NONE"
	// ConnectivityOk 表示连通。
	ConnectivityOk = "OK"
	// ConnectivityAuthFailed 表示凭据被拒。
	ConnectivityAuthFailed = "AUTH_FAILED"
	// ConnectivityTimeout 表示超时。
	ConnectivityTimeout = "TIMEOUT"
	// ConnectivityUnreachable 表示不可达。
	ConnectivityUnreachable = "UNREACHABLE"
)

// ListModelsArgs 是 POST /v1/agents/models/list 的请求体。
type ListModelsArgs struct {
	// Source 按来源过滤：STARPOINT 或 CUSTOM_ENDPOINT；非法值返回 400。
	Source string `json:"source,omitempty"`
	// ModelNamePrefix 模型名称最左前缀匹配。
	ModelNamePrefix string `json:"modelNamePrefix,omitempty"`
	// PageNo 页码，默认 1；负数返回 400。
	PageNo int `json:"pageNo,omitempty"`
	// PageSize 每页条数，默认 20，上限 100。
	PageSize int `json:"pageSize,omitempty"`
}

// ModelInfo 是模型列表项。
type ModelInfo struct {
	// ModelId 是模型标识，写入 Spec.Model.ModelId 的值。
	ModelId string `json:"modelId"`
	// ModelName 是模型名称。
	ModelName string `json:"modelName"`
	// DisplayName 是展示名。
	DisplayName string `json:"displayName"`
	// Source 是来源：STARPOINT 或 CUSTOM_ENDPOINT。
	Source string `json:"source"`
	// Address 是调用地址；星点模型为「平台预置」，自建模型为 baseURL。
	Address string `json:"address"`
	// ContextWindow 是上下文窗口展示串，如 128K。
	ContextWindow string `json:"contextWindow"`
	// MaxOutput 是最大输出展示串，如 16K。
	MaxOutput string `json:"maxOutput"`
	// Connectivity 是连通性：NONE、OK、AUTH_FAILED、TIMEOUT、UNREACHABLE。
	Connectivity string `json:"connectivity"`
	// KeyHint 是 apiKey 末 4 位，仅自建模型返回。
	KeyHint string `json:"keyHint,omitempty"`
	// ReferencedAgentCount 是当前引用该模型的 Agent 数。
	ReferencedAgentCount int64 `json:"referencedAgentCount"`
	// Editable 表示是否可编辑，星点模型恒为 false。
	Editable bool `json:"editable"`
	// IsDefault 表示是否为默认模型。
	IsDefault bool `json:"isDefault"`
	// ServiceId 是自建模型的资源 ID（ms- 前缀），星点模型为空。
	ServiceId string `json:"serviceId,omitempty"`
	// DownstreamModelId 是运行期传给下游的 model 参数，仅自建模型返回。
	DownstreamModelId string `json:"downstreamModelId,omitempty"`
	// ContextWindowValue 是上下文窗口 token 精确值，仅自建模型返回。
	ContextWindowValue int `json:"contextWindowValue,omitempty"`
	// MaxOutputValue 是最大输出 token 精确值，仅自建模型返回。
	MaxOutputValue int `json:"maxOutputValue,omitempty"`
	// UpdateTime 是更新时间，RFC3339 UTC。
	UpdateTime string `json:"updateTime,omitempty"`
}

// ListModelsResult 是 POST /v1/agents/models/list 的响应 result。
type ListModelsResult struct {
	// Models 是当前页模型列表。
	Models []ModelInfo `json:"models"`
	// Total 是总条数。
	Total int64 `json:"total"`
	// Size 是本页实际条数。
	Size int `json:"size"`
}

// ListModels 查询当前账号下可选的模型，包括平台预置的星点模型和账号自建的自定义接入点。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *ListModelsResult: 模型列表
//   - error: nil 或 *ServiceError
func (c *Client) ListModels(args *ListModelsArgs) (*ListModelsResult, error) {
	if args == nil {
		args = &ListModelsArgs{}
	}
	args.PageNo = pageNoOrDefault(args.PageNo)
	args.PageSize = pageSizeOrDefault(args.PageSize)
	result := &ListModelsResult{}
	if _, err := c.doJson(pathModelList, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateModelServiceArgs 是 POST /v1/agents/createModelService 的请求体。
//
// Source 仅支持 CUSTOM_ENDPOINT；ModelName 账号内唯一且不得与星点模型重名，创建后不可修改；
// BaseURL 必须是 https 公网地址，拒绝回环、私网、链路本地等非公网地址；ApiKey 加密存储，
// 响应和列表均不回显，仅返回末 4 位。
type CreateModelServiceArgs struct {
	// Source 仅支持 CUSTOM_ENDPOINT。
	Source string `json:"source"`
	// ModelName 是模型名称，1~40 字符，账号内唯一，且不得与星点模型重名。
	ModelName string `json:"modelName"`
	// DownstreamModelId 是运行期发给下游的 model 参数，不超过 128 字符；为空时运行期取 ModelName。
	DownstreamModelId string `json:"downstreamModelId,omitempty"`
	// BaseURL 是模型服务地址，必须为 https 公网地址，不超过 512 字符。
	BaseURL string `json:"baseURL"`
	// ApiKey 是模型服务凭据，不超过 512 字节。
	ApiKey string `json:"apiKey"`
	// ContextWindow 是上下文窗口 token 数，必须为正整数。
	ContextWindow int `json:"contextWindow"`
	// MaxOutput 是单次回复最大输出 token 数，必须为正整数且不超过 ContextWindow。
	MaxOutput int `json:"maxOutput"`
}

// ModelServiceResult 是新建/编辑/删除自定义模型接入点的响应 result。
type ModelServiceResult struct {
	// ServiceId 是自建模型资源 ID，ms- 前缀。
	ServiceId string `json:"serviceId"`
	// ModelName 是模型名称。
	ModelName string `json:"modelName"`
	// Source 固定为 CUSTOM_ENDPOINT。
	Source string `json:"source"`
}

// CreateModelService 在账号级模型服务注册表中新建一个自定义模型接入点。
//
// PARAMS:
//   - args: 创建参数
//
// RETURNS:
//   - *ModelServiceResult: 新建结果
//   - error: nil 或 *ServiceError
func (c *Client) CreateModelService(args *CreateModelServiceArgs) (*ModelServiceResult, error) {
	if args == nil {
		return nil, newNilArgsError("CreateModelServiceArgs")
	}
	result := &ModelServiceResult{}
	if _, err := c.doJson(pathModelCreate, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateModelServiceArgs 是 POST /v1/agents/updateModelService 的请求体。
//
// ModelName 创建后不可修改，本结构不提供该字段。ApiKey 传空或省略表示保留原值，
// 其余字段均需完整传入。
type UpdateModelServiceArgs struct {
	// ServiceId 是自建模型资源 ID（ms- 前缀）。
	ServiceId string `json:"serviceId"`
	// DownstreamModelId 是运行期发给下游的 model 参数，不超过 128 字符。
	DownstreamModelId string `json:"downstreamModelId,omitempty"`
	// BaseURL 是模型服务地址，必须为 https 公网地址，不超过 512 字符。
	BaseURL string `json:"baseURL"`
	// ApiKey 传空或省略表示保留原值。
	ApiKey string `json:"apiKey,omitempty"`
	// ContextWindow 是上下文窗口 token 数，必须为正整数。
	ContextWindow int `json:"contextWindow"`
	// MaxOutput 是单次回复最大输出 token 数，必须为正整数且不超过 ContextWindow。
	MaxOutput int `json:"maxOutput"`
}

// UpdateModelService 编辑一个已存在的自定义模型接入点。
//
// PARAMS:
//   - args: 编辑参数
//
// RETURNS:
//   - *ModelServiceResult: 编辑结果
//   - error: nil 或 *ServiceError
func (c *Client) UpdateModelService(args *UpdateModelServiceArgs) (*ModelServiceResult, error) {
	if args == nil {
		return nil, newNilArgsError("UpdateModelServiceArgs")
	}
	result := &ModelServiceResult{}
	if _, err := c.doJson(pathModelUpdate, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteModelServiceArgs 是 POST /v1/agents/deleteModelService 的请求体。
type DeleteModelServiceArgs struct {
	// ServiceId 是自建模型资源 ID（ms- 前缀）。
	ServiceId string `json:"serviceId"`
}

// DeleteModelService 删除一个自定义模型接入点。模型仍被 Agent 引用时返回 409 ModelServiceInUse。
//
// PARAMS:
//   - args: 删除参数
//
// RETURNS:
//   - *ModelServiceResult: 被删除记录的 serviceId 与 modelName
//   - error: nil 或 *ServiceError
func (c *Client) DeleteModelService(args *DeleteModelServiceArgs) (*ModelServiceResult, error) {
	if args == nil {
		return nil, newNilArgsError("DeleteModelServiceArgs")
	}
	result := &ModelServiceResult{}
	if _, err := c.doJson(pathModelDelete, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// CheckModelConnectivityArgs 是 POST /v1/agents/checkModelConnectivity 的请求体。
//
// 传 ServiceId 时检测已保存的配置，并把检测结果回写到该记录；
// 未传 ServiceId 时按临时传入的 BaseURL 与 ApiKey 即时探测，不落库。
type CheckModelConnectivityArgs struct {
	// ServiceId 检测已保存的模型服务，与 BaseURL、ApiKey 二选一。
	ServiceId string `json:"serviceId,omitempty"`
	// BaseURL 未传 ServiceId 时按临时参数即时探测。
	BaseURL string `json:"baseURL,omitempty"`
	// ApiKey 与 BaseURL 配套传入。
	ApiKey string `json:"apiKey,omitempty"`
}

// CheckModelConnectivityResult 是 POST /v1/agents/checkModelConnectivity 的响应 result。
//
// 请求成功即返回 200，检测结论在 Connectivity 字段中，不通过 HTTP 状态码表达。
type CheckModelConnectivityResult struct {
	// Connectivity 取值 NONE、OK、AUTH_FAILED、TIMEOUT、UNREACHABLE。
	Connectivity string `json:"connectivity"`
}

// CheckModelConnectivity 检测一个模型接入点的连通性。
//
// PARAMS:
//   - args: 检测参数
//
// RETURNS:
//   - *CheckModelConnectivityResult: 检测结论
//   - error: nil 或 *ServiceError
func (c *Client) CheckModelConnectivity(args *CheckModelConnectivityArgs) (*CheckModelConnectivityResult, error) {
	if args == nil {
		return nil, newNilArgsError("CheckModelConnectivityArgs")
	}
	result := &CheckModelConnectivityResult{}
	if _, err := c.doJson(pathModelCheckConn, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}
