package claude

import (
	"context"
	"fmt"
	"log"

	"github.com/liushuangls/go-anthropic/v2"
)

// Client implements the LLM Client interface for Claude
type Client struct {
	client *anthropic.Client
}

// NewClient creates a new Claude client
func NewClient(apiKey string) *Client {
	log.Printf("   [LLM] Creating Claude client (API key length: %d)", len(apiKey))
	return &Client{
		client: anthropic.NewClient(apiKey),
	}
}

// Ask implements the Client interface for Claude
func (c *Client) Ask(contextText, question string) (string, error) {
	log.Printf("   [LLM-Claude] Preparing prompt (context length: %d, question length: %d)", len(contextText), len(question))
	prompt := fmt.Sprintf(`
You are a helpful assistant.
Use ONLY the context below to answer.

Context:
%s

Question:
%s
`, contextText, question)
	log.Printf("   [LLM-Claude] Final prompt length: %d characters", len(prompt))

	log.Println("   [LLM-Claude] Sending request to Claude API...")
	resp, err := c.client.CreateMessages(context.Background(), anthropic.MessagesRequest{
		Model:     anthropic.ModelClaude3Dot5Sonnet20241022,
		MaxTokens: 4096,
		Messages: []anthropic.Message{
			{
				Role: anthropic.RoleUser,
				Content: []anthropic.MessageContent{
					anthropic.NewTextMessageContent(prompt),
				},
			},
		},
	})

	if err != nil {
		log.Printf("   [LLM-Claude] ✗ Error from Claude API: %v", err)
		return "", err
	}

	if len(resp.Content) == 0 {
		log.Printf("   [LLM-Claude] ✗ No content in response")
		return "", fmt.Errorf("no content in response")
	}

	answer := resp.Content[0].GetText()
	log.Printf("   [LLM-Claude] ✓ Response received (length: %d chars)", len(answer))
	log.Printf("   [LLM-Claude] Token usage - Input: %d, Output: %d",
		resp.Usage.InputTokens, resp.Usage.OutputTokens)
	return answer, nil
}
