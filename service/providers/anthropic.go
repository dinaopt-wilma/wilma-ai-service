package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"gitlab.w-hs.de/softwaretechnik/esg-reporting/ai-service/service"
	"io"
	"net/http"
)

type AnthropicProvider struct {
	APIKey string
	Model  string
	client *http.Client
}

// NewAnthropicProvider creates a new Anthropic Claude provider.
func NewAnthropicProvider(apiKey, model string) *AnthropicProvider {
	if model == "" {
		model = "claude-3-5-sonnet-20241022"
	}
	return &AnthropicProvider{
		APIKey: apiKey,
		Model:  model,
		client: &http.Client{},
	}
}

// Generate sends messages to Anthropic Claude and returns the response.
func (p *AnthropicProvider) Generate(ctx context.Context, messages []service.Message) (string, error) {
	reqBody := map[string]interface{}{
		"model":      p.Model,
		"messages":   messages,
		"max_tokens": 4096,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Claude’s response schema: "content": [{"type": "text", "text": "..."}]
	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Content) == 0 || result.Content[0].Text == "" {
		return "", fmt.Errorf("no content in response")
	}

	return result.Content[0].Text, nil
}
