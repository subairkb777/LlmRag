# LLM RAG Project

A Retrieval-Augmented Generation (RAG) system with support for both OpenAI and Claude LLMs.

## Architecture

The project uses an interface-based design pattern to support multiple LLM providers:

### Interface Design
```go
type Client interface {
    Ask(contextText, question string) (string, error)
}
```

### Supported Providers
- **OpenAI** (GPT-4o Mini)
- **Claude** (Claude 3.5 Sonnet)
- **Ollama** (Local - Llama 3.2, Mistral, etc.)

### Components

1. **Config** (`internal/config/config.go`)
   - Provider selection (`openai`, `claude`, or `ollama`)
   - API keys for cloud providers
   - Ollama endpoint and model configuration
   - Chunk size and TopK configuration

2. **LLM Interface** (`internal/llm/`)
   - `interface.go` - Defines the Client interface
   - `factory.go` - Factory pattern for creating clients
   - `openai/client.go` - OpenAI implementation
   - `ollama/client.go` - Ollama (local) implementation
   - `claude/client.go` - Claude implementation

3. **Embedding** (`internal/embeddwhen API key is provided
   - Falls back to Ollama's nomic-embed-text for local embeddings
   - Uses OpenAI's Ada embeddings (regardless of LLM provider)

4. **Vector Store** (`internal/vectorstore/`)
   - In-memory storage with cosine similarity search

5. **Document Processing** (`internal/ingest/`)
   - Text chunking and loading

## Setup

### 1. Install Dependencies
```bash
go mod tidy
```

### 2. Configure Provider

Edit `internal/config/config.go`:

```go
func Load() Config {    "ollama",     // Change to "openai", "claude", or "ollama"
        OpenAIKey:      "your-openai-api-key",
        ClaudeKey:      "your-claude-api-key",
        OllamaEndpoint: "http://localhost:11434",
        OllamaModel:    "llama3.2",  // or "llama3.1", "mistral", etc.
        ChunkSize:      300,
        TopK:    eKey:  "your-claude-api-key",
        ChunkSize:  300,
        TopK:       3,
    }
    return cfg
}
```

**Security Note:** Never commit API keys to version control. Use environment variables in production:
```go
OpenAIKey: os.Getenv("OPENAI_API_KEY"),
ClaudeKey: os.Geten / Install Ollama

**OpenAI:**
1. Visit [platform.openai.com](https://platform.openai.com)
2. Go to API keys section
3. Create a new secret key
4. Ensure billing is set up

**Claude:**
1. Visit [console.anthropic.com](https://console.anthropic.com)
2. Go to API keys section
3. Create a new API key
4. Ensure billing is set up

**Ollama (Local - No API Key Required):**
1. Install Ollama:
   ```bash
   # macOS
   brew install ollama
   
   # Linux
   curl -fsSL https://ollama.com/install.sh | sh
   ```

2. Start Ollama service:
   ```bash
   

### Run with Ollama (Local)
```bash
# Set provider to "ollama" in config
# No API key required!
go run cmd/app/main.go
```# macOS
   brew services start ollama
   
   # Linux (run in background)
   ollama serve &
   ```

3. Pull a model:
   ```bash
   ollama pull llama3.2      # 3B model, fast and efficient
   ollama pull llama3.1      # 8B model, more capable
   ollama pull mistral       # Alternative option
   ```

4. Pull the embedding model:
   ```bash
   ollama pull nomic-embed-text
   ```.com](https://console.anthropic.com)
2. Go to API keys section
3. Create a new API key
4. Ensure billing is set up

## Usage

### Run with OpenAI
```bash
# Set provider to "openai" in config
go run cmd/app/main.go)

### Ollama (Local)
- **LLM:** Llama 3.2 (3B), Llama 3.1 (8B), Mistral, or any Ollama model
- **Embeddings:** nomic-embed-text (768 dimensions)
- **Benefits:** No API costs, runs completely offline, privacy-focused
```

### Run with Claude
```bash
# Set provider to "claude" in config
go run cmd/app/main.go
```

### Using Environment Variables
```bash
export OPENAI_API_KEY="sk-..."
export CLAUDE_API_KEY="sk-ant-..."
go run cmd/app/main.go
```

## Execution Flow

The detailed logs show the complete execution path:

1. **Configuration Loading** - Load provider and settings
2. **Client Initialization** - Create OpenAI or Claude client
3. **Document Ingestion** - Load sample document
4. **Chunking** - Split document into manageable chunks
5. **Vector Store** - Initialize in-memory storage
6. **Embedding Generation** - Create embeddings for each chunk (uses OpenAI)
7. **Query Processing** - Process user question
8. **Query Embedding** - Create embedding for the query
9. **Similarity Search** - Find most relevant chunks
10. **Context Building** - Combine retrieved chunks
11. **LLM Query** - Send context + question to selected LLM
12. **Response** - Return the answer

## Models Used

### OpenAI
- **LLM:** GPT-4o Mini (`gpt-4o-mini`)
- **Embeddings:** text-embedding-ada-002

### Claude
- **LLM:** Claude 3.5 Sonnet (2024-10-22)
- **Embeddings:** OpenAI Ada (Claude doesn't provide embeddings yet)

## Token Usage

Both implementations log token usage:
- **OpenAI:** Prompt tokens, Completion tokens, Total
- **Claude:** Input tokens, Output tokens

## Adding New Providers

To add a new provider:

1. Create a new directory in `internal/llm/` (e.g., `gemini/`)
2. Create `client.go` in that directory implementing the `Client` interface
3. Add the provider case in `internal/llm/factory.go`
4. Update config to include the new API key

Example:
```go
// internal/llm/gemini/client.go
package gemini

import "├── claude/
│   │   │   └── client.go        # Claude implementation
│   │   └── ollama/
│   │       └── client.go        # Ollama (local)
type Client struct {
    client *gemini.Client
}

func NewClient(apiKey string) *Client {
    return &Client{
        client: gemini.NewClient(apiKey),
    }
}
- `github.com/ollama/ollama/api` - Ollama SDK (for local LLMs)

func (c *Client) Ask(contextText, question string) (string, error) {
    // Implementation
}
```

Then in `factory.go`:
```go
import "gibhub.com/LLMRAG/internal/llm/gemini"

case "gemini":
    return gemini.NewClient(geminiKey), nil
```

## Project Structure

```
LlmRag/
├── cmd/
│   └── app/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration
│   ├── embedding/
│   │   └── embedder.go          # OpenAI embeddings
│   ├── ingest/
│   │   ├── chunker.go           # Text chunking
│   │   └── loader.go            # Document loading
│   ├── llm/
│   │   ├── interface.go         # LLM interface
│   │   ├── factory.go           # Client factory
│   │   ├── openai/
│   │   │   └── client.go        # OpenAI implementation
│   │   └── claude/
│   │       └── client.go        # Claude implementation
│   └── vectorstore/
│       ├── store.go             # Vector storage
│       └── similarity.go        # Similarity computation
├── go.mod
└── README.md
```

## Dependencies

- `github.com/sashabaranov/go-openai` - OpenAI SDK
- `github.com/liushuangls/go-anthropic/v2` - Claude SDK

## License

MIT
