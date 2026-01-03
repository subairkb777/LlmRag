package config

import "os"

type Config struct {
	Provider       string // "openai", "claude", or "ollama"
	OpenAIKey      string
	ClaudeKey      string
	OllamaEndpoint string // Ollama server endpoint (default: http://localhost:11434)
	OllamaModel    string // Ollama model name (default: llama3.2)
	ChunkSize      int
	TopK           int
}

func Load() Config {
	cfg := Config{
		Provider:       "ollama",                    // Change to "openai", "claude", or "ollama"
		OpenAIKey:      os.Getenv("OPENAI_API_KEY"), // Set via environment variable
		ClaudeKey:      os.Getenv("CLAUDE_API_KEY"), // Set via environment variable
		OllamaEndpoint: "http://localhost:11434",
		OllamaModel:    "llama3.2", // or "llama3.1", "mistral", etc.
		ChunkSize:      100,
		TopK:           3,
	}
	return cfg
}
