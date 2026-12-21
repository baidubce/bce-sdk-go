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

// session.go - 会话创建、同步发消息、SSE 事件流、查询与删除接口
package agentworks

import (
	"bufio"
	"encoding/json"
	"fmt"
	"strings"
)

// 会话状态取值。
const (
	SessionStatusCreating     = "CREATING"
	SessionStatusRunning      = "RUNNING"
	SessionStatusPaused       = "PAUSED"
	SessionStatusHibernated   = "HIBERNATED"
	SessionStatusProvisioning = "PROVISIONING"
	SessionStatusFailed       = "FAILED"
	SessionStatusEnded        = "ENDED"
)

// 会话列表兼容筛选取值。State 是已对外暴露的历史参数，新代码请改用 Status。
const (
	// SessionStateActive 只查未结束会话，等价于 Status 传 CREATING、RUNNING、PROVISIONING、PAUSED、HIBERNATED。
	SessionStateActive = "ACTIVE"
	// SessionStateEnded 只查已结束会话，等价于 Status 传 ENDED。
	SessionStateEnded = "ENDED"
)

// CreateSessionArgs 是 POST /v1/agents/sessions 的请求体。
//
// 该接口为异步：返回 Status=CREATING，模型凭据、Skill、沙箱与 Harness 初始化在后台执行。
// 查询到 Status=RUNNING 且 Ended=false 后才能发消息或建立事件流。
type CreateSessionArgs struct {
	// AgentName 是 Agent Def 名称。
	AgentName string `json:"agentName"`
	// ApiKey 是用户自带模型网关凭据，作为 Bearer 注入 Harness。
	// Agent 配置了自定义 baseURL 时必传，凭据不落库。
	ApiKey string `json:"apiKey,omitempty"`
	// EnvVars 是注入 Harness 运行环境的自定义环境变量。不落库。
	EnvVars map[string]string `json:"envVars,omitempty"`
	// FileIds 是挂载到本会话的上传文件 ID，沙箱内放在 /workspace/inputs/<文件名>。
	// 最多 20 个，合计不超过 1GiB，文件须为用户上传且属于调用方。
	FileIds []string `json:"fileIds,omitempty"`
	// IdempotencyKey 是幂等键请求头（不参与 JSON）。同一次逻辑创建及其所有重试使用同一个值，
	// 最长 64 个可见 ASCII 字符；不同会话使用不同值。留空表示不传该头。
	IdempotencyKey string `json:"-"`
}

// CreateSessionResult 是 POST /v1/agents/sessions 的响应 result。
type CreateSessionResult struct {
	// SessionId 是会话 ID，受理后已落库，可查询或删除。
	SessionId string `json:"sessionId"`
	// Status 首次受理返回 CREATING；幂等重放返回该会话当前状态。
	Status string `json:"status"`
	// ExpireAt 是会话总 TTL 到期时间，Unix 毫秒时间戳，不是初始化完成的预计时间。
	ExpireAt int64 `json:"expireAt"`
	// Reused 表示是否复用了同一幂等键对应的既有会话。
	Reused bool `json:"reused"`
}

// CreateSession 使用该 Agent 的最新定义创建一个会话。
//
// PARAMS:
//   - args: 创建参数；建议设置 Args.IdempotencyKey
//
// RETURNS:
//   - *CreateSessionResult: 受理结果
//   - error: nil 或 *ServiceError
func (c *Client) CreateSession(args *CreateSessionArgs) (*CreateSessionResult, error) {
	if args == nil {
		return nil, newNilArgsError("CreateSessionArgs")
	}
	var headers map[string]string
	if args.IdempotencyKey != "" {
		headers = map[string]string{HeaderIdempotencyKey: args.IdempotencyKey}
	}
	result := &CreateSessionResult{}
	if _, err := c.doJson(pathSessionCreate, args, headers, result); err != nil {
		return nil, err
	}
	return result, nil
}

// SendMessageArgs 是 POST /v1/agents/sessions/message 与 SSE 事件流共用的请求体。
type SendMessageArgs struct {
	// SessionId 是会话 ID。
	SessionId string `json:"sessionId"`
	// Text 是用户输入，不能为空。事件流接口中为空串表示纯订阅。
	Text string `json:"text,omitempty"`
	// ApiKey 仅用于唤醒已到期会话时重建沙箱，会话处于 RUNNING 时忽略。
	ApiKey string `json:"apiKey,omitempty"`
	// EnvVars 仅用于唤醒时重新注入的环境变量，RUNNING 时忽略。
	EnvVars map[string]string `json:"envVars,omitempty"`
	// FileIds 是随本条消息附带的上传文件，发给 Agent 前挂进 /workspace/inputs/。
	FileIds []string `json:"fileIds,omitempty"`
}

// MessagePart 是同步发消息响应里的一个回复片段。
type MessagePart struct {
	// Type 取值 step-start、reasoning、text、step-finish。
	Type string `json:"type"`
	// Text 是片段文本。
	Text string `json:"text"`
}

// SendMessageResult 是 POST /v1/agents/sessions/message 的响应 result。
type SendMessageResult struct {
	// Parts 是回复片段数组。思考型模型在 text 前会多一个 reasoning 段。
	Parts []MessagePart `json:"parts"`
	// TurnId 是本轮在会话聊天记录里的 turnId，会话未录聊天记录时为空。
	TurnId string `json:"turnId,omitempty"`
}

// SendMessage 向会话发送一条消息并同步等待完整回复。
//
// 同一会话同时只允许一轮交互；会话忙或仍在创建时返回 409 SessionBusy。
//
// PARAMS:
//   - args: 发送参数
//
// RETURNS:
//   - *SendMessageResult: 回复片段
//   - error: nil 或 *ServiceError
func (c *Client) SendMessage(args *SendMessageArgs) (*SendMessageResult, error) {
	if args == nil {
		return nil, newNilArgsError("SendMessageArgs")
	}
	result := &SendMessageResult{}
	if _, err := c.doJson(pathSessionMessage, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// ChatCompletionDelta 是本帧增量。
type ChatCompletionDelta struct {
	// Role 仅首帧出现，值为 assistant。
	Role string `json:"role,omitempty"`
	// ReasoningContent 是思考过程的增量片段，仅思考型模型有。
	ReasoningContent string `json:"reasoning_content,omitempty"`
	// Content 是最终回答的增量片段。
	Content string `json:"content,omitempty"`
}

// ChatCompletionChoice 是 SSE 帧内的选项，恒为 1 个元素。
type ChatCompletionChoice struct {
	// Index 恒为 0。
	Index int `json:"index"`
	// Delta 是本帧增量，末帧为空对象。
	Delta ChatCompletionDelta `json:"delta"`
	// FinishReason 中间帧为 null，正常末帧为 stop。
	FinishReason *string `json:"finish_reason"`
}

// ChatCompletionUsage 是末帧携带的用量信息。
type ChatCompletionUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
	// CompletionTokensDetails 含思考 token 明细。
	CompletionTokensDetails *CompletionTokensDetails `json:"completion_tokens_details,omitempty"`
	CostUsd                 *float64                 `json:"cost_usd,omitempty"`
	DurationMs              *int64                   `json:"duration_ms,omitempty"`
}

// CompletionTokensDetails 是 completion_tokens 的明细。
type CompletionTokensDetails struct {
	ReasoningTokens int `json:"reasoning_tokens"`
}

// ChatCompletionChunk 是 SSE 事件流中的一帧，结构与 OpenAI Chat Completions 的 chunk 对齐，
// 可直接复用 OpenAI SDK 的解析类型。
type ChatCompletionChunk struct {
	// Id 是本轮响应 ID，形如 chatcmpl-<hex>，一轮内固定。
	Id string `json:"id"`
	// Object 恒为 chat.completion.chunk。
	Object string `json:"object"`
	// Created 是 Unix 秒级时间戳，一轮内固定。
	Created int64 `json:"created"`
	// Model 是模型名，前几帧可能为空，以最后见到的非空值为准。
	Model string `json:"model"`
	// Choices 恒为 1 个元素。
	Choices []ChatCompletionChoice `json:"choices"`
	// Usage 仅末帧携带，可能缺省。
	Usage *ChatCompletionUsage `json:"usage,omitempty"`
}

// sseFrame 是一次 SSE 事件的原始行聚合结果。
type sseFrame struct {
	event string
	data  string
}

// StreamEvents 向会话发送一条消息并订阅其事件流（SSE），逐帧回调。
//
// 服务端把模型输出归一化为 OpenAI Chat Completions 的 chat.completion.chunk 帧：
// 角色帧、思考增量帧（可选）、正文增量帧、末帧（FinishReason=stop 且带 usage），最后是 [DONE]。
// 只有收到 FinishReason=stop 且 [DONE] 才算本轮成功；流在 [DONE] 前结束按断流失败处理。
//
// 建流前的失败（会话不存在、忙、已过期等）以 *ServiceError 返回；建流后的失败以
// event: error 帧下发，本方法把它转换成 *ServiceError 返回，此后流关闭且不会再有 [DONE]。
//
// onChunk 在每收到一个 chat.completion.chunk 帧时被调用，返回非 nil 错误会中断读取并返回该错误。
//
// PARAMS:
//   - args: 发送参数，SessionId 必填，Text 为空表示纯订阅
//   - onChunk: 帧回调，可为 nil
//
// RETURNS:
//   - error: nil 表示正常收到 [DONE]；否则为解析/网络/服务端错误
func (c *Client) StreamEvents(args *SendMessageArgs, onChunk func(*ChatCompletionChunk) error) error {
	if args == nil {
		return newNilArgsError("SendMessageArgs")
	}
	body, err := c.doStream(pathSessionEvents, args, map[string]string{"Accept": "text/event-stream"})
	if err != nil {
		return err
	}
	defer body.Close()

	scanner := bufio.NewScanner(body)
	// 单帧可能含较长的 SQL/工具输出，放宽单行上限。
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)

	frame := &sseFrame{}
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case line == "":
			// 空行表示一帧结束，交给 handleSSEFrame 处理。
			done, err := handleSSEFrame(frame, onChunk)
			if err != nil {
				return err
			}
			if done {
				return nil
			}
			frame = &sseFrame{}
		case strings.HasPrefix(line, ":"):
			// 注释行（如 ": ping"）用于保活，忽略。
		case strings.HasPrefix(line, "event:"):
			frame.event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			data := strings.TrimPrefix(line, "data:")
			data = strings.TrimPrefix(data, " ")
			if frame.data == "" {
				frame.data = data
			} else {
				frame.data += "\n" + data
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read event stream: %w", err)
	}
	// 流在收到 [DONE] 前结束，按断流失败处理。
	return fmt.Errorf("event stream ended before [DONE]")
}

// handleSSEFrame 处理一帧已聚合的 SSE 事件，返回是否遇到 [DONE]（表示本轮结束）。
func handleSSEFrame(frame *sseFrame, onChunk func(*ChatCompletionChunk) error) (bool, error) {
	if frame.event == "error" {
		return false, parseStreamError(frame.data)
	}
	if frame.data == "" {
		return false, nil
	}
	if frame.data == "[DONE]" {
		return true, nil
	}
	chunk := &ChatCompletionChunk{}
	if err := json.Unmarshal([]byte(frame.data), chunk); err != nil {
		return false, fmt.Errorf("decode chunk: %w", err)
	}
	if onChunk != nil {
		if err := onChunk(chunk); err != nil {
			return false, err
		}
	}
	return false, nil
}

// parseStreamError 把 event: error 帧的 data 解析成 *ServiceError。
func parseStreamError(data string) error {
	var envelope struct {
		Code      string        `json:"code"`
		Message   string        `json:"message"`
		Details   []FieldDetail `json:"details"`
		RequestID string        `json:"requestId"`
	}
	if err := json.Unmarshal([]byte(data), &envelope); err != nil {
		return fmt.Errorf("event stream error: %s", data)
	}
	return &ServiceError{
		Code:      envelope.Code,
		Message:   envelope.Message,
		RequestID: envelope.RequestID,
	}
}

// GetSessionArgs 是 POST /v1/agents/sessions/get 的请求体。
type GetSessionArgs struct {
	// SessionId 是会话 ID。
	SessionId string `json:"sessionId"`
}

// SessionDetail 是 POST /v1/agents/sessions/get 的响应 result。
type SessionDetail struct {
	SessionId string `json:"sessionId"`
	// ActorId 是会话归属的员工标识，空串表示管理员建的会话。
	ActorId string `json:"actorId"`
	// Status 是当前会话状态，取值见 SessionStatus* 常量。
	Status string `json:"status"`
	// Ended 为 true 时不能继续对话。
	Ended bool `json:"ended"`
	// EndReason 是结束原因，未结束时省略。
	EndReason string `json:"endReason,omitempty"`
	// Title 是会话标题，尚无消息时为空串。
	Title string `json:"title"`
	// ExpireAt 是会话总 TTL 到期时间，Unix 毫秒时间戳。
	ExpireAt int64 `json:"expireAt"`
	// SpecVersion 是会话创建时快照的 Agent 定义版本。
	SpecVersion int64 `json:"specVersion"`
	// Stale 表示会话使用的定义版本是否已落后于 Agent 当前版本。
	Stale bool `json:"stale"`
}

// GetSession 查询单个会话的状态、标题和到期时间。该接口只读取会话记录，不启动或唤醒沙箱。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *SessionDetail: 会话详情
//   - error: nil 或 *ServiceError
func (c *Client) GetSession(args *GetSessionArgs) (*SessionDetail, error) {
	if args == nil {
		return nil, newNilArgsError("GetSessionArgs")
	}
	result := &SessionDetail{}
	if _, err := c.doJson(pathSessionGet, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListSessionsArgs 是 POST /v1/agents/sessions/list 的请求体。
// 轮询单个会话创建结果时，建议传 SessionId、PageNo=1、PageSize=1 精确查询，
// 且不要传 Status、State，否则会过滤掉失败终态。
type ListSessionsArgs struct {
	// SessionId 按会话 ID 精确筛选；省略或空串表示不按 ID 筛选。
	SessionId string `json:"sessionId,omitempty"`
	// AgentId 按 Agent 精确过滤（ag- 前缀）。
	AgentId string `json:"agentId,omitempty"`
	// ActorId 按会话归属的员工过滤，仅管理员可用；携带 Actor 头的调用方此字段被忽略。
	ActorId string `json:"actorId,omitempty"`
	// State 是已对外暴露的历史参数，保留兼容：ACTIVE 只看未结束 / ENDED 只看已结束 / 空为全部。
	// 与 Status 同时生效（AND 组合），新代码请改用 Status。
	State string `json:"state,omitempty"`
	// Status 按原始会话状态多选筛选，IN 语义：CREATING、RUNNING、PAUSED、HIBERNATED、PROVISIONING、
	// FAILED、ENDED；省略或空数组不过滤，任一非法值返回 400。与 State 同时生效。
	// 取值见 SessionStatus* 常量。不做语义聚合，需要「运行中」时自行传
	// CREATING、RUNNING、PROVISIONING；「未结束」再追加 PAUSED、HIBERNATED。
	Status []string `json:"status,omitempty"`
	// PageNo 页码，默认 1；负数返回 400。
	PageNo int `json:"pageNo,omitempty"`
	// PageSize 每页条数，默认 20，上限 100。
	PageSize int `json:"pageSize,omitempty"`
}

// SessionBrief 是会话列表项。
type SessionBrief struct {
	SessionId string `json:"sessionId"`
	// Title 是会话标题，尚未生成时为空串。
	Title string `json:"title"`
	// AgentId 是所属 Agent 资源 ID（ag- 前缀）。
	AgentId string `json:"agentId"`
	// ActorId 是会话归属的员工标识。
	ActorId string `json:"actorId"`
	// Status 是会话状态，判断是否结束须同时检查 Ended。
	Status string `json:"status"`
	// EndReason 是结束原因，活跃会话为空串。
	EndReason string `json:"endReason"`
	// Ended 表示是否已结束或已回收。
	Ended bool `json:"ended"`
	// CreateTime 是创建时间，RFC3339 UTC。
	CreateTime string `json:"createTime"`
	// LastActiveTime 是最后活跃时间，RFC3339 UTC，可用于计算空闲时长。
	LastActiveTime string `json:"lastActiveTime"`
	// ExpireTime 是当前状态的调度截止时间，不代表会话总 TTL。
	ExpireTime string `json:"expireTime"`
	// HarnessType 是内核类型。
	HarnessType string `json:"harnessType"`
}

// ListSessionsResult 是 POST /v1/agents/sessions/list 的响应 result。
type ListSessionsResult struct {
	Total int64          `json:"total"`
	Size  int            `json:"size"`
	List  []SessionBrief `json:"list"`
}

// ListSessions 分页查询当前账号、当前地域的会话，多个筛选条件同时生效。
//
// 查无匹配会话时返回 Total=0、Size=0、List=[]，不要据此自动创建新会话。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *ListSessionsResult: 列表结果
//   - error: nil 或 *ServiceError
func (c *Client) ListSessions(args *ListSessionsArgs) (*ListSessionsResult, error) {
	if args == nil {
		args = &ListSessionsArgs{}
	}
	args.PageNo = pageNoOrDefault(args.PageNo)
	args.PageSize = pageSizeOrDefault(args.PageSize)
	result := &ListSessionsResult{}
	if _, err := c.doJson(pathSessionList, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// CancelTurnArgs 是 POST /v1/agents/sessions/turn/cancel 的请求体。
type CancelTurnArgs struct {
	// SessionId 是会话 ID。
	SessionId string `json:"sessionId"`
}

// CancelTurnResult 是 POST /v1/agents/sessions/turn/cancel 的响应 result。
type CancelTurnResult struct {
	// CancelRequested 为 true 表示取消信号已投递（当前有进行中的轮次）；false 表示当前没有进行中的轮次。
	CancelRequested bool `json:"cancelRequested"`
}

// CancelTurn 取消会话当前正在进行的轮次。
//
// 本接口异步生效：返回 CancelRequested=true 只表示取消信号已投递，不表示本轮已立即停止。
// 持锁方在下一次会话锁续期时读到取消信号（最晚为锁 TTL 的 1/3，默认约 15 秒）后停止本轮。
// 被取消的那一轮，其 message / events 请求以 499 RequestCanceled 结束；已建立的 SSE 流改为下发
// 终止性 event: error 事件，本方法对应的 StreamEvents 会把它转成 *ServiceError 返回。
//
// 不检查会话状态、不唤醒或重建沙箱：会话不存在或不属于调用方返回 404 SessionNotFound；
// 会话存在但当前空闲时返回 CancelRequested=false。可重复调用：在轮次结束前重复调用仍返回 true。
//
// PARAMS:
//   - args: 取消参数，SessionId 必填
//
// RETURNS:
//   - *CancelTurnResult: 取消信号是否已投递
//   - error: nil 或 *ServiceError
func (c *Client) CancelTurn(args *CancelTurnArgs) (*CancelTurnResult, error) {
	if args == nil {
		return nil, newNilArgsError("CancelTurnArgs")
	}
	result := &CancelTurnResult{}
	if _, err := c.doJson(pathSessionCancel, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteSessionArgs 是 POST /v1/agents/sessions/delete 的请求体。
type DeleteSessionArgs struct {
	// SessionId 是会话 ID。
	SessionId string `json:"sessionId"`
}

// DeleteSessionResult 是 POST /v1/agents/sessions/delete 的响应 result。
type DeleteSessionResult struct {
	// Ok 成功时为 true。
	Ok bool `json:"ok"`
}

// DeleteSession 删除并回收一个会话。支持删除仍在创建的会话，以终止初始化流程。
// 遇到并发状态变化返回 409 SessionBusy 时可稍后重试。
//
// PARAMS:
//   - args: 删除参数
//
// RETURNS:
//   - *DeleteSessionResult: 删除结果
//   - error: nil 或 *ServiceError
func (c *Client) DeleteSession(args *DeleteSessionArgs) (*DeleteSessionResult, error) {
	if args == nil {
		return nil, newNilArgsError("DeleteSessionArgs")
	}
	result := &DeleteSessionResult{}
	if _, err := c.doJson(pathSessionDelete, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}
