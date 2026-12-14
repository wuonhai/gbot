package main

import (
	"context"
	"log"

	"os"

	"github.com/wuonhai/whai/internal/engine"
	"github.com/wuonhai/whai/internal/schema"
)

// ==========================================
// 1. Mock LLM Provider
// ==========================================

type mockProvider struct {
	turn int
}

func (m *mockProvider) Generate(ctx context.Context, messages []schema.Message, availableTools []schema.ToolDefinition) (*schema.Message, error) {
	m.turn++

	// first turn, mock a bash execution request
	if m.turn == 1 {
		return &schema.Message{
			Role:    schema.RoleAssistant,
			Content: "Let me hava a look what files are in the current directory.",
			ToolCalls: []schema.ToolCall{
				{
					ID:        "call_123",
					Name:      "bash",
					Arguments: []byte(`{"command": "ls -la"}`),
				},
			},
		}, nil
	}

	return &schema.Message{
		Role:    schema.RoleAssistant,
		Content: "Look the file list, include main.go, task completed",
	}, nil
}

// ==========================================
// 2. Mock Tool Registry
// ==========================================

type mockRegistry struct{}

func (m *mockRegistry) GetAvailableTools() []schema.ToolDefinition {
	return nil
}

func (m *mockRegistry) Execute(ctx context.Context, toolCall schema.ToolCall) schema.ToolResult {
	return schema.ToolResult{
		ToolCallID: toolCall.ID,
		Output:     "-rw-r--r--  1 user group  234 Oct 24 10:00 main.go\n",
		IsError:    false,
	}
}

// ==========================================
// 3. assembly and run the engine
// ==========================================

func main() {

	workDir, _ := os.Getwd()

	provider := &mockProvider{}
	registry := &mockRegistry{}

	eng := engine.NewAgentEngine(provider, registry, workDir)

	err := eng.Run(context.Background(), "帮我检查一下当前目录的文件")
	if err != nil {
		log.Fatal("Engine Crash: &v", err)
	}

}
