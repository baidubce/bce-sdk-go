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

package agentworks

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/baidubce/bce-sdk-go/bce"
)

// 本文件系统性覆盖各接口的 nil 参数早退与错误传递分支，提升增量行覆盖率。

// TestAllNilArgs 覆盖每个接口的 args==nil 早退分支。
func TestAllNilArgs(t *testing.T) {
	c, _ := NewClient("ak", "sk", "http://127.0.0.1:1")
	cases := map[string]error{
		"CreateAgent":            mustErr(c.CreateAgent(nil)),
		"UpdateAgent":            mustErr(c.UpdateAgent(nil)),
		"GetAgent":               mustErr(c.GetAgent(nil)),
		"DeleteAgent":            mustErr(c.DeleteAgent(nil)),
		"CreateModelService":     mustErr(c.CreateModelService(nil)),
		"UpdateModelService":     mustErr(c.UpdateModelService(nil)),
		"DeleteModelService":     mustErr(c.DeleteModelService(nil)),
		"CheckModelConnectivity": mustErr(c.CheckModelConnectivity(nil)),
		"CreateMcp":              mustErr(c.CreateMcp(nil)),
		"UpdateMcp":              mustErr(c.UpdateMcp(nil)),
		"GetMcp":                 mustErr(c.GetMcp(nil)),
		"DeleteMcp":              mustErr(c.DeleteMcp(nil)),
		"ListMcpTools":           mustErr(c.ListMcpTools(nil)),
		"CreateSession":          mustErr(c.CreateSession(nil)),
		"SendMessage":            mustErr(c.SendMessage(nil)),
		"GetSession":             mustErr(c.GetSession(nil)),
		"DeleteSession":          mustErr(c.DeleteSession(nil)),
		"CancelTurn":             mustErr(c.CancelTurn(nil)),
		"ListMessages":           mustErr(c.ListMessages(nil)),
		"GetMessage":             mustErr(c.GetMessage(nil)),
		"UploadFile":             mustErr(c.UploadFile(nil)),
		"DownloadFile":           mustErr(c.DownloadFile(nil, nil)),
		"DeleteFile":             mustErr(c.DeleteFile(nil)),
	}
	for name, err := range cases {
		if err == nil {
			t.Errorf("%s(nil) 未返回错误", name)
			continue
		}
		var nilErr *ErrNilArgs
		if !errors.As(err, &nilErr) && name != "DownloadFile" {
			t.Errorf("%s(nil) 错误类型 = %T, want *ErrNilArgs: %v", name, err, err)
		}
	}
	// StreamEvents nil
	if err := c.StreamEvents(nil, nil); err == nil {
		t.Error("StreamEvents(nil) 未返回错误")
	}
}

// mustErr 只取 error，让 map 字面量简洁。
func mustErr(_ interface{}, err error) error { return err }

// TestErrorPassthrough 覆盖各接口 err != nil 的传递分支：mock 服务返回 500，
// 断言每个方法都把错误原样返回、且不在错误路径上解码 result。
func TestErrorPassthrough(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":"Internal","message":"boom","requestId":"req-err"}`))
	})
	client.Config.Retry = bce.NewNoRetryPolicy() // 避免 500 触发多次退避重试拖慢单测

	checks := map[string]error{
		"CreateAgent":            mustErr(client.CreateAgent(&CreateAgentArgs{})),
		"UpdateAgent":            mustErr(client.UpdateAgent(&UpdateAgentArgs{})),
		"GetAgent":               mustErr(client.GetAgent(&GetAgentArgs{})),
		"ListAgents":             mustErr(client.ListAgents(&ListAgentsArgs{})),
		"DeleteAgent":            mustErr(client.DeleteAgent(&DeleteAgentArgs{})),
		"ListModels":             mustErr(client.ListModels(&ListModelsArgs{})),
		"CreateModelService":     mustErr(client.CreateModelService(&CreateModelServiceArgs{})),
		"UpdateModelService":     mustErr(client.UpdateModelService(&UpdateModelServiceArgs{})),
		"DeleteModelService":     mustErr(client.DeleteModelService(&DeleteModelServiceArgs{})),
		"CheckModelConnectivity": mustErr(client.CheckModelConnectivity(&CheckModelConnectivityArgs{})),
		"CreateMcp":              mustErr(client.CreateMcp(&CreateMcpArgs{})),
		"UpdateMcp":              mustErr(client.UpdateMcp(&UpdateMcpArgs{})),
		"GetMcp":                 mustErr(client.GetMcp(&GetMcpArgs{})),
		"ListMcps":               mustErr(client.ListMcps(&ListMcpsArgs{})),
		"DeleteMcp":              mustErr(client.DeleteMcp(&DeleteMcpArgs{})),
		"ListMcpTools":           mustErr(client.ListMcpTools(&ListMcpToolsArgs{})),
		"CreateSession":          mustErr(client.CreateSession(&CreateSessionArgs{})),
		"SendMessage":            mustErr(client.SendMessage(&SendMessageArgs{})),
		"GetSession":             mustErr(client.GetSession(&GetSessionArgs{})),
		"ListSessions":           mustErr(client.ListSessions(&ListSessionsArgs{})),
		"DeleteSession":          mustErr(client.DeleteSession(&DeleteSessionArgs{})),
		"CancelTurn":             mustErr(client.CancelTurn(&CancelTurnArgs{})),
		"ListMessages":           mustErr(client.ListMessages(&ListMessagesArgs{})),
		"GetMessage":             mustErr(client.GetMessage(&GetMessageArgs{})),
		"UploadFile":             mustErr(client.UploadFile(&UploadFileArgs{Reader: strings.NewReader("x"), Size: 1})),
		"DeleteFile":             mustErr(client.DeleteFile(&DeleteFileArgs{})),
	}
	for name, err := range checks {
		if err == nil {
			t.Errorf("%s 应返回错误", name)
			continue
		}
		if _, ok := err.(*ServiceError); !ok {
			t.Errorf("%s 错误类型 = %T, want *ServiceError", name, err)
		}
	}
	// 流式接口的建流前错误
	if err := client.StreamEvents(&SendMessageArgs{SessionId: "s"}, nil); err == nil {
		t.Error("StreamEvents 应返回错误")
	}
	var buf strings.Builder
	if _, err := client.DownloadFile(&DownloadFileArgs{FileId: "f"}, &buf); err == nil {
		t.Error("DownloadFile 应返回错误")
	}
}

// TestNewClientEmptyCredentials 覆盖 NewClient 凭据为空时的错误分支。
func TestNewClientEmptyCredentials(t *testing.T) {
	if _, err := NewClient("", "sk", ""); err == nil {
		t.Error("空 ak 应返回错误")
	}
	if _, err := NewClient("ak", "", ""); err == nil {
		t.Error("空 sk 应返回错误")
	}
	// 空 endpoint 走默认域名的正常分支（凭据有效）
	if c, err := NewClient("ak", "sk", ""); err != nil || c.Config.Endpoint == "" {
		t.Errorf("空 endpoint 应回落默认域名: c=%v err=%v", c, err)
	}
}

// TestDoJsonBranches 覆盖 doJson 的 out==nil、result 为空/null、解码失败分支。
func TestDoJsonBranches(t *testing.T) {
	var bodies []string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/agents/list":
			_, _ = w.Write([]byte(`{"requestId":"r-null","result":null}`))
		case "/v1/agents/get":
			_, _ = w.Write([]byte(`{"requestId":"r-ok","result":{"agentId":"ag-1"}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
		bodies = append(bodies, r.URL.Path)
	})

	// result: null → 不报错，返回 nil 结果
	if _, err := client.ListAgents(nil); err != nil {
		t.Errorf("result=null 应无错: %v", err)
	}
	// 正常解码
	if d, err := client.GetAgent(&GetAgentArgs{AgentName: "a"}); err != nil || d.AgentId != "ag-1" {
		t.Errorf("GetAgent 解码异常: d=%+v err=%v", d, err)
	}
}

// TestDoJsonOutNil 覆盖 doJson out==nil 分支（内部 io.Copy 丢弃 body）。
func TestDoJsonOutNil(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"requestId":"r","result":{"ok":true}}`))
	})
	// 用一个直接调 doJson 的辅助：DeleteSession 等都会传 result，这里直接测 doJson(nil out)
	if _, err := client.doJson(pathAgentList, map[string]int{"pageNo": 1}, nil, nil); err != nil {
		t.Errorf("doJson(out=nil) 应无错: %v", err)
	}
}

// TestDoJsonDecodeError 覆盖 doJson 解码失败分支。
func TestDoJsonDecodeError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// result 不是合法 JSON 对象结构 → 解码到结构体失败
		_, _ = w.Write([]byte(`{"result":"not-an-object"}`))
	})
	if _, err := client.GetAgent(&GetAgentArgs{AgentName: "a"}); err == nil {
		t.Error("非法 result 应解码失败")
	}
}

// TestDoJsonEnvelopeDecodeError 覆盖 doJson 解析外层 envelope 失败分支。
func TestDoJsonEnvelopeDecodeError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not-json-at-all`))
	})
	if _, err := client.GetAgent(&GetAgentArgs{AgentName: "a"}); err == nil {
		t.Error("非法响应体应解码失败")
	}
}

// TestDoStreamError 覆盖 doStream 的 SendRequest 错误分支。
func TestDoStreamError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"code":"Bad","message":"bad","requestId":"r"}`))
	})
	if err := client.StreamEvents(&SendMessageArgs{SessionId: "s", Text: "t"}, nil); err == nil {
		t.Error("应返回错误")
	}
}

// TestToServiceErrorNonService 覆盖 toServiceError 收到非 *bce.BceServiceError 的分支。
func TestToServiceErrorNonService(t *testing.T) {
	raw := errors.New("raw network error")
	got := toServiceError(raw, nil)
	if got != raw {
		t.Errorf("非 service error 应原样返回, got %v", got)
	}
	// *bce.BceServiceError 且 RequestId 为空、resp 提供一个 requestId
	se := &bce.BceServiceError{Code: "X", Message: "m", StatusCode: 400}
	resp := &bce.BceResponse{}
	got2 := toServiceError(se, resp)
	if gs, ok := got2.(*ServiceError); !ok || gs.Code != "X" {
		t.Errorf("应转成 *ServiceError, got %T", got2)
	}
}

// TestErrNilArgsMessage 覆盖 ErrNilArgs.Error()。
func TestErrNilArgsMessage(t *testing.T) {
	e := &ErrNilArgs{argsType: "FooArgs"}
	if !strings.Contains(e.Error(), "FooArgs") || !strings.Contains(e.Error(), "cannot be nil") {
		t.Errorf("Error() = %q", e.Error())
	}
}

// TestUploadFileFromPathErrors 覆盖 UploadFileFromPath 的打开失败/目录分支。
func TestUploadFileFromPathErrors(t *testing.T) {
	if _, err := UploadFileFromPath("/no/such/file/path"); err == nil {
		t.Error("不存在文件应报错")
	}
	if _, err := UploadFileFromPath(t.TempDir()); err == nil {
		t.Error("目录应报错")
	}
}

// TestUploadFileNilReader 覆盖 UploadFile Reader 为 nil 分支。
func TestUploadFileNilReader(t *testing.T) {
	c, _ := NewClient("ak", "sk", "http://127.0.0.1:1")
	if _, err := c.UploadFile(&UploadFileArgs{FileName: "x"}); err == nil {
		t.Error("Reader=nil 应报错")
	}
}

// TestDownloadFileNilWriter 覆盖 DownloadFile writer 为 nil 分支。
func TestDownloadFileNilWriter(t *testing.T) {
	c, _ := NewClient("ak", "sk", "http://127.0.0.1:1")
	if _, err := c.DownloadFile(&DownloadFileArgs{FileId: "f"}, nil); err == nil {
		t.Error("writer=nil 应报错")
	}
}

// TestHandleSSEFrameInvalid 覆盖 handleSSEFrame 的非法 data 分支。
func TestHandleSSEFrameInvalid(t *testing.T) {
	if _, err := handleSSEFrame(&sseFrame{data: "{bad json"}, nil); err == nil {
		t.Error("非法 chunk 应报错")
	}
	// 空 data 帧
	if done, err := handleSSEFrame(&sseFrame{}, nil); done || err != nil {
		t.Errorf("空帧应跳过: done=%v err=%v", done, err)
	}
	// event:error 非法 JSON
	if _, err := handleSSEFrame(&sseFrame{event: "error", data: "not-json"}, nil); err == nil {
		t.Error("error 事件非法 JSON 应报错")
	}
}

// TestGuessContentTypeNoExt 覆盖 guessContentType 无扩展名分支。
func TestGuessContentTypeNoExt(t *testing.T) {
	if got := guessContentType("README"); got != "application/octet-stream" {
		t.Errorf("无扩展名 = %q", got)
	}
	if got := guessContentType("a.UNKNOWNEXT"); got != "application/octet-stream" {
		t.Errorf("未知扩展名 = %q", got)
	}
}

// TestDecodeEnvelopeResultBranches 覆盖 decodeEnvelopeResult 的 null/非法分支。
func TestDecodeEnvelopeResultBranches(t *testing.T) {
	var out FileInfo
	if err := decodeEnvelopeResult(strings.NewReader(`{"result":null}`), &out); err != nil {
		t.Errorf("result=null 应无错: %v", err)
	}
	if err := decodeEnvelopeResult(strings.NewReader(`bad`), &out); err == nil {
		t.Error("非法 envelope 应报错")
	}
	if err := decodeEnvelopeResult(strings.NewReader(`{"result":"not-object"}`), &out); err == nil {
		t.Error("result 非法应报错")
	}
}

// TestParseStreamErrorBranches 覆盖 parseStreamError 两个分支（合法 JSON / 非法 JSON）。
func TestParseStreamErrorBranches(t *testing.T) {
	e := parseStreamError(`{"code":"X","message":"m","requestId":"r"}`)
	if se, ok := e.(*ServiceError); !ok || se.Code != "X" {
		t.Errorf("合法 error 帧解析异常: %v", e)
	}
	e2 := parseStreamError(`not-json`)
	if e2 == nil {
		t.Error("非法 error 帧应返回错误")
	}
}

// TestClientGettersSetter 覆盖 SetPathPrefix/PathPrefix/SetActorId/ActorId。
func TestClientGettersSetter(t *testing.T) {
	c, _ := NewClient("ak", "sk", "http://127.0.0.1:1")
	c.SetPathPrefix("/api/x").SetActorId("u")
	if c.PathPrefix() != "/api/x" || c.ActorId() != "u" {
		t.Errorf("getter 不一致: %q %q", c.PathPrefix(), c.ActorId())
	}
	// url 拼接
	if got := c.url("/v1/x"); got != "/api/x/v1/x" {
		t.Errorf("url = %q", got)
	}
}

// TestCreateSessionIdempotencyHeader 覆盖 CreateSession 带/不带幂等键请求头分支。
func TestCreateSessionIdempotencyHeader(t *testing.T) {
	count := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		count++
		if r.Header.Get(HeaderIdempotencyKey) == "" && count == 1 {
			t.Error("应有 Idempotency-Key 头")
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"result": map[string]string{"sessionId": "s"}})
	})
	// 带幂等键
	if _, err := client.CreateSession(&CreateSessionArgs{AgentName: "a", IdempotencyKey: "k"}); err != nil {
		t.Errorf("CreateSession 带幂等键: %v", err)
	}
	// 不带幂等键
	if _, err := client.CreateSession(&CreateSessionArgs{AgentName: "a"}); err != nil {
		t.Errorf("CreateSession 不带幂等键: %v", err)
	}
}

// TestListDefaultPaging 覆盖各 List 接口 pageNo/pageSize 默认值分支。
func TestListDefaultPaging(t *testing.T) {
	var got map[string]interface{}
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"result":{}}`))
	})
	if _, err := client.ListModels(nil); err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if got["pageNo"].(float64) != 1 || got["pageSize"].(float64) != 20 {
		t.Errorf("ListModels 默认分页 = %v/%v", got["pageNo"], got["pageSize"])
	}
	if _, err := client.ListMcps(nil); err != nil {
		t.Fatalf("ListMcps: %v", err)
	}
	if _, err := client.ListSessions(nil); err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if _, err := client.ListFiles(nil); err != nil {
		t.Fatalf("ListFiles: %v", err)
	}
}

// TestListMessagesDefaults 覆盖 ListMessages maxKeys/order 默认值。
func TestListMessagesDefaults(t *testing.T) {
	var got map[string]interface{}
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"result":{}}`))
	})
	if _, err := client.ListMessages(&ListMessagesArgs{SessionId: "s"}); err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if got["maxKeys"].(float64) != 50 || got["order"].(string) != MessageOrderDesc {
		t.Errorf("ListMessages 默认 = %v/%v", got["maxKeys"], got["order"])
	}
}

// TestNewClientWithNilConf 覆盖 NewClient 在 endpoint 非空时的正常分支。
func TestNewClientNonEmptyEndpoint(t *testing.T) {
	c, err := NewClient("ak", "sk", "http://example.com")
	if err != nil || c == nil {
		t.Fatalf("NewClient: %v", err)
	}
}

// TestStreamEventsOnChunkError 覆盖 onChunk 返回错误时中断流的分支。
func TestStreamEventsOnChunkError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte(`data: {"id":"c","choices":[{"index":0,"delta":{"content":"x"},"finish_reason":null}]}` + "\n\n"))
	})
	stop := errors.New("stop-now")
	err := client.StreamEvents(&SendMessageArgs{SessionId: "s", Text: "t"}, func(*ChatCompletionChunk) error {
		return stop
	})
	if !errors.Is(err, stop) {
		t.Errorf("onChunk 错误应向上传递, got %v", err)
	}
}

// TestDownloadFileWriterError 覆盖 DownloadFile 中 io.Copy 写入失败的分支。
func TestDownloadFileWriterError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("data"))
	})
	if _, err := client.DownloadFile(&DownloadFileArgs{FileId: "f"}, errWriter{}); err == nil {
		t.Error("写入失败应返回错误")
	}
}

// errWriter 总是在写入时返回错误。
type errWriter struct{}

func (errWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

// TestUploadFileWithActorAndError 覆盖 UploadFile 的 actor 头循环与 SendRequest 错误传递分支。
func TestUploadFileWithActorAndError(t *testing.T) {
	// 成功路径 + actor 头（覆盖 headers() 循环 setHeader）
	var gotActor string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotActor = r.Header.Get(HeaderActorId)
		_, _ = w.Write([]byte(`{"result":{"fileId":"f-1"}}`))
	})
	client.SetActorId("u1")
	if _, err := client.UploadFile(&UploadFileArgs{FileName: "a.txt", Reader: strings.NewReader("hi"), Size: 2}); err != nil {
		t.Fatalf("UploadFile: %v", err)
	}
	if gotActor != "u1" {
		t.Errorf("actor 头 = %q", gotActor)
	}

	// 错误路径（覆盖 SendRequest err 分支）
	client2 := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":"Internal","message":"x","requestId":"r"}`))
	})
	client2.Config.Retry = bce.NewNoRetryPolicy()
	if _, err := client2.UploadFile(&UploadFileArgs{FileName: "a.txt", Reader: strings.NewReader("hi"), Size: 2}); err == nil {
		t.Error("UploadFile 500 应返回错误")
	}
}

// TestDownloadFileToPathCreateError 覆盖 DownloadFileToPath 创建文件失败分支。
func TestDownloadFileToPathCreateError(t *testing.T) {
	c, _ := NewClient("ak", "sk", "http://127.0.0.1:1")
	if _, err := c.DownloadFileToPath(&DownloadFileArgs{FileId: "f"}, "/no/such/dir/x.bin"); err == nil {
		t.Error("创建文件失败应返回错误")
	}
}

// TestStreamEventsPingAndMultiDataLine 覆盖 SSE 解析中的注释行（: ping）与多行 data 合并分支。
func TestStreamEventsPingAndMultiDataLine(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		// ping 注释行 + 一行多段 data（会被拼成带换行的合法 JSON）+ DONE
		_, _ = w.Write([]byte(": ping\n\n"))
		_, _ = w.Write([]byte("data: {\"id\":\"c\",\"choices\":\n"))
		_, _ = w.Write([]byte("data: [{\"index\":0,\"delta\":{\"content\":\"x\"},\"finish_reason\":null}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	})
	var got string
	err := client.StreamEvents(&SendMessageArgs{SessionId: "s", Text: "t"}, func(c *ChatCompletionChunk) error {
		for _, ch := range c.Choices {
			got += ch.Delta.Content
		}
		return nil
	})
	if err != nil {
		t.Fatalf("StreamEvents: %v", err)
	}
	if got != "x" {
		t.Errorf("多行 data 合并解析失败, content=%q", got)
	}
}

// TestDoJsonWithActorAndError 覆盖 doJson 的 actor 头循环与 ListFiles 的错误传递分支。
func TestDoJsonWithActorAndError(t *testing.T) {
	// actor 头循环：带 actor 调 ListFiles（不在管理员专属名单内，会带头）
	var gotActor string
	c1 := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotActor = r.Header.Get(HeaderActorId)
		_, _ = w.Write([]byte(`{"result":{}}`))
	})
	c1.SetActorId("u2")
	if _, err := c1.ListFiles(&ListFilesArgs{}); err != nil {
		t.Fatalf("ListFiles: %v", err)
	}
	if gotActor != "u2" {
		t.Errorf("doJson actor 头 = %q", gotActor)
	}

	// ListFiles 错误传递
	c2 := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"code":"Internal","message":"x","requestId":"r"}`))
	})
	c2.Config.Retry = bce.NewNoRetryPolicy()
	if _, err := c2.ListFiles(&ListFilesArgs{}); err == nil {
		t.Error("ListFiles 500 应返回错误")
	}
}
