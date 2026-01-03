package llm

import (
	"fmt"
	"log"

	"gibhub.com/LLMRAG/internal/llm/claude"
	"gibhub.com/LLMRAG/internal/llm/ollama"
	"gibhub.com/LLMRAG/internal/llm/openai"
)

// NewClient creates a new LLM client based on the provider
func NewClient(provider, openaiKey, claudeKey, ollamaEndpoint, ollamaModel string) (Client, error) {
	log.Printf("   [LLM] Creating %s client", provider)

	switch provider {
	case "openai":
		if openaiKey == "" {
			return nil, fmt.Errorf("OpenAI API key is required")
		}
		return openai.NewClient(openaiKey), nil
	case "claude":
		if claudeKey == "" {
			return nil, fmt.Errorf("Claude API key is required")
		}
		return claude.NewClient(claudeKey), nil
	case "ollama":
		return ollama.NewClient(ollamaEndpoint, ollamaModel)
	default:
		return nil, fmt.Errorf("unsupported provider: %s (supported: openai, claude, ollama)", provider)
	}
}
