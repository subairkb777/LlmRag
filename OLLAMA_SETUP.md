# Ollama Setup Guide

## What is Ollama?

Ollama is a tool that lets you run large language models locally on your machine. No API keys, no internet required after setup, complete privacy, and no costs!

## Installation

### macOS
```bash
brew install ollama
brew services start ollama
```

### Linux
```bash
curl -fsSL https://ollama.com/install.sh | sh
ollama serve &
```

### Windows
Download from [ollama.com/download](https://ollama.com/download)

## Available Models

### For RAG (Text Generation)
- **llama3.2** (3B) - Fast, efficient, good for most tasks
- **llama3.1** (8B) - More capable, still fast
- **mistral** (7B) - Excellent alternative
- **gemma2** (9B) - Google's model
- **qwen2.5** (7B) - Strong multilingual support

### For Embeddings
- **nomic-embed-text** - 768 dimensions, optimized for semantic search

## Quick Start

### 1. Pull Models
```bash
# Pull a text generation model
ollama pull llama3.2

# Pull the embedding model
ollama pull nomic-embed-text
```

### 2. Test Ollama
```bash
# Interactive chat
ollama run llama3.2
>>> Hello!
>>> /bye

# Single question
ollama run llama3.2 "What is Golang?"
```

### 3. Configure Your App
Edit `internal/config/config.go`:
```go
Provider:       "ollama",
OllamaEndpoint: "http://localhost:11434",
OllamaModel:    "llama3.2",
```

### 4. Run Your RAG App
```bash
go run cmd/app/main.go
```

## Model Comparison

| Model | Size | Speed | Quality | Best For |
|-------|------|-------|---------|----------|
| llama3.2 | 3B | ⚡⚡⚡ | ⭐⭐⭐ | General use, fast responses |
| llama3.1 | 8B | ⚡⚡ | ⭐⭐⭐⭐ | Better reasoning, still fast |
| mistral | 7B | ⚡⚡ | ⭐⭐⭐⭐ | Balanced performance |
| gemma2 | 9B | ⚡ | ⭐⭐⭐⭐⭐ | High quality, slower |

## Performance Tips

1. **Model Selection**: Start with `llama3.2`, upgrade if needed
2. **Hardware**: 
   - 3B models: 8GB RAM minimum
   - 7-8B models: 16GB RAM recommended
   - GPU: Significantly faster (NVIDIA/AMD/Metal)
3. **Concurrency**: Ollama handles one request at a time per model

## Useful Commands

```bash
# List downloaded models
ollama list

# Remove a model
ollama rm llama3.2

# Update a model
ollama pull llama3.2

# Check Ollama status
curl http://localhost:11434/api/tags

# Stop Ollama service (macOS)
brew services stop ollama
```

## Troubleshooting

### Ollama won't start
```bash
# Check if already running
ps aux | grep ollama

# Kill existing process
pkill ollama

# Restart
brew services restart ollama
```

### Model not found
```bash
# Make sure model is pulled
ollama pull llama3.2

# List available models
ollama list
```

### Out of memory
- Use a smaller model (llama3.2 instead of llama3.1)
- Close other applications
- Check available RAM: `top` or Activity Monitor

## Advanced Configuration

### Custom Model Settings
You can create a Modelfile for custom configurations:

```modelfile
FROM llama3.2

PARAMETER temperature 0.7
PARAMETER top_p 0.9
PARAMETER top_k 40
```

Save as `Modelfile` and run:
```bash
ollama create my-custom-model -f ./Modelfile
```

Then use `my-custom-model` in your config.

## Privacy & Costs

✅ **Runs completely offline** (after model download)
✅ **No API costs** - unlimited usage
✅ **Private** - data never leaves your machine
✅ **Open source** models

## Resources

- Ollama Website: [ollama.com](https://ollama.com)
- Model Library: [ollama.com/library](https://ollama.com/library)
- GitHub: [github.com/ollama/ollama](https://github.com/ollama/ollama)
