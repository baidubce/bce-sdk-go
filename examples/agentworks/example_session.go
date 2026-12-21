package agentworkexamples

import (
	"fmt"

	"github.com/baidubce/bce-sdk-go/services/agentworks"
)

// CreateSession - create a session for an Agent, then poll until RUNNING
func CreateSession() {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	result, err := client.CreateSession(&agentworks.CreateSessionArgs{
		AgentName:      "my-agent",
		IdempotencyKey: "your-idempotency-key",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("CreateSession success: sessionId=%s status=%s\n", result.SessionId, result.Status)

	// 轮询直到 RUNNING 且未结束，之后才能发消息或建立事件流。
	detail, err := client.GetSession(&agentworks.GetSessionArgs{SessionId: result.SessionId})
	if err != nil {
		panic(err)
	}
	fmt.Printf("GetSession: status=%s ended=%v\n", detail.Status, detail.Ended)
}

// SendMessage - send a message and wait for the complete reply
func SendMessage(sessionId string) {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	reply, err := client.SendMessage(&agentworks.SendMessageArgs{
		SessionId: sessionId,
		Text:      "333*666等于多少?",
	})
	if err != nil {
		panic(err)
	}
	for _, part := range reply.Parts {
		fmt.Printf("[%s] %s\n", part.Type, part.Text)
	}
}

// StreamEvents - drive one turn over SSE and print incremental content
func StreamEvents(sessionId string) {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	err := client.StreamEvents(&agentworks.SendMessageArgs{
		SessionId: sessionId,
		Text:      "333*666等于多少?",
	}, func(chunk *agentworks.ChatCompletionChunk) error {
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				fmt.Print(choice.Delta.Content)
			}
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	fmt.Println()
}

// DeleteSession - delete and recycle a session
func DeleteSession(sessionId string) {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	result, err := client.DeleteSession(&agentworks.DeleteSessionArgs{SessionId: sessionId})
	if err != nil {
		panic(err)
	}
	fmt.Printf("DeleteSession success: ok=%v\n", result.Ok)
}

// CancelTurn - cancel the turn currently running in a session (takes effect asynchronously)
func CancelTurn(sessionId string) {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	result, err := client.CancelTurn(&agentworks.CancelTurnArgs{SessionId: sessionId})
	if err != nil {
		panic(err)
	}
	// cancelRequested=false 表示当前没有进行中的轮次，不是错误。
	fmt.Printf("CancelTurn: cancelRequested=%v\n", result.CancelRequested)
}
