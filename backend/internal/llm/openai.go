package llm

import (
	"context"
	"strings"
	"time"
)

type ChatMessage struct {
	Role    string
	Content string
}

type StreamRequest struct {
	SystemPrompt string
	Messages     []ChatMessage
}

type OpenAIClient struct {
	apiKey  string
	baseURL string
	model   string
}

func NewOpenAIClient(apiKey, baseURL, model string) *OpenAIClient {
	return &OpenAIClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		model:   model,
	}
}

const loremResponse = "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur."

func (c *OpenAIClient) StreamCompletion(ctx context.Context, _ StreamRequest, onDelta func(delta string) error) (string, error) {
	words := strings.Fields(loremResponse)
	var full strings.Builder

	for i, w := range words {
		select {
		case <-ctx.Done():
			return full.String(), ctx.Err()
		case <-time.After(35 * time.Millisecond):
		}

		chunk := w
		if i > 0 {
			chunk = " " + w
		}

		full.WriteString(chunk)
		if err := onDelta(chunk); err != nil {
			return full.String(), err
		}
	}

	return full.String(), nil
}
