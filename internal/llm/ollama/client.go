package ollama

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/ollama/ollama/api"
)

// Client implements the LLM Client interface for Ollama
type Client struct {
	client   *api.Client
	model    string
	endpoint string
}

// NewClient creates a new Ollama client
func NewClient(endpoint, model string) (*Client, error) {
	if endpoint == "" {
		endpoint = "http://localhost:11434"
	}
	if model == "" {
		model = "llama3.2"
	}

	log.Printf("   [LLM] Creating Ollama client (endpoint: %s, model: %s)", endpoint, model)

	client, err := api.ClientFromEnvironment()
	if err != nil {
		return nil, fmt.Errorf("failed to create Ollama client: %w", err)
	}

	return &Client{
		client:   client,
		model:    model,
		endpoint: endpoint,
	}, nil
}

// Ask implements the Client interface for Ollama
func (c *Client) Ask(contextText, question string) (string, error) {
	log.Printf("   [LLM-Ollama] Preparing prompt (context length: %d, question length: %d)", len(contextText), len(question))
	prompt := fmt.Sprintf(`
You are a helpful assistant.
Use ONLY the context below to answer.

Context:
%s

Question:
%s
`, contextText, question)
	log.Printf("   [LLM-Ollama] Final prompt length: %d characters", len(prompt))

	log.Printf("   [LLM-Ollama] Sending request to Ollama (model: %s)...", c.model)

	req := &api.GenerateRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: new(bool), // Disable streaming
	}

	var answer strings.Builder
	respFunc := func(resp api.GenerateResponse) error {
		answer.WriteString(resp.Response)
		return nil
	}

	err := c.client.Generate(context.Background(), req, respFunc)
	if err != nil {
		log.Printf("   [LLM-Ollama] ✗ Error from Ollama API: %v", err)
		return "", err
	}

	result := answer.String()
	log.Printf("   [LLM-Ollama] ✓ Response received (length: %d chars)", len(result))

	return result, nil
}
