package openai

import (
	"context"
	"fmt"
	"log"

	openai "github.com/sashabaranov/go-openai"
)

// Client implements the LLM Client interface for OpenAI
type Client struct {
	client *openai.Client
}

// NewClient creates a new OpenAI client
func NewClient(apiKey string) *Client {
	log.Printf("   [LLM] Creating OpenAI client (API key length: %d)", len(apiKey))
	return &Client{
		client: openai.NewClient(apiKey),
	}
}

// Ask implements the Client interface for OpenAI
func (c *Client) Ask(contextText, question string) (string, error) {
	log.Printf("   [LLM-OpenAI] Preparing prompt (context length: %d, question length: %d)", len(contextText), len(question))
	prompt := fmt.Sprintf(`
You are a helpful assistant.
Use ONLY the context below to answer.

Context:
%s

Question:
%s
`, contextText, question)
	log.Printf("   [LLM-OpenAI] Final prompt length: %d characters", len(prompt))

	log.Println("   [LLM-OpenAI] Sending request to OpenAI API...")
	resp, err := c.client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: openai.GPT4oMini,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleUser, Content: prompt},
			},
		},
	)

	if err != nil {
		log.Printf("   [LLM-OpenAI] ✗ Error from OpenAI API: %v", err)
		return "", err
	}

	answer := resp.Choices[0].Message.Content
	log.Printf("   [LLM-OpenAI] ✓ Response received (length: %d chars)", len(answer))
	log.Printf("   [LLM-OpenAI] Token usage - Prompt: %d, Completion: %d, Total: %d",
		resp.Usage.PromptTokens, resp.Usage.CompletionTokens, resp.Usage.TotalTokens)
	return answer, nil
}
