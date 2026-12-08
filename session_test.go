package nand

import (
	"context"
	"testing"
)

func TestSessionMultiTurnAndReset(t *testing.T) {
	provider := &fakeProvider{
		responses: []CompletionResponse{
			{
				FinishReason: "stop",
				Message:      Message{Role: RoleAssistant, Content: "hi there"},
				Usage:        Usage{InputTokens: 10, OutputTokens: 5, TotalTokens: 15},
			},
			{
				FinishReason: "stop",
				Message:      Message{Role: RoleAssistant, Content: "you said hello"},
				Usage:        Usage{InputTokens: 30, OutputTokens: 8, TotalTokens: 38},
			},
			{
				FinishReason: "stop",
				Message:      Message{Role: RoleAssistant, Content: "fresh start"},
				Usage:        Usage{InputTokens: 12, OutputTokens: 4, TotalTokens: 16},
			},
		},
	}

	agent, err := NewAgent(AgentConfig{
		Provider: provider,
		Pricing:  Pricing{InputPerMillion: 1.0, OutputPerMillion: 2.0},
	})
	if err != nil {
		t.Fatalf("NewAgent error: %v", err)
	}

	session := agent.NewSession()

	r1, err := session.Send(context.Background(), "hello")
	if err != nil {
		t.Fatalf("first Send error: %v", err)
	}
	if r1.Reply != "hi there" {
		t.Fatalf("got reply %q, want %q", r1.Reply, "hi there")
	}

	r2, err := session.Send(context.Background(), "what did I say?")
	if err != nil {
		t.Fatalf("second Send error: %v", err)
	}
	if r2.Reply != "you said hello" {
		t.Fatalf("got reply %q, want %q", r2.Reply, "you said hello")
	}

	if got := len(provider.requests[1].Messages); got != 3 {
		t.Fatalf("second request messages=%d, want 3 (user, assistant, user)", got)
	}
	if session.Turns() != 2 {
		t.Errorf("session.Turns()=%d, want 2", session.Turns())
	}
	if session.Usage().TotalTokens != 53 {
		t.Errorf("session.Usage().TotalTokens=%d, want 53", session.Usage().TotalTokens)
	}

	session.Reset()
	if len(session.Messages()) != 0 || session.Turns() != 0 || session.Usage().TotalTokens != 0 {
		t.Fatalf("expected Reset to clear session state")
	}

	if _, err := session.Send(context.Background(), "new topic"); err != nil {
		t.Fatalf("third Send error: %v", err)
	}
	if got := len(provider.requests[2].Messages); got != 1 {
		t.Fatalf("request after Reset messages=%d, want 1", got)
	}
}
