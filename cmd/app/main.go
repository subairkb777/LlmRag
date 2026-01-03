package main

import (
	"fmt"
	"log"
	"strings"

	"gibhub.com/LLMRAG/internal/config"
	"gibhub.com/LLMRAG/internal/embedding"
	"gibhub.com/LLMRAG/internal/ingest"
	"gibhub.com/LLMRAG/internal/llm"
	"gibhub.com/LLMRAG/internal/vectorstore"
)

func main() {
	log.Println("🚀 Starting LLM RAG application...")

	log.Println("📋 Step 1: Loading configuration")
	cfg := config.Load()
	log.Printf("   ✓ Config loaded - Provider: %s, ChunkSize: %d, TopK: %d", cfg.Provider, cfg.ChunkSize, cfg.TopK)

	log.Println("\n🔌 Step 2: Initializing LLM client")
	client, err := llm.NewClient(cfg.Provider, cfg.OpenAIKey, cfg.ClaudeKey, cfg.OllamaEndpoint, cfg.OllamaModel)
	if err != nil {
		log.Fatalf("   ✗ Failed to initialize LLM client: %v", err)
	}
	log.Printf("   ✓ %s client initialized", cfg.Provider)

	// Sample document
	doc := `
Golang is a statically typed programming language developed by Google.
It is known for simplicity, concurrency with goroutines, and strong performance.

Retrieval Augmented Generation (RAG) enhances LLMs by retrieving relevant
information from external sources before generating responses.
`

	log.Println("\n📥 Step 3: Ingesting document...")
	log.Printf("   Document length: %d characters", len(doc))

	// 1. Chunk document
	log.Println("\n📄 Step 4: Chunking document")
	chunks := ingest.ChunkText(doc, cfg.ChunkSize)
	log.Printf("   ✓ Created %d chunks", len(chunks))

	// 2. Create vector store
	log.Println("\n💾 Step 5: Creating vector store")
	store := vectorstore.NewInMemoryStore()
	log.Println("   ✓ In-memory store initialized")

	// 3. Embed & store
	log.Println("\n🔢 Step 6: Generating embeddings and storing chunks")
	// Use empty key for Ollama to trigger local embeddings
	embedKey := cfg.OpenAIKey
	if cfg.Provider == "ollama" {
		embedKey = "" // Use local Ollama embeddings
	}
	for i, chunk := range chunks {
		log.Printf("   Processing chunk %d/%d (length: %d chars)", i+1, len(chunks), len(chunk))
		embedding, err := embedding.Create(embedKey, chunk)
		if err != nil {
			log.Fatalf("   ✗ Error creating embedding for chunk %d: %v", i, err)
		}
		log.Printf("   ✓ Embedding created (dimension: %d)", len(embedding))
		store.Add(fmt.Sprintf("chunk-%d", i), chunk, embedding)
		log.Printf("   ✓ Chunk %d stored", i+1)
	}

	log.Println("\n✅ Document indexed successfully")

	// 4. Query
	query := "Explain RAG and its benefits"
	log.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Println("\n❓ Step 7: Processing query")
	log.Printf("   Question: %s", query)

	log.Println("\n🔢 Step 8: Creating query embedding")
	queryEmbedding, err := embedding.Create(embedKey, query)
	if err != nil {
		log.Fatalf("   ✗ Error creating query embedding: %v", err)
	}
	log.Printf("   ✓ Query embedding created (dimension: %d)", len(queryEmbedding))

	// 5. Search
	log.Println("\n🔍 Step 9: Searching for relevant chunks")
	log.Printf("   Searching for top %d matches", cfg.TopK)
	results := store.Search(queryEmbedding, cfg.TopK)
	log.Printf("   ✓ Found %d relevant chunks", len(results))

	// 6. Build context
	log.Println("\n📝 Step 10: Building context from retrieved chunks")
	var context strings.Builder
	for _, r := range results {
		log.Printf("   Adding chunk %s (length: %d chars)", r.ID, len(r.Text))
		context.WriteString(r.Text)
		context.WriteString("\n---\n")
	}
	log.Printf("   ✓ Context built (total length: %d chars)", context.Len())

	// 7. Ask LLM
	log.Println("\n🤖 Step 11: Querying LLM with context")
	answer, err := client.Ask(context.String(), query)
	if err != nil {
		log.Fatalf("   ✗ Error querying LLM: %v", err)
	}
	log.Println("   ✓ LLM response received")

	log.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("\n🧠 Answer:\n", answer)
	log.Println("\n✅ Application completed successfully")
}
