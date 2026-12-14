package engine

import (
	"context"
	"fmt"
	"log"

	"github.com/wuonhai/whai/internal/provider"
	"github.com/wuonhai/whai/internal/schema"
	"github.com/wuonhai/whai/internal/tools"
)

type AgentEngine struct {
	provider provider.LLMProvider
	registry tools.Registry

	// WorkDir is the engine's work space, where it can read/write files, store temporary data, etc.
	WorkDir string
}

func NewAgentEngine(provider provider.LLMProvider, registry tools.Registry, workDir string) *AgentEngine {
	return &AgentEngine{
		provider: provider,
		registry: registry,
		WorkDir:  workDir,
	}
}

func (e *AgentEngine) Run(ctx context.Context, userPrompt string) error {
	log.Printf("[Engine] starting agent engine (workdir=%q)", e.WorkDir)

	// 1. Initialize the conversation context
	// In a real-world scenario, this would be loaded by a dynamic prompt assembler from AGENTS.md. For now, we'll hardcode it in English.
	contextHistory := []schema.Message{
		{
			Role:    schema.RoleSystem,
			Content: "You are whai, an expert assistant. You have full access to tools in the workspace.",
		},
		{
			Role:    schema.RoleUser,
			Content: userPrompt,
		},
	}

	turnCount := 0

	// 2. Start the main loop
	for {
		turnCount++
		log.Printf("========== [Turn %d] START ==========\n", turnCount)

		// get current available tools from the registry
		availableTools := e.registry.GetAvailableTools()

		// Send an inference request to the LLM (with reasoning)
		log.Printf("[Engine] Thinking ...")
		responseMsg, err := e.provider.Generate(ctx, contextHistory, availableTools)

		if err != nil {
			return fmt.Errorf("LLM generation error: %w", err)
		}

		// append the LLM's response to the conversation context
		contextHistory = append(contextHistory, *responseMsg)

		// if the response is a text message, print it (this usually is a thinking process or a final answer)
		if responseMsg.Content != "" {
			fmt.Printf("🤖 Model: %s\n", responseMsg.Content)
		}

		// 3. Exit condition check
		// if the response dose not request any tool call, we consider the task completed and exit the main loop.
		if len(responseMsg.ToolCalls) == 0 {
			log.Println("[Engine] Task completed, exiting loop.")
			break
		}

		// 4. Execute tool calls and Get the Observations
		for _, toolCall := range responseMsg.ToolCalls {
			log.Printf("  -> 🛠️ Execute Tool: [%s], Args: %s\n", toolCall.Name, string(toolCall.Arguments))

			// Execute the tool calls by the registry

			result := e.registry.Execute(ctx, toolCall)

			if result.IsError {
				log.Printf("  -> ❌ Tool Execution failed: %s\n", result.Output)
			} else {
				log.Printf("  -> ✅ Tool Execution succeeded (Response: %d Bytes)\n", len(result.Output))
			}

			// Wrap the observation into a User Message and append it to the context history
			// ⚠️ Note: ToolCallID must be included! This is critical for maintaining the LLM reasoning chain
			observationMsg := schema.Message{
				Role:       schema.RoleUser,
				Content:    result.Output,
				ToolCallID: toolCall.ID,
			}
			contextHistory = append(contextHistory, observationMsg)
		}

		// 5. End of turn
		log.Printf("========== [Turn %d] END ==========\n", turnCount)

	}

	return nil

}
