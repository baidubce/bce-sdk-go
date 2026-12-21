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

// Package agentworks 提供百度智能云 AgentWorks 托管平台（agentworks-harness）的 Go SDK。
//
// 平台由控制面（cp）与运行时（rt）两个服务组成，两者共用同一服务域名、按路径区分：
//   - 控制面：Agent 定义、模型服务、MCP、聊天记录、账号文件
//   - 运行时：会话创建、同步发消息、SSE 事件流、会话查询与回收
//
// 所有接口均为 POST，请求体与响应体为 JSON（文件上传为 multipart/form-data，
// 文件下载与 SSE 事件流为流式响应）。成功响应统一包裹为 {"result": ..., "requestId": ...}，
// 失败响应为 {"code": ..., "message": ..., "requestId": ...}。
//
// 错误统一以 *ServiceError 返回，调用方应按 Code 而非仅按 HTTP 状态码族决定处理策略：
// 4xx 多为可自行处理的拒绝（参数、配额、冲突、等待），424 表示下游暂态失败可重试，
// 429 表示限流需退避，5xx 才表示服务端确有故障。
package agentworks

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/baidubce/bce-sdk-go/bce"
	bcehttp "github.com/baidubce/bce-sdk-go/http"
)

const (
	// URI_PREFIX 是接口路径公共前缀，对外路径形如 /v1/agents/create。
	URI_PREFIX = bce.URI_PREFIX + "v1"

	// DEFAULT_AGENTWORKS_ENDPOINT 是北京地域的服务域名。控制面与运行时共用。
	DEFAULT_AGENTWORKS_ENDPOINT = "aw-harness." + bce.DEFAULT_REGION + ".baidubce.com"

	// DEFAULT_REGION 是本 SDK 的默认地域标识。
	DEFAULT_REGION = bce.DEFAULT_REGION

	// HeaderIdempotencyKey 是建会话的幂等键请求头。
	HeaderIdempotencyKey = "Idempotency-Key"
	// HeaderActorId 是企业后端代员工操作的操作者标识请求头。
	HeaderActorId = "X-Agentworks-Actor-Id"
	// HeaderAuthToken 是运行时支持的 IAM API Key 鉴权头（bce-v3/ALTAK-<AK>/<SK>）。
	HeaderAuthToken = "X-Auth-Token"
	// HeaderRequestId 是请求/响应链路追踪头，与 BCE 公共头一致。
	HeaderRequestId = bcehttp.BCE_REQUEST_ID
)

// 各接口路径。集中定义，避免字面量散落导致漏改。
const (
	pathAgentCreate    = URI_PREFIX + "/agents/create"
	pathAgentUpdate    = URI_PREFIX + "/agents/update"
	pathAgentGet       = URI_PREFIX + "/agents/get"
	pathAgentList      = URI_PREFIX + "/agents/list"
	pathAgentDelete    = URI_PREFIX + "/agents/delete"
	pathModelList      = URI_PREFIX + "/agents/models/list"
	pathModelCreate    = URI_PREFIX + "/agents/createModelService"
	pathModelUpdate    = URI_PREFIX + "/agents/updateModelService"
	pathModelDelete    = URI_PREFIX + "/agents/deleteModelService"
	pathModelCheckConn = URI_PREFIX + "/agents/checkModelConnectivity"
	pathMcpCreate      = URI_PREFIX + "/agents/mcps/create"
	pathMcpUpdate      = URI_PREFIX + "/agents/mcps/update"
	pathMcpGet         = URI_PREFIX + "/agents/mcps/get"
	pathMcpList        = URI_PREFIX + "/agents/mcps/list"
	pathMcpDelete      = URI_PREFIX + "/agents/mcps/delete"
	pathMcpToolsList   = URI_PREFIX + "/agents/mcps/tools/list"
	pathSessionCreate  = URI_PREFIX + "/agents/sessions"
	pathSessionMessage = URI_PREFIX + "/agents/sessions/message"
	pathSessionEvents  = URI_PREFIX + "/agents/sessions/events"
	pathSessionGet     = URI_PREFIX + "/agents/sessions/get"
	pathSessionList    = URI_PREFIX + "/agents/sessions/list"
	pathSessionDelete  = URI_PREFIX + "/agents/sessions/delete"
	pathSessionCancel  = URI_PREFIX + "/agents/sessions/turn/cancel"
	pathMessageList    = URI_PREFIX + "/agents/sessions/messages/list"
	pathMessageGet     = URI_PREFIX + "/agents/sessions/messages/get"
	pathFileUpload     = URI_PREFIX + "/agents/files/upload"
	pathFileList       = URI_PREFIX + "/agents/files/list"
	pathFileDownload   = URI_PREFIX + "/agents/files/download"
	pathFileDelete     = URI_PREFIX + "/agents/files/delete"
)

// Client 是 AgentWorks 服务的客户端，内嵌 *bce.BceClient 复用统一的签名与传输能力。
type Client struct {
	*bce.BceClient
	// pathPrefix 是调用方追加的路径前缀。经控制台网关调用时需设为 /api/agentworks/harness，
	// 直连服务域名时留空。
	pathPrefix string
	// actorId 非空时，除 adminOnlyPaths 里的企业共享资产管理接口外，其余请求都带
	// X-Agentworks-Actor-Id，表示代该员工操作。会话与文件类接口会因此收窄到该员工的资源；
	// Def、模型服务、MCP 等管理接口只允许管理员调用，带上该头会被服务端判成员工而返回 403，
	// 所以这些路径由 adminOnlyPaths 抑制。
	actorId string
}

// NewClient 使用 AK/SK 创建 AgentWorks 客户端。
//
// PARAMS:
//   - ak: Access Key ID
//   - sk: Secret Access Key
//   - endpoint: 服务域名，为空时使用北京地域默认域名
func NewClient(ak, sk, endpoint string) (*Client, error) {
	if len(endpoint) == 0 {
		endpoint = DEFAULT_AGENTWORKS_ENDPOINT
	}
	client, err := bce.NewBceClientWithAkSk(ak, sk, endpoint)
	if err != nil {
		return nil, err
	}
	return &Client{BceClient: client}, nil
}

// SetPathPrefix 设置调用方的路径前缀，返回自身以支持链式调用。
// 经控制台网关调用时传 /api/agentworks/harness，直连服务域名时传空串。
func (c *Client) SetPathPrefix(prefix string) *Client {
	c.pathPrefix = prefix
	return c
}

// PathPrefix 返回当前设置的路径前缀。
func (c *Client) PathPrefix() string {
	return c.pathPrefix
}

// SetActorId 设置代操作员工标识，返回自身以支持链式调用。传空串表示以管理员身份调用。
//
// 设置后，SDK 给绝大多数请求带上 X-Agentworks-Actor-Id，只对仅管理员可调用的管理接口
// （见 AdminOnlyPaths）省略。真正按员工隔离的资源只有会话与文件；只读查询仍按账号可见，
// 管理接口始终以管理员身份执行。调用方一次设置即可，无需逐接口判断。
func (c *Client) SetActorId(actorId string) *Client {
	c.actorId = actorId
	return c
}

// ActorId 返回当前设置的代操作员工标识。
func (c *Client) ActorId() string {
	return c.actorId
}

// AdminOnlyPaths 返回仅管理员可调用、SDK 不发送 X-Agentworks-Actor-Id 的接口路径。
//
// 其余接口在设置过 actorId 后都会带该头。顺序不保证。
func AdminOnlyPaths() []string {
	paths := make([]string, 0, len(adminOnlyPaths))
	for path := range adminOnlyPaths {
		paths = append(paths, path)
	}
	return paths
}

// url 把接口路径与调用方的路径前缀拼接成最终请求路径。
func (c *Client) url(path string) string {
	return c.pathPrefix + path
}

// adminOnlyPaths 是仅管理员可调用、SDK 不发送 X-Agentworks-Actor-Id 的接口。
//
// 服务端把这些接口放在 RequireAdmin 之后：请求一旦带 X-Agentworks-Actor-Id 就被判成员工身份，
// 直接返回 403。其余接口带该头不报错 —— 会话与文件按员工隔离，只读查询忽略该头。
//
// 列「不能带」的路径而不是「能带」的，是为了让漏维护的失败方向是安全的：服务端新增一个应冒员工
// 身份的接口而这里没同步时，请求仍然带头，最坏是显式 403 或不生效；反过来维护「能带」的名单，
// 漏列会让请求静默退回管理员身份，造成跨用户可见的越权。
var adminOnlyPaths = map[string]struct{}{
	// Agent Def 与草稿：企业共享资产，只有管理员能写。
	pathAgentCreate: {},
	pathAgentUpdate: {},
	pathAgentDelete: {},
	// 模型服务：同上。
	pathModelCreate:    {},
	pathModelUpdate:    {},
	pathModelDelete:    {},
	pathModelCheckConn: {},
	// MCP 定义与工具探测：同上。
	pathMcpCreate:    {},
	pathMcpUpdate:    {},
	pathMcpDelete:    {},
	pathMcpToolsList: {},
}

// headers 返回该接口需要额外携带的请求头。设置过 actorId 时，除 adminOnlyPaths 里的
// 管理接口外，其余接口都带 X-Agentworks-Actor-Id。
func (c *Client) headers(path string) map[string]string {
	if c.actorId == "" {
		return nil
	}
	if _, ok := adminOnlyPaths[path]; ok {
		return nil
	}
	return map[string]string{HeaderActorId: c.actorId}
}

// jsonEnvelope 是成功响应的通用包裹。result 延迟到具体接口再二次解码。
type jsonEnvelope struct {
	Result    json.RawMessage `json:"result"`
	RequestID string          `json:"requestId"`
}

// ServiceError 是 AgentWorks 返回的业务错误，携带错误码、服务端文案与 requestId。
//
// 服务端在参数校验失败时还会回带 details[] 逐字段明细，但底层 bce.BceClient 在解析失败响应时
// 只保留 code / message，details 会被丢弃；需要逐字段错误时请用 Code 与 Message 定位字段。
type ServiceError struct {
	// Code 是对外契约的错误码，如 InvalidArgument、AgentDefNotFound、SessionBusy。
	Code string
	// Message 是服务端返回的脱敏文案。
	Message string
	// RequestID 用于排查问题，请一并提供维护方。
	RequestID string
	// StatusCode 是 HTTP 状态码。
	StatusCode int
}

func (e *ServiceError) Error() string {
	return fmt.Sprintf("[StatusCode: %d; Code: %s; Message: %s; RequestId: %s]",
		e.StatusCode, e.Code, e.Message, e.RequestID)
}

// doJson 发送一个 JSON 请求并把成功响应的 result 解码到 out。
//
// PARAMS:
//   - path: 接口路径
//   - body: 请求体，nil 表示无请求体
//   - extraHeaders: 额外的请求头，可为 nil
//   - out: 成功响应的 result 解码目标；nil 表示忽略响应体
//
// RETURNS:
//   - string: 服务端回带的 requestId
//   - error: nil 或 *ServiceError 等
func (c *Client) doJson(path string, body interface{}, extraHeaders map[string]string, out interface{}) (string, error) {
	req := &bce.BceRequest{}
	req.SetMethod(bcehttp.POST)
	req.SetUri(c.url(path))
	for k, v := range c.headers(path) {
		req.SetHeader(k, v)
	}
	for k, v := range extraHeaders {
		req.SetHeader(k, v)
	}
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return "", fmt.Errorf("marshal request body: %w", err)
		}
		if err := setJsonBody(req, bodyBytes); err != nil {
			return "", err
		}
	}

	resp := &bce.BceResponse{}
	if err := c.SendRequest(req, resp); err != nil {
		return resp.RequestId(), toServiceError(err, resp)
	}
	defer resp.Body().Close()

	requestID := resp.RequestId()
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body())
		return requestID, nil
	}
	envelope := &jsonEnvelope{}
	if err := json.NewDecoder(resp.Body()).Decode(envelope); err != nil {
		return requestID, fmt.Errorf("decode response: %w", err)
	}
	if requestID == "" {
		requestID = envelope.RequestID
	}
	if len(envelope.Result) == 0 || string(envelope.Result) == "null" {
		return requestID, nil
	}
	if err := json.Unmarshal(envelope.Result, out); err != nil {
		return requestID, fmt.Errorf("decode result: %w", err)
	}
	return requestID, nil
}

// doStream 发送一个 JSON 请求并返回未读取的响应体，供 SSE 与文件下载等流式接口使用。
// 调用方负责关闭返回的 ReadCloser。
func (c *Client) doStream(path string, body interface{}, extraHeaders map[string]string) (io.ReadCloser, error) {
	req := &bce.BceRequest{}
	req.SetMethod(bcehttp.POST)
	req.SetUri(c.url(path))
	for k, v := range c.headers(path) {
		req.SetHeader(k, v)
	}
	for k, v := range extraHeaders {
		req.SetHeader(k, v)
	}
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		if err := setJsonBody(req, bodyBytes); err != nil {
			return nil, err
		}
	}

	resp := &bce.BceResponse{}
	if err := c.SendRequest(req, resp); err != nil {
		return nil, toServiceError(err, resp)
	}
	return resp.Body(), nil
}

// toServiceError 把底层错误转换成本包的 *ServiceError。
// 底层 BceClient 在收到失败响应时已把 code / message / requestId 解析进 *bce.BceServiceError，
// 这里只做类型收敛，让调用方不必 import bce 包判断错误种类。
func toServiceError(err error, resp *bce.BceResponse) error {
	if serviceErr, ok := err.(*bce.BceServiceError); ok {
		requestID := serviceErr.RequestId
		if requestID == "" && resp != nil {
			requestID = resp.RequestId()
		}
		return &ServiceError{
			Code:       serviceErr.Code,
			Message:    serviceErr.Message,
			RequestID:  requestID,
			StatusCode: serviceErr.StatusCode,
		}
	}
	return err
}

// setJsonBody 把 JSON 字节设为请求体，显式带上 Content-Type 与 Content-Length。
func setJsonBody(req *bce.BceRequest, bodyBytes []byte) error {
	body, err := bce.NewBodyFromBytes(bodyBytes)
	if err != nil {
		return err
	}
	req.SetHeader(bcehttp.CONTENT_TYPE, "application/json")
	req.SetBody(body)
	return nil
}

// setRawBody 把任意 io.ReadCloser 设为请求体，用于 multipart 上传等非 JSON 请求体。
// size 为 -1 时使用分块传输。
func setRawBody(req *bce.BceRequest, stream io.ReadCloser, size int64, contentType string) {
	body := &bce.Body{}
	body.SetStream(stream)
	body.SetSize(size)
	req.SetHeader(bcehttp.CONTENT_TYPE, contentType)
	req.SetBody(body)
}

// pageNoOrDefault 在分页页码为 0 时回落 1；负数原样透传，由服务端返回 400。
func pageNoOrDefault(v int) int {
	if v == 0 {
		return 1
	}
	return v
}

// pageSizeOrDefault 在分页条数为 0 时回落 20；负数与超上限原样透传，由服务端返回 400。
func pageSizeOrDefault(v int) int {
	if v == 0 {
		return 20
	}
	return v
}
