package chat

import (
	"net/http"
	"time"
)

// OllamaClient is a client for the Ollama API.
type OllamaClient struct {
	http *http.Client
}

// NewOllamaClient creates a new OllamaClient.
func NewOllamaClient() *OllamaClient {
	return &OllamaClient{
		http: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// Generate sends a request to the Ollama generate endpoint.
// Streaming is currently not supported.
func (c *OllamaClient) Generate(prompt string) (string, error) {
	// TODO: Implement the actual request to the Ollama API
	return "This is a response from Ollama.", nil
}
