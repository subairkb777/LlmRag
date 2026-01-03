package embedding

import (
	"context"
	"log"

	"github.com/ollama/ollama/api"
	openai "github.com/sashabaranov/go-openai"
)

// Create generates an embedding for the given text
// Uses OpenAI if apiKey is provided, otherwise uses Ollama locally
func Create(apiKey, text string) ([]float32, error) {
	log.Printf("   [Embedder] Creating embedding for text (length: %d)", len(text))

	// If no API key provided, use Ollama for local embeddings
	if apiKey == "" {
		return createOllamaEmbedding(text)
	}

	// Use OpenAI embeddings
	client := openai.NewClient(apiKey)
	resp, err := client.CreateEmbeddings(
		context.Background(),
		openai.EmbeddingRequest{
			Model: openai.AdaEmbeddingV2,
			Input: text,
		},
	)
	if err != nil {
		log.Printf("   [Embedder] ✗ Error creating embedding: %v", err)
		return nil, err
	}

	embedding := resp.Data[0].Embedding
	log.Printf("   [Embedder] ✓ Embedding created successfully (dimension: %d)", len(embedding))
	return embedding, nil
}

// createOllamaEmbedding uses Ollama's local embedding model
func createOllamaEmbedding(text string) ([]float32, error) {
	log.Println("   [Embedder] Using Ollama local embeddings (nomic-embed-text)")

	client, err := api.ClientFromEnvironment()
	if err != nil {
		log.Printf("   [Embedder] ✗ Error creating Ollama client: %v", err)
		return nil, err
	}

	req := &api.EmbedRequest{
		Model: "nomic-embed-text",
		Input: text,
	}

	resp, err := client.Embed(context.Background(), req)
	if err != nil {
		log.Printf("   [Embedder] ✗ Error creating Ollama embedding: %v", err)
		return nil, err
	}

	if len(resp.Embeddings) == 0 {
		log.Printf("   [Embedder] ✗ No embeddings returned")
		return nil, err
	}

	// Convert []float64 to []float32
	embedding := make([]float32, len(resp.Embeddings[0]))
	for i, v := range resp.Embeddings[0] {
		embedding[i] = float32(v)
	}

	log.Printf("   [Embedder] ✓ Ollama embedding created successfully (dimension: %d)", len(embedding))
	return embedding, nil
}
