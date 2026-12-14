package tools

import (
	"context"

	"github.com/wuonhai/whai/internal/schema"
)

// define tool registry and distribution
type Registry interface {
	// GetAvailableTools retrieves the schemas of all currently registered tools.
	GetAvailableTools() []schema.ToolDefinition

	// Execute really executes a tool call and returns the result.
	Execute(ctx context.Context, toolCall schema.ToolCall) schema.ToolResult
}
