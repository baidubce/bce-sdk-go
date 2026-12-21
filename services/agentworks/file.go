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

// file.go - 账号级文件（用户上传与 Agent 产物）的上传、列表、下载与删除接口
package agentworks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"

	"github.com/baidubce/bce-sdk-go/bce"
	bcehttp "github.com/baidubce/bce-sdk-go/http"
)

// 文件来源取值。
const (
	// FileSourceUserUpload 表示用户上传的文件。
	FileSourceUserUpload = "user_upload"
	// FileSourceAgentOutput 表示 Agent 运行时产出的文件。
	FileSourceAgentOutput = "agent_output"
)

// uploadFormField 是 multipart 里承载文件内容的字段名，服务端要求必须是第一个 part。
const uploadFormField = "file"

// FileInfo 是文件的列表项，也是上传接口的返回结构。
type FileInfo struct {
	// FileId 是文件 ID，用于建会话时挂载或作为对话附件。
	FileId string `json:"fileId"`
	// Name 是文件名。
	Name string `json:"name"`
	// Path 是 Agent 产物在沙箱内的路径。上传文件此字段为空。
	Path string `json:"path"`
	// Source 取值 user_upload 或 agent_output。
	Source string `json:"source"`
	// MimeType 是 MIME 类型。
	MimeType string `json:"mimeType"`
	// SizeBytes 是文件大小。
	SizeBytes int64 `json:"sizeBytes"`
	// AgentId 是所属 Agent，上传文件此字段为空。
	AgentId string `json:"agentId,omitempty"`
	// SessionId 是所属会话，上传文件此字段为空。
	SessionId string `json:"sessionId,omitempty"`
	// TurnId 是产出当前内容的对话轮次 ID，与聊天记录的 turnId 对齐。
	// 空串表示归属不明（用户上传、外部写入、会话释放前兜底同步等）。
	TurnId string `json:"turnId"`
	// ActorId 是文件归属的员工标识，空串表示管理员上传或产出。
	ActorId string `json:"actorId"`
	// CreateTime 是创建时间，RFC3339 UTC。
	CreateTime string `json:"createTime"`
	// UpdateTime 是更新时间，RFC3339 UTC。
	UpdateTime string `json:"updateTime"`
}

// UploadFileArgs 是 UploadFile 的入参。
//
// 单文件上限 100MB；每个账号最多保留 1000 个未删除的上传文件，超出返回 403 FileQuotaExceeded，
// 单文件超限返回 413 FileTooLarge。
type UploadFileArgs struct {
	// FileName 是上传后的文件名，取 multipart part 的 filename。
	FileName string
	// Reader 是文件内容，按流式读取，不会被整体缓存在内存中。
	Reader io.Reader
	// Size 是文件内容的字节数。为负数表示长度未知（将使用分块传输，服务端可能拒绝）。
	Size int64
}

// UploadFileFromPath 构造一个从本地文件读取的入参。返回的入参持有文件句柄，
// 调用方需在使用结束后调用 Close 释放（UploadFile 会自动关闭实现了 io.Closer 的 Reader）。
//
// PARAMS:
//   - path: 本地文件路径，文件名取路径的 basename
func UploadFileFromPath(path string) (*UploadFileArgs, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	if info.IsDir() {
		file.Close()
		return nil, fmt.Errorf("the path %s is a directory, not a regular file", path)
	}
	return &UploadFileArgs{FileName: filepath.Base(path), Reader: file, Size: info.Size()}, nil
}

// UploadFile 上传文件到账号文件区，上传成功后可挂载到会话沙箱作为对话附件。
//
// 请求体为 multipart/form-data，文件内容以流式方式上传；若 Args.Reader 实现了 io.Closer，
// 上传结束后会被关闭。
//
// PARAMS:
//   - args: 上传参数
//
// RETURNS:
//   - *FileInfo: 新建文件的列表项，FileId 用于建会话时挂载
//   - error: nil 或 *ServiceError
func (c *Client) UploadFile(args *UploadFileArgs) (*FileInfo, error) {
	if args == nil {
		return nil, newNilArgsError("UploadFileArgs")
	}
	if args.Reader == nil {
		return nil, errors.New("UploadFileArgs.Reader cannot be nil")
	}
	if closer, ok := args.Reader.(io.Closer); ok {
		defer closer.Close()
	}

	body, contentType, err := buildMultipartBody(args.FileName, args.Reader, args.Size)
	if err != nil {
		return nil, err
	}

	req := &bce.BceRequest{}
	req.SetMethod(bcehttp.POST)
	req.SetUri(c.url(pathFileUpload))
	for k, v := range c.headers(pathFileUpload) {
		req.SetHeader(k, v)
	}
	setRawBody(req, body, body.Size(), contentType)

	resp := &bce.BceResponse{}
	if err := c.SendRequest(req, resp); err != nil {
		return nil, toServiceError(err, resp)
	}
	defer resp.Body().Close()

	result := &FileInfo{}
	if err := decodeEnvelopeResult(resp.Body(), result); err != nil {
		return nil, err
	}
	return result, nil
}

// buildMultipartBody 把文件名与文件内容编码成 multipart/form-data 请求体。
// 文件内容通过 io.MultiReader 流式拼接，不整体缓冲到内存。
func buildMultipartBody(fileName string, file io.Reader, fileSize int64) (*bce.Body, string, error) {
	var preambleBuffer bytes.Buffer
	writer := multipart.NewWriter(&preambleBuffer)
	boundary := writer.Boundary()

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(
		`form-data; name="%s"; filename="%s"`, uploadFormField, sanitizeFilename(fileName)))
	header.Set("Content-Type", guessContentType(fileName))

	preambleBuffer.Reset()
	preambleBuffer.WriteString("--" + boundary + "\r\n")
	for key, values := range header {
		for _, value := range values {
			preambleBuffer.WriteString(key + ": " + value + "\r\n")
		}
	}
	preambleBuffer.WriteString("\r\n")

	trailer := []byte("\r\n--" + boundary + "--\r\n")
	size := int64(preambleBuffer.Len()) + fileSize + int64(len(trailer))
	reader := io.MultiReader(bytes.NewReader(preambleBuffer.Bytes()), file, bytes.NewReader(trailer))

	body, err := bce.NewBodyFromReader(reader, size)
	if err != nil {
		return nil, "", err
	}
	return body, "multipart/form-data; boundary=" + boundary, nil
}

// guessContentType 依据文件名后缀推断 MIME 类型，未知后缀回落到二进制类型。
func guessContentType(fileName string) string {
	const defaultContentType = "application/octet-stream"
	dot := strings.LastIndex(fileName, ".")
	if dot == -1 {
		return defaultContentType
	}
	ext := strings.ToLower(fileName[dot:])
	if contentType, ok := contentTypeByExt[ext]; ok {
		return contentType
	}
	return defaultContentType
}

// contentTypeByExt 覆盖常见文档与图片类型，够用即可，未列入的走默认二进制类型。
var contentTypeByExt = map[string]string{
	".txt":  "text/plain",
	".md":   "text/markdown",
	".json": "application/json",
	".pdf":  "application/pdf",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".ppt":  "application/vnd.ms-powerpoint",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".svg":  "image/svg+xml",
	".csv":  "text/csv",
	".zip":  "application/zip",
	".html": "text/html",
	".xml":  "application/xml",
	".yaml": "application/yaml",
	".yml":  "application/yaml",
	".code": "application/json",
	".log":  "text/plain",
	".tar":  "application/x-tar",
	".gz":   "application/gzip",
}

// sanitizeFilename 转义会破坏 Content-Disposition 头结构的字符。
func sanitizeFilename(filename string) string {
	filename = strings.ReplaceAll(filename, "\\", "\\\\")
	filename = strings.ReplaceAll(filename, "\"", "\\\"")
	filename = strings.ReplaceAll(filename, "\r", "")
	filename = strings.ReplaceAll(filename, "\n", "")
	return filename
}

// ListFilesArgs 是 POST /v1/agents/files/list 的请求体。
type ListFilesArgs struct {
	// Source 取值 agent_output、user_upload 或空（全部）。
	Source string `json:"source,omitempty"`
	// AgentId 按 Agent 过滤。
	AgentId string `json:"agentId,omitempty"`
	// SessionId 按会话过滤。
	SessionId string `json:"sessionId,omitempty"`
	// FileId 按文件 ID 精确匹配。
	FileId string `json:"fileId,omitempty"`
	// TurnId 只看该对话轮次产出的文件，整串精确匹配，与聊天记录的 turnId 对齐。
	TurnId string `json:"turnId,omitempty"`
	// Name 按文件名最左前缀匹配，不超过 255 字符。
	Name string `json:"name,omitempty"`
	// PageNo 页码，默认 1；负数返回 400。
	PageNo int `json:"pageNo,omitempty"`
	// PageSize 每页条数，默认 20，上限 100。
	PageSize int `json:"pageSize,omitempty"`
}

// ListFilesResult 是 POST /v1/agents/files/list 的响应 result。
type ListFilesResult struct {
	Total int64      `json:"total"`
	Size  int        `json:"size"`
	List  []FileInfo `json:"list"`
}

// ListFiles 分页查询账号下的文件。文件默认保留 30 天。
//
// PARAMS:
//   - args: 查询参数
//
// RETURNS:
//   - *ListFilesResult: 文件列表
//   - error: nil 或 *ServiceError
func (c *Client) ListFiles(args *ListFilesArgs) (*ListFilesResult, error) {
	if args == nil {
		args = &ListFilesArgs{}
	}
	args.PageNo = pageNoOrDefault(args.PageNo)
	args.PageSize = pageSizeOrDefault(args.PageSize)
	result := &ListFilesResult{}
	if _, err := c.doJson(pathFileList, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// DownloadFileArgs 是 DownloadFile 的入参。
type DownloadFileArgs struct {
	// FileId 是文件 ID。
	FileId string `json:"fileId"`
}

// DownloadFile 下载账号下的一个文件，把二进制内容写入 w。
//
// 服务端响应为文件流（Content-Type: application/octet-stream）。返回写入的字节数。
//
// PARAMS:
//   - args: 下载参数
//   - w: 文件内容的写出目标，如 os.File 或 bytes.Buffer
//
// RETURNS:
//   - int64: 写入的字节数
//   - error: nil 或 *ServiceError
func (c *Client) DownloadFile(args *DownloadFileArgs, w io.Writer) (int64, error) {
	if args == nil {
		return 0, newNilArgsError("DownloadFileArgs")
	}
	if w == nil {
		return 0, errors.New("the writer cannot be nil")
	}
	body, err := c.doStream(pathFileDownload, args, nil)
	if err != nil {
		return 0, err
	}
	defer body.Close()
	return io.Copy(w, body)
}

// DownloadFileToPath 下载文件并保存到本地路径。
//
// PARAMS:
//   - args: 下载参数
//   - path: 本地保存路径
//
// RETURNS:
//   - int64: 写入的字节数
//   - error: nil 或 *ServiceError
func (c *Client) DownloadFileToPath(args *DownloadFileArgs, path string) (int64, error) {
	file, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	return c.DownloadFile(args, file)
}

// DeleteFileArgs 是 POST /v1/agents/files/delete 的请求体。
type DeleteFileArgs struct {
	// FileId 是文件 ID。
	FileId string `json:"fileId"`
}

// DeleteFileResult 是 POST /v1/agents/files/delete 的响应 result。
type DeleteFileResult struct {
	// Ok 成功时为 true。
	Ok bool `json:"ok"`
}

// DeleteFile 删除账号下的一个文件记录。删除只影响账号文件记录，沙箱内的副本不受影响。
//
// PARAMS:
//   - args: 删除参数
//
// RETURNS:
//   - *DeleteFileResult: 删除结果
//   - error: nil 或 *ServiceError
func (c *Client) DeleteFile(args *DeleteFileArgs) (*DeleteFileResult, error) {
	if args == nil {
		return nil, newNilArgsError("DeleteFileArgs")
	}
	result := &DeleteFileResult{}
	if _, err := c.doJson(pathFileDelete, args, nil, result); err != nil {
		return nil, err
	}
	return result, nil
}

// decodeEnvelopeResult 从成功响应体解码出 result。
func decodeEnvelopeResult(body io.Reader, out interface{}) error {
	envelope := &jsonEnvelope{}
	if err := json.NewDecoder(body).Decode(envelope); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	if len(envelope.Result) == 0 || string(envelope.Result) == "null" {
		return nil
	}
	if err := json.Unmarshal(envelope.Result, out); err != nil {
		return fmt.Errorf("decode result: %w", err)
	}
	return nil
}
