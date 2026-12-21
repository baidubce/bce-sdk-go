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
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// callCase 描述一次接口调用：期望的路径与 result 响应体，以及触发这次调用的闭包。
type callCase struct {
	name string
	// wantPath 是期望命中的请求路径（含 /v1 前缀）。
	wantPath string
	// result 是 mock 服务端返回的 result 对象（JSON）。
	result string
	// invoke 执行一次接口调用，失败时返回 error。
	invoke func(c *Client) error
}

// TestAllEndpointsHitExpectedPath 逐个调用每个接口，断言命中正确的路径并解码出 result。
// 这样任何路径拼写错误或 JSON 字段不一致都会在单测里暴露，而不用等到联调。
func TestAllEndpointsHitExpectedPath(t *testing.T) {
	cases := []callCase{
		{"CreateAgent", "/v1/agents/create", `{"agentId":"ag-1","agentName":"a","version":1,"status":"created"}`,
			func(c *Client) error {
				_, err := c.CreateAgent(&CreateAgentArgs{Metadata: Metadata{Name: "a"}, Spec: Spec{HarnessType: "opencode"}})
				return err
			}},
		{"UpdateAgent", "/v1/agents/update", `{"agentId":"ag-1","version":2,"status":"created"}`,
			func(c *Client) error {
				_, err := c.UpdateAgent(&UpdateAgentArgs{Metadata: Metadata{Name: "a"}, Spec: UpdateSpec{Spec: Spec{HarnessType: "opencode"}}})
				return err
			}},
		{"GetAgent", "/v1/agents/get", `{"agentId":"ag-1","status":"created"}`,
			func(c *Client) error {
				_, err := c.GetAgent(&GetAgentArgs{AgentName: "a"})
				return err
			}},
		{"ListAgents", "/v1/agents/list", `{"total":1,"size":1,"list":[{"agentId":"ag-1"}]}`,
			func(c *Client) error {
				_, err := c.ListAgents(&ListAgentsArgs{PageNo: 1, PageSize: 20})
				return err
			}},
		{"DeleteAgent", "/v1/agents/delete", `{"agentId":"ag-1","agentName":"a"}`,
			func(c *Client) error {
				_, err := c.DeleteAgent(&DeleteAgentArgs{AgentName: "a"})
				return err
			}},
		{"ListModels", "/v1/agents/models/list", `{"models":[{"modelId":"m"}],"total":1,"size":1}`,
			func(c *Client) error {
				_, err := c.ListModels(&ListModelsArgs{})
				return err
			}},
		{"CreateModelService", "/v1/agents/createModelService", `{"serviceId":"ms-1","modelName":"glm","source":"CUSTOM_ENDPOINT"}`,
			func(c *Client) error {
				_, err := c.CreateModelService(&CreateModelServiceArgs{Source: ModelSourceCustomEndpoint, ModelName: "glm"})
				return err
			}},
		{"UpdateModelService", "/v1/agents/updateModelService", `{"serviceId":"ms-1","modelName":"glm"}`,
			func(c *Client) error {
				_, err := c.UpdateModelService(&UpdateModelServiceArgs{ServiceId: "ms-1"})
				return err
			}},
		{"DeleteModelService", "/v1/agents/deleteModelService", `{"serviceId":"ms-1","modelName":"glm"}`,
			func(c *Client) error {
				_, err := c.DeleteModelService(&DeleteModelServiceArgs{ServiceId: "ms-1"})
				return err
			}},
		{"CheckModelConnectivity", "/v1/agents/checkModelConnectivity", `{"connectivity":"OK"}`,
			func(c *Client) error {
				_, err := c.CheckModelConnectivity(&CheckModelConnectivityArgs{ServiceId: "ms-1"})
				return err
			}},
		{"CreateMcp", "/v1/agents/mcps/create", `{"mcpId":"mcp-1","name":"t","version":1}`,
			func(c *Client) error {
				_, err := c.CreateMcp(&CreateMcpArgs{Name: "t", ServerType: McpServerTypeRemote})
				return err
			}},
		{"UpdateMcp", "/v1/agents/mcps/update", `{"mcpId":"mcp-1","name":"t","version":2}`,
			func(c *Client) error {
				_, err := c.UpdateMcp(&UpdateMcpArgs{McpId: "mcp-1", Version: 1})
				return err
			}},
		{"GetMcp", "/v1/agents/mcps/get", `{"mcpId":"mcp-1","name":"t","remote":{"transport":"SSE","url":"u"}}`,
			func(c *Client) error {
				detail, err := c.GetMcp(&GetMcpArgs{McpId: "mcp-1"})
				if err == nil && (detail.Remote == nil || detail.Remote.Url != "u") {
					t.Fatalf("GetMcp remote not decoded: %+v", detail)
				}
				return err
			}},
		{"ListMcps", "/v1/agents/mcps/list", `{"total":1,"size":1,"list":[{"mcpId":"mcp-1"}]}`,
			func(c *Client) error {
				_, err := c.ListMcps(&ListMcpsArgs{})
				return err
			}},
		{"DeleteMcp", "/v1/agents/mcps/delete", `{"mcpId":"mcp-1","name":"t","version":1}`,
			func(c *Client) error {
				_, err := c.DeleteMcp(&DeleteMcpArgs{McpId: "mcp-1"})
				return err
			}},
		{"ListMcpTools", "/v1/agents/mcps/tools/list", `{"source":"REMOTE","tools":[{"name":"get_weather"}]}`,
			func(c *Client) error {
				_, err := c.ListMcpTools(&ListMcpToolsArgs{McpId: "mcp-1"})
				return err
			}},
		{"CreateSession", "/v1/agents/sessions", `{"sessionId":"s-1","status":"CREATING","expireAt":1,"reused":false}`,
			func(c *Client) error {
				_, err := c.CreateSession(&CreateSessionArgs{AgentName: "a"})
				return err
			}},
		{"SendMessage", "/v1/agents/sessions/message", `{"parts":[{"type":"text","text":"221778"}],"turnId":"turn-1"}`,
			func(c *Client) error {
				reply, err := c.SendMessage(&SendMessageArgs{SessionId: "s-1", Text: "hi"})
				if err == nil && (len(reply.Parts) != 1 || reply.Parts[0].Text != "221778") {
					t.Fatalf("SendMessage parts not decoded: %+v", reply)
				}
				return err
			}},
		{"GetSession", "/v1/agents/sessions/get", `{"sessionId":"s-1","status":"RUNNING","ended":false}`,
			func(c *Client) error {
				_, err := c.GetSession(&GetSessionArgs{SessionId: "s-1"})
				return err
			}},
		{"ListSessions", "/v1/agents/sessions/list", `{"total":1,"size":1,"list":[{"sessionId":"s-1"}]}`,
			func(c *Client) error {
				_, err := c.ListSessions(&ListSessionsArgs{AgentId: "ag-1"})
				return err
			}},
		{"DeleteSession", "/v1/agents/sessions/delete", `{"ok":true}`,
			func(c *Client) error {
				_, err := c.DeleteSession(&DeleteSessionArgs{SessionId: "s-1"})
				return err
			}},
		{"CancelTurn", "/v1/agents/sessions/turn/cancel", `{"cancelRequested":true}`,
			func(c *Client) error {
				_, err := c.CancelTurn(&CancelTurnArgs{SessionId: "s-1"})
				return err
			}},
		{"ListMessages", "/v1/agents/sessions/messages/list", `{"historyStatus":"RECORDED","list":[{"messageId":"m-1"}],"isTruncated":false}`,
			func(c *Client) error {
				_, err := c.ListMessages(&ListMessagesArgs{SessionId: "s-1"})
				return err
			}},
		{"GetMessage", "/v1/agents/sessions/messages/get", `{"messageId":"m-1","kind":"text","content":"hi"}`,
			func(c *Client) error {
				msg, err := c.GetMessage(&GetMessageArgs{SessionId: "s-1", MessageId: "m-1"})
				if err == nil && msg.Content != "hi" {
					t.Fatalf("GetMessage content not decoded: %+v", msg)
				}
				return err
			}},
		{"ListFiles", "/v1/agents/files/list", `{"total":1,"size":1,"list":[{"fileId":"f-1"}]}`,
			func(c *Client) error {
				_, err := c.ListFiles(&ListFilesArgs{})
				return err
			}},
		{"DeleteFile", "/v1/agents/files/delete", `{"ok":true}`,
			func(c *Client) error {
				_, err := c.DeleteFile(&DeleteFileArgs{FileId: "f-1"})
				return err
			}},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			var gotPath, gotMethod string
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				gotPath, gotMethod = r.URL.Path, r.Method
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"result":` + tc.result + `,"requestId":"req"}`))
			})
			if err := tc.invoke(client); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if gotMethod != http.MethodPost {
				t.Errorf("method = %q, want POST", gotMethod)
			}
			if gotPath != tc.wantPath {
				t.Errorf("path = %q, want %q", gotPath, tc.wantPath)
			}
		})
	}
}

func TestGetAgentDecodesNestedDefSpec(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"result":{"agentId":"ag-1","def":{"metadata":{"name":"a"},` +
			`"spec":{"harnessType":"opencode","model":{"modelId":"m"}}}}}`))
	})
	detail, err := client.GetAgent(&GetAgentArgs{AgentName: "a"})
	if err != nil {
		t.Fatalf("GetAgent: %v", err)
	}
	spec := &Spec{}
	if err := json.Unmarshal(detail.Def.Spec, spec); err != nil {
		t.Fatalf("unmarshal def.spec: %v", err)
	}
	if spec.HarnessType != "opencode" || spec.Model == nil || spec.Model.ModelId != "m" {
		t.Errorf("decoded spec = %+v", spec)
	}
}

func TestUploadFileFromPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.md")
	if err := os.WriteFile(path, []byte("# hello"), 0600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	args, err := UploadFileFromPath(path)
	if err != nil {
		t.Fatalf("UploadFileFromPath: %v", err)
	}
	if args.FileName != "sample.md" || args.Size != int64(len("# hello")) {
		t.Errorf("args = %+v", args)
	}

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"result":{"fileId":"f-1","name":"sample.md"}}`))
	})
	info, err := client.UploadFile(args)
	if err != nil {
		t.Fatalf("UploadFile: %v", err)
	}
	if info.FileId != "f-1" {
		t.Errorf("fileId = %q", info.FileId)
	}
}

func TestDownloadFileToPath(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("file-body"))
	})
	savePath := filepath.Join(t.TempDir(), "out.bin")
	n, err := client.DownloadFileToPath(&DownloadFileArgs{FileId: "f-1"}, savePath)
	if err != nil {
		t.Fatalf("DownloadFileToPath: %v", err)
	}
	got, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if n != int64(len("file-body")) || string(got) != "file-body" {
		t.Errorf("saved %q (%d bytes)", got, n)
	}
}

func TestGuessContentType(t *testing.T) {
	tests := map[string]string{
		"a.pdf": "application/pdf",
		"a.PNG": "image/png",
		"a.unk": "application/octet-stream",
		"noext": "application/octet-stream",
	}
	for name, want := range tests {
		if got := guessContentType(name); got != want {
			t.Errorf("guessContentType(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestServiceErrorErrorMessage(t *testing.T) {
	err := &ServiceError{Code: "X", Message: "m", RequestID: "r", StatusCode: 400}
	want := "[StatusCode: 400; Code: X; Message: m; RequestId: r]"
	if err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}
}

func TestActorIdAndPathPrefixGetters(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {})
	client.SetActorId("u1").SetPathPrefix("/api/agentworks/harness")
	if client.ActorId() != "u1" {
		t.Errorf("ActorId = %q", client.ActorId())
	}
	if client.PathPrefix() != "/api/agentworks/harness" {
		t.Errorf("PathPrefix = %q", client.PathPrefix())
	}
}
