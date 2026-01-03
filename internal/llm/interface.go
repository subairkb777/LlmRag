package llm

// Client is the interface that all LLM providers must implement
type Client interface {
	// Ask sends a question with context to the LLM and returns the answer
	Ask(contextText, question string) (string, error)
}
