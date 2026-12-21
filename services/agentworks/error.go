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

// error.go - 本包的参数错误与错误码常量
package agentworks

import "fmt"

// 常用对外错误码。服务端的错误码全集以万卷「API参考」各接口页为准，这里只列出 SDK 内
// 文档与注释高频引用的一部分，便于调用方按 Code 分支处理，避免硬编码字符串。
const (
	CodeInvalidArgument       = "InvalidArgument"
	CodeForbidden             = "Forbidden"
	CodeAgentDefNotFound      = "AgentDefNotFound"
	CodeAgentDefAlreadyExists = "AgentDefAlreadyExists"
	CodeAgentDefInUse         = "AgentDefInUse"
	CodeAgentDefNotReady      = "AgentDefNotReady"
	CodeAgentDefFailed        = "AgentDefFailed"
	CodeAgentDefQuotaExceeded = "AgentDefQuotaExceeded"
	CodeModelServiceNotFound  = "ModelServiceNotFound"
	CodeModelServiceInUse     = "ModelServiceInUse"
	CodeMcpNotFound           = "McpNotFound"
	CodeMcpInUse              = "McpInUse"
	CodeMcpVersionConflict    = "McpVersionConflict"
	CodeMcpConnectFailed      = "McpConnectFailed"
	CodeSessionNotFound       = "SessionNotFound"
	CodeSessionBusy           = "SessionBusy"
	CodeSessionExpired        = "SessionExpired"
	CodeSessionQuotaExceeded  = "SessionQuotaExceeded"
	CodeHarnessTimeout        = "HarnessTimeout"
	CodeHarnessRequestFailed  = "HarnessRequestFailed"
	CodeRequestCanceled       = "RequestCanceled"
	CodeHistoryRateLimited    = "HistoryRateLimited"
	CodeMessageNotFound       = "MessageNotFound"
	CodeFileNotFound          = "FileNotFound"
	CodeFileQuotaExceeded     = "FileQuotaExceeded"
	CodeFileTooLarge          = "FileTooLarge"
	CodePersistFailed         = "PersistFailed"
	CodeInternal              = "Internal"
)

// FieldDetail 是参数校验失败时的逐字段错误，出现在错误响应的 details 数组与 event: error 帧中。
type FieldDetail struct {
	// Field 是出错的字段名，如 metadata.name。
	Field string `json:"field"`
	// Message 是该字段的错误说明。
	Message string `json:"message"`
}

// ErrNilArgs 表示调用方传入了 nil 参数。
type ErrNilArgs struct{ argsType string }

func (e *ErrNilArgs) Error() string {
	return fmt.Sprintf("The %s cannot be nil.", e.argsType)
}

// newNilArgsError 构造参数为 nil 的错误，与 SDK 其它服务的错误文案保持一致。
func newNilArgsError(argsType string) error {
	return &ErrNilArgs{argsType: argsType}
}
