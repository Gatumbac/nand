package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Gatumbac/nand"
)

type stubProvider struct {
	responses []nand.CompletionResponse
	requests  []nand.CompletionRequest
}

func (p *stubProvider) Complete(_ context.Context, req nand.CompletionRequest) (nand.CompletionResponse, error) {
	p.requests = append(p.requests, req)
	idx := len(p.requests) - 1
	return p.responses[idx], nil
}

type stubExecTool struct {
	ran bool
}

func (t *stubExecTool) Name() string                 { return "demo_exec" }
func (t *stubExecTool) Description() string          { return "demo exec tool" }
func (t *stubExecTool) Schema() json.RawMessage      { return json.RawMessage(`{"type":"object"}`) }
func (t *stubExecTool) Permission() nand.PermissionLevel { return nand.PermissionExec }
func (t *stubExecTool) Run(_ context.Context, _ json.RawMessage) (string, error) {
	t.ran = true
	return "exec ok", nil
}

func TestREPLCommandsAndSharedStdinApproval(t *testing.T) {
	provider := &stubProvider{
		responses: []nand.CompletionResponse{
			{
				FinishReason: "tool_calls",
				Message: nand.Message{
					Role:      nand.RoleAssistant,
					ToolCalls: []nand.ToolCall{{ID: "c1", Name: "demo_exec", Arguments: json.RawMessage(`{"cmd":"ls"}`)}},
				},
				Usage: nand.Usage{InputTokens: 20, OutputTokens: 10, TotalTokens: 30},
			},
			{
				FinishReason: "stop",
				Message:      nand.Message{Role: nand.RoleAssistant, Content: "done running"},
				Usage:        nand.Usage{InputTokens: 40, OutputTokens: 12, TotalTokens: 52},
			},
		},
	}

	tool := &stubExecTool{}
	reg, err := nand.NewRegistry(tool)
	if err != nil {
		t.Fatalf("NewRegistry error: %v", err)
	}

	input := strings.Join([]string{
		"/help",
		"run demo",
		"s",
		"/stats",
		"/clear",
		"/exit",
	}, "\n") + "\n"

	reader := bufio.NewReader(strings.NewReader(input))
	var stdout, stderr bytes.Buffer

	agent, err := nand.NewAgent(nand.AgentConfig{
		Provider: provider,
		Registry: reg,
		Approver: newTerminalApprover(reader, &stderr),
		Tracer:   newUITracer(&stderr),
	})
	if err != nil {
		t.Fatalf("NewAgent error: %v", err)
	}

	opts := cliOptions{model: "test-model"}
	if err := runREPL(context.Background(), agent, opts, reader, &stdout, &stderr); err != nil {
		t.Fatalf("runREPL error: %v", err)
	}

	if !tool.ran {
		t.Fatalf("expected demo_exec tool to run after 's' approval")
	}
	if !strings.Contains(stdout.String(), "done running") {
		t.Errorf("stdout missing reply: %q", stdout.String())
	}
	errOut := stderr.String()
	for _, want := range []string{"Comandos:", "¿Permitir demo_exec", "→ demo_exec", "turns=2", "Historial reiniciado."} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr missing %q:\n%s", want, errOut)
		}
	}
}

func TestUITracerFormatting(t *testing.T) {
	var buf bytes.Buffer
	tr := newUITracer(&buf)

	allowed := true
	denied := false
	_ = tr.WriteEvent(nand.TraceEvent{Type: "tool_call", ToolName: "read", Allowed: &allowed, DurationMS: 3, Truncated: true})
	_ = tr.WriteEvent(nand.TraceEvent{Type: "tool_call", ToolName: "bash", Allowed: &denied, Detail: "permission denied"})
	_ = tr.WriteEvent(nand.TraceEvent{Type: "compaction", Detail: "compacted 2 tool messages"})

	out := buf.String()
	for _, want := range []string{"→ read", "(3ms)", "[truncated]", "✗ bash (permission denied)", "⟳ compacted 2 tool messages"} {
		if !strings.Contains(out, want) {
			t.Errorf("uiTracer output missing %q:\n%s", want, out)
		}
	}
}
