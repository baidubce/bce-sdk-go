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

// message.go - 会话聊天记录查询接口
package agentworks

// 聊天记录类型（kind）取值。
const (
	// MessageKindUser 表示用户输入。
	MessageKindUser = "user"
	// MessageKindText 表示模型正文。
	MessageKindText = "text"
	// MessageKindReasoning 表示思考过程。
	MessageKindReasoning = "reasoning"
	// MessageKindToolCall 表示工具调用。
	MessageKindToolCall = "tool_call"
	// MessageKindTurnEnd 表示一轮对话结束。
	MessageKindTurnEnd = "turn_end"
)

// 聊天记录录制状态取值。
const (
	// HistoryStatusRecorded 表示可查。
	HistoryStatusRecorded = "RECORDED"
	// HistoryStatusPurged 表示已过保留期被清理。
	HistoryStatusPurged = "PURGED"
)

// 聊天记录排序取值。
const (
	// MessageOrderAsc 按时间正序。
	MessageOrderAsc = "asc"
	// MessageOrderDesc 按时间倒序（从最新开始），默认值。
	MessageOrderDesc = "desc"
)

// ListMessagesArgs 是 POST /v1/agents/sessions/messages/list 的请求体。
type ListMessagesArgs struct {
	// SessionId 是会话 ID。
	SessionId string `json:"sessionId"`
	// Marker 是上一页返回的 NextMarker，首页不传。
	Marker string `json:"marker,omitempty"`
	// MaxKeys 单页条数，1~200，默认 50。
	MaxKeys int `json:"maxKeys,omitempty"`
	// Order 取值 asc 或 desc，默认 desc（从最新开始）。
	Order string `json:"order,omitempty"`
	// Kinds 只返回指定类型，不传表示全部。取值见 MessageKind* 常量。
	Kinds []string `json:"kinds,omitempty"`
}

// ChatMessage 是一条聊天记录。Truncated 为 true 时 Content 只是预览，
// 完整内容用 GetMessage 获取。
type ChatMessage struct {
	// MessageId 是记录 ID。
	MessageId string `json:"messageId"`
	// TurnId 是所属轮次 ID，同一轮记录共用。
	TurnId string `json:"turnId"`
	// Kind 是记录类型，取值见 MessageKind* 常量。
	Kind string `json:"kind"`
	// Content 是内容。Truncated 为 true 时只是预览。
	Content string `json:"content"`
	// ToolName 是工具名，仅 tool_call 返回。
	ToolName string `json:"toolName,omitempty"`
	// ToolCallId 是工具调用 ID，仅 tool_call 返回。
	ToolCallId string `json:"toolCallId,omitempty"`
	// ToolInput 是工具参数 JSON 字符串，仅 tool_call 返回。
	ToolInput string `json:"toolInput,omitempty"`
	// Status 是 tool_call 的结果（completed/error/interrupted）或 turn_end 的结果
	// （completed/interrupted/record_incomplete）。
	Status string `json:"status,omitempty"`
	// Truncated 为 true 表示内容被截断，完整内容用 GetMessage 获取。
	Truncated bool `json:"truncated"`
	// ContentBytes 是完整内容的字节数。
	ContentBytes int64 `json:"contentBytes"`
	// Usage 是该轮用量，仅 turn_end 可能返回，保持原始 JSON 交由调用方按需解码。
	Usage map[string]interface{} `json:"usage,omitempty"`
	// OccurredAt 是发生时间，RFC3339 UTC。
	OccurredAt string `json:"occurredAt"`
}

// ListMessagesResult 是 POST /v1/agents/sessions/messages/list 的响应 result。
//
// HistoryStatus 为空串表示该会话不录制，PURGED 表示已过保留期被清理，两者 List 都为空。
type ListMessagesResult struct {
	HistoryStatus string        `json:"historyStatus"`
	List          []ChatMessage `json:"list"`
	IsTruncated   bool          `json:"isTruncated"`
	NextMarker    string        `json:"nextMarker,omitempty"`
}

// ListMessages 按游标查询会话聊天记录，沙箱释放后仍可查询。
//
// 查询并发按账号计，超限返回 429 HistoryRateLimited，可退避后重试。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *ListMessagesResult: 记录列表
//   - error: nil 或 *ServiceError
func (c *Client) ListMessages(args *ListMessagesArgs) (*ListMessagesResult, error) {
	if args == nil {
		return nil, newNilArgsError("ListMessagesArgs")
	}
	if args.MaxKeys == 0 {
		args.MaxKeys = 50
	}
	if args.Order == "" {
		args.Order = MessageOrderDesc
	}
	result := &ListMessagesResult{}
	if _, err := c.doJson(pathMessageList, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetMessageArgs 是 POST /v1/agents/sessions/messages/get 的请求体。
type GetMessageArgs struct {
	// SessionId 是会话 ID。
	SessionId string `json:"sessionId"`
	// MessageId 是记录 ID。
	MessageId string `json:"messageId"`
}

// GetMessage 返回单条聊天记录的完整内容，适用于列表中被截断的记录。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *ChatMessage: 完整记录
//   - error: nil 或 *ServiceError
func (c *Client) GetMessage(args *GetMessageArgs) (*ChatMessage, error) {
	if args == nil {
		return nil, newNilArgsError("GetMessageArgs")
	}
	result := &ChatMessage{}
	if _, err := c.doJson(pathMessageGet, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}
