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
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// newTestClient 起一个 httptest 服务并构造指向它的 Client（关闭签名以简化断言）。
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewClient("test-ak", "test-sk", server.URL)
	if err != nil {
		t.Fatalf("create client: %v", err)
	}
	// 去掉凭据，避免签名依赖真实时间/时钟。
	client.Config.Credentials = nil
	return client
}

// readBody 读出请求体并断言状态。
func readBody(t *testing.T, r *http.Request) []byte {
	t.Helper()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return body
}

func TestCreateAgentSendsEnvelopeAndDecodesResult(t *testing.T) {
	var gotPath, gotMethod string
	var gotBody map[string]interface{}

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.Path, r.Method
		_ = json.Unmarshal(readBody(t, r), &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":{"agentId":"ag-1","agentName":"my-agent","version":1,` +
			`"harnessType":"opencode","status":"created"},"requestId":"req-1"}`))
	})

	result, err := client.CreateAgent(&CreateAgentArgs{
		Metadata: Metadata{Name: "my-agent", Description: "示例"},
		Spec: Spec{
			HarnessType: "opencode",
			Model:       &Model{ModelId: "deepseek-v4.1-flash"},
		},
	})
	if err != nil {
		t.Fatalf("CreateAgent: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/v1/agents/create" {
		t.Errorf("path = %q, want /v1/agents/create", gotPath)
	}
	if gotBody["metadata"].(map[string]interface{})["name"] != "my-agent" {
		t.Errorf("metadata.name = %v", gotBody["metadata"])
	}
	if result.AgentId != "ag-1" || result.Status != "created" || result.Version != 1 {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestServiceErrorIsReported(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":"AgentDefNotFound","message":"Agent def not found.","requestId":"req-2"}`))
	})

	_, err := client.GetAgent(&GetAgentArgs{AgentName: "missing"})
	if err == nil {
		t.Fatal("expect error, got nil")
	}
	serviceErr, ok := err.(*ServiceError)
	if !ok {
		t.Fatalf("error type = %T, want *ServiceError", err)
	}
	if serviceErr.Code != CodeAgentDefNotFound {
		t.Errorf("code = %q, want %q", serviceErr.Code, CodeAgentDefNotFound)
	}
	if serviceErr.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", serviceErr.StatusCode)
	}
}

func TestSetPathPrefixIsPrepended(t *testing.T) {
	var gotPath string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(`{"result":{"total":0,"size":0,"list":[]},"requestId":"req-3"}`))
	})

	client.SetPathPrefix("/api/agentworks/harness")
	if _, err := client.ListAgents(nil); err != nil {
		t.Fatalf("ListAgents: %v", err)
	}
	if gotPath != "/api/agentworks/harness/v1/agents/list" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestActorHeaderIsSent(t *testing.T) {
	var gotActor string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotActor = r.Header.Get(HeaderActorId)
		_, _ = w.Write([]byte(`{"requestId":"req-4"}`))
	})

	client.SetActorId("zhangsan")
	if _, err := client.DeleteSession(&DeleteSessionArgs{SessionId: "s-1"}); err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}
	if gotActor != "zhangsan" {
		t.Errorf("actor header = %q, want zhangsan", gotActor)
	}
}

// TestActorHeaderNotSentOnAdminOnlyEndpoints 验证 SetActorId 不会打断只允许管理员调用的管理接口：
// 这类接口带上该头会被服务端判成员工而返回 403，SDK 必须省略。其余接口（含只读查询）带头无碍。
func TestActorHeaderNotSentOnAdminOnlyEndpoints(t *testing.T) {
	var gotActor string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotActor = r.Header.Get(HeaderActorId)
		_, _ = w.Write([]byte(`{"result":{"agentId":"ag-1"},"requestId":"req-5"}`))
	})
	client.SetActorId("zhangsan")

	// Agent Def 写接口只允许管理员，必须不带。
	if _, err := client.CreateAgent(&CreateAgentArgs{
		Metadata: Metadata{Name: "a"},
		Spec:     Spec{HarnessType: "opencode"},
	}); err != nil {
		t.Fatalf("CreateAgent: %v", err)
	}
	if gotActor != "" {
		t.Errorf("CreateAgent 不应带 actor 头，got %q", gotActor)
	}

	// 只读查询按账号隔离，带不带都无影响，默认带头。
	if _, err := client.ListAgents(nil); err != nil {
		t.Fatalf("ListAgents: %v", err)
	}
	if gotActor != "zhangsan" {
		t.Errorf("ListAgents 应带 actor 头，got %q", gotActor)
	}
}

// TestActorHeaderPathsAreAdminOnly 验证名单是「仅管理员可调用的管理接口」，
// 会话/文件类接口一定不在名单内，保证它们带头。
func TestActorHeaderPathsAreAdminOnly(t *testing.T) {
	got := AdminOnlyPaths()
	set := make(map[string]struct{}, len(got))
	for _, p := range got {
		set[p] = struct{}{}
	}

	wantAdminOnly := []string{
		pathAgentCreate, pathAgentUpdate, pathAgentDelete,
		pathModelCreate, pathModelUpdate, pathModelDelete, pathModelCheckConn,
		pathMcpCreate, pathMcpUpdate, pathMcpDelete, pathMcpToolsList,
	}
	for _, p := range wantAdminOnly {
		if _, ok := set[p]; !ok {
			t.Errorf("管理接口 %s 应省略 actor 头", p)
		}
	}

	wantWithActor := []string{
		pathSessionCreate, pathSessionMessage, pathSessionEvents, pathSessionGet,
		pathSessionList, pathSessionDelete, pathSessionCancel, pathMessageList, pathMessageGet,
		pathFileUpload, pathFileList, pathFileDownload, pathFileDelete,
	}
	for _, p := range wantWithActor {
		if _, ok := set[p]; ok {
			t.Errorf("会话/文件接口 %s 不应省略 actor 头", p)
		}
	}

	if len(got) != len(wantAdminOnly) {
		t.Errorf("名单条目数 = %d，只应包含 %d 个管理接口: %v", len(got), len(wantAdminOnly), got)
	}
}

func TestCreateSessionSendsIdempotencyKey(t *testing.T) {
	var gotKey string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get(HeaderIdempotencyKey)
		_, _ = w.Write([]byte(`{"result":{"sessionId":"s-1","status":"CREATING","expireAt":1,"reused":false}}`))
	})

	result, err := client.CreateSession(&CreateSessionArgs{
		AgentName:      "my-agent",
		IdempotencyKey: "idem-123",
	})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if gotKey != "idem-123" {
		t.Errorf("Idempotency-Key = %q", gotKey)
	}
	if result.SessionId != "s-1" || result.Status != SessionStatusCreating {
		t.Errorf("unexpected result: %+v", result)
	}
}

func TestListAgentsAppliesDefaultPaging(t *testing.T) {
	var gotBody map[string]interface{}
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.Unmarshal(readBody(t, r), &gotBody)
		_, _ = w.Write([]byte(`{"result":{"total":0,"size":0,"list":[]}}`))
	})

	if _, err := client.ListAgents(&ListAgentsArgs{}); err != nil {
		t.Fatalf("ListAgents: %v", err)
	}
	if gotBody["pageNo"].(float64) != 1 || gotBody["pageSize"].(float64) != 20 {
		t.Errorf("paging = %v/%v, want 1/20", gotBody["pageNo"], gotBody["pageSize"])
	}
}

func TestStreamEventsParsesChunksUntilDone(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		frames := []string{
			`data: {"id":"chatcmpl-1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant"},"finish_reason":null}]}`,
			`data: {"id":"chatcmpl-1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"221778"},"finish_reason":null}]}`,
			`data: {"id":"chatcmpl-1","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"total_tokens":10}}`,
			`data: [DONE]`,
		}
		for _, frame := range frames {
			_, _ = io.WriteString(w, frame+"\n\n")
			if flusher != nil {
				flusher.Flush()
			}
		}
	})

	var contents []string
	var sawStop bool
	err := client.StreamEvents(&SendMessageArgs{SessionId: "s-1", Text: "hi"}, func(chunk *ChatCompletionChunk) error {
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				contents = append(contents, choice.Delta.Content)
			}
			if choice.FinishReason != nil && *choice.FinishReason == "stop" {
				sawStop = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("StreamEvents: %v", err)
	}
	if strings.Join(contents, "") != "221778" {
		t.Errorf("contents = %v", contents)
	}
	if !sawStop {
		t.Error("did not see finish_reason=stop")
	}
}

func TestStreamEventsReportsErrorFrame(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "event: error\ndata: {\"code\":\"HarnessTimeout\",\"message\":\"timed out\",\"requestId\":\"req-9\"}\n\n")
	})

	err := client.StreamEvents(&SendMessageArgs{SessionId: "s-1", Text: "hi"}, nil)
	serviceErr, ok := err.(*ServiceError)
	if !ok {
		t.Fatalf("error type = %T, want *ServiceError", err)
	}
	if serviceErr.Code != CodeHarnessTimeout {
		t.Errorf("code = %q", serviceErr.Code)
	}
}

func TestStreamEventsFailsWithoutDone(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"id":"chatcmpl-1","choices":[{"index":0,"delta":{"content":"x"},"finish_reason":null}]}`+"\n\n")
	})

	err := client.StreamEvents(&SendMessageArgs{SessionId: "s-1", Text: "hi"}, nil)
	if err == nil || !strings.Contains(err.Error(), "[DONE]") {
		t.Fatalf("expect断流 error, got %v", err)
	}
}

func TestUploadFileSendsMultipart(t *testing.T) {
	var gotContentType string
	var gotFileContent string
	var gotFileName string

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("parse multipart: %v", err)
		}
		file, header, err := r.FormFile(uploadFormField)
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		defer file.Close()
		gotFileName = header.Filename
		content, _ := io.ReadAll(file)
		gotFileContent = string(content)
		_, _ = w.Write([]byte(`{"result":{"fileId":"file-1","name":"report.txt","sizeBytes":5},"requestId":"req-5"}`))
	})

	result, err := client.UploadFile(&UploadFileArgs{
		FileName: "report.txt",
		Reader:   strings.NewReader("hello"),
		Size:     5,
	})
	if err != nil {
		t.Fatalf("UploadFile: %v", err)
	}
	if !strings.HasPrefix(gotContentType, "multipart/form-data") {
		t.Errorf("content-type = %q", gotContentType)
	}
	if gotFileName != "report.txt" || gotFileContent != "hello" {
		t.Errorf("file = %q/%q", gotFileName, gotFileContent)
	}
	if result.FileId != "file-1" {
		t.Errorf("fileId = %q", result.FileId)
	}
}

func TestDownloadFileWritesBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write([]byte("binary-content"))
	})

	var buf strings.Builder
	n, err := client.DownloadFile(&DownloadFileArgs{FileId: "file-1"}, &buf)
	if err != nil {
		t.Fatalf("DownloadFile: %v", err)
	}
	if buf.String() != "binary-content" || n != int64(len("binary-content")) {
		t.Errorf("downloaded = %q (%d)", buf.String(), n)
	}
}

func TestNilArgsIsRejected(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not reach server")
	})
	if _, err := client.CreateAgent(nil); err == nil {
		t.Error("expect nil-args error for CreateAgent")
	}
	if _, err := client.CreateSession(nil); err == nil {
		t.Error("expect nil-args error for CreateSession")
	}
}

func TestUpdateAgentUsesUpdateSpecWithoutCrossVpc(t *testing.T) {
	var gotBody map[string]interface{}
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.Unmarshal(readBody(t, r), &gotBody)
		_, _ = w.Write([]byte(`{"result":{"agentId":"ag-1","version":2,"status":"created"}}`))
	})

	_, err := client.UpdateAgent(&UpdateAgentArgs{
		AgentId:  "ag-1",
		Metadata: Metadata{Name: "my-agent"},
		Spec: UpdateSpec{
			Spec:    Spec{HarnessType: "opencode", Model: &Model{ModelId: "m"}},
			Network: &UpdateNetwork{AllowOut: []string{"example.com"}},
		},
	})
	if err != nil {
		t.Fatalf("UpdateAgent: %v", err)
	}
	network := gotBody["spec"].(map[string]interface{})["network"].(map[string]interface{})
	if _, ok := network["crossVpc"]; ok {
		t.Error("update spec network should not carry crossVpc")
	}
}

func TestListSessionsSendsStatusFilter(t *testing.T) {
	var gotBodies []map[string]interface{}
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		_ = json.Unmarshal(readBody(t, r), &body)
		gotBodies = append(gotBodies, body)
		_, _ = w.Write([]byte(`{"result":{"total":1,"size":1,"list":[{"sessionId":"s-1","status":"RUNNING","ended":false}]}}`))
	})

	// Status 多选：查「运行中」时自行展开为 CREATING、RUNNING、PROVISIONING。
	result, err := client.ListSessions(&ListSessionsArgs{
		AgentId: "ag-1",
		Status:  []string{SessionStatusCreating, SessionStatusRunning, SessionStatusProvisioning},
	})
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	gotBody := gotBodies[0]
	statuses, ok := gotBody["status"].([]interface{})
	if !ok || len(statuses) != 3 ||
		statuses[0] != SessionStatusCreating || statuses[1] != SessionStatusRunning || statuses[2] != SessionStatusProvisioning {
		t.Errorf("status = %v, want [CREATING RUNNING PROVISIONING]", gotBody["status"])
	}
	if _, ok := gotBody["state"]; ok {
		t.Error("state should be omitted when unset")
	}
	if len(result.List) != 1 || result.List[0].Status != SessionStatusRunning {
		t.Errorf("list = %+v, want one RUNNING session", result.List)
	}

	// State 为保留兼容的历史参数，设置后仍随请求发送。
	if _, err := client.ListSessions(&ListSessionsArgs{State: SessionStateActive}); err != nil {
		t.Fatalf("ListSessions with state: %v", err)
	}
	if got := gotBodies[1]["state"]; got != SessionStateActive {
		t.Errorf("state = %v, want %q", got, SessionStateActive)
	}
	if _, ok := gotBodies[1]["status"]; ok {
		t.Error("status should be omitted when unset")
	}
}

// TestCancelTurnSendsSessionIdAndDecodesResult 验证取消当前轮次接口：请求体只带 sessionId，
// 响应 result 的 cancelRequested 被完整解码。
func TestCancelTurnSendsSessionIdAndDecodesResult(t *testing.T) {
	var gotBody map[string]interface{}
	answer := true
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.Unmarshal(readBody(t, r), &gotBody)
		_, _ = w.Write([]byte(`{"result":{"cancelRequested":` + strconv.FormatBool(answer) + `},"requestId":"req-cancel"}`))
	})

	result, err := client.CancelTurn(&CancelTurnArgs{SessionId: "s-1"})
	if err != nil {
		t.Fatalf("CancelTurn: %v", err)
	}
	if gotBody["sessionId"] != "s-1" {
		t.Errorf("sessionId = %v, want s-1", gotBody["sessionId"])
	}
	if len(gotBody) != 1 {
		t.Errorf("request body = %v, want only sessionId", gotBody)
	}
	if !result.CancelRequested {
		t.Error("CancelRequested = false, want true")
	}

	// 当前没有进行中的轮次时，服务端回 cancelRequested=false，不应被当成错误。
	answer = false
	result, err = client.CancelTurn(&CancelTurnArgs{SessionId: "s-1"})
	if err != nil {
		t.Fatalf("CancelTurn(false): %v", err)
	}
	if result.CancelRequested {
		t.Error("CancelRequested = true, want false")
	}
}
