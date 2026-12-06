package agentworkexamples

import (
	"fmt"

	"github.com/baidubce/bce-sdk-go/services/agentworks"
)

// CreateAgent - create an Agent definition
func CreateAgent() {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, err := agentworks.NewClient(ak, sk, endpoint)
	if err != nil {
		panic(err)
	}

	result, err := client.CreateAgent(&agentworks.CreateAgentArgs{
		Metadata: agentworks.Metadata{Name: "my-agent", Description: "示例 Agent"},
		Spec: agentworks.Spec{
			HarnessType:  "opencode",
			Model:        &agentworks.Model{ModelId: "deepseek-v4.1-flash"},
			SystemPrompt: "你是 {{name}}，请帮助用户完成任务。",
			HarnessConfig: &agentworks.HarnessConfig{
				Tools: &agentworks.ToolsConfig{Builtin: []string{"bash", "file_ops"}},
			},
		},
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("CreateAgent success: agentId=%s status=%s\n", result.AgentId, result.Status)
}

// GetAgent - query an Agent detail by name
func GetAgent() {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	detail, err := client.GetAgent(&agentworks.GetAgentArgs{AgentName: "my-agent"})
	if err != nil {
		panic(err)
	}
	fmt.Printf("GetAgent success: agentId=%s status=%s\n", detail.AgentId, detail.Status)
}

// ListAgents - list Agents in the current account
func ListAgents() {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	result, err := client.ListAgents(&agentworks.ListAgentsArgs{
		AgentNamePrefix: "my-",
		PageNo:          1,
		PageSize:        20,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("ListAgents success: total=%d size=%d\n", result.Total, result.Size)
}

// DeleteAgent - delete an Agent definition
func DeleteAgent() {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	result, err := client.DeleteAgent(&agentworks.DeleteAgentArgs{AgentName: "my-agent"})
	if err != nil {
		panic(err)
	}
	fmt.Printf("DeleteAgent success: agentId=%s\n", result.AgentId)
}
