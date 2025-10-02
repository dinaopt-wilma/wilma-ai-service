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

type GeminiProvider struct {
	APIKey string
	Model  string
	client *http.Client
}

// NewGeminiProvider creates a new Gemini provider.
func NewGeminiProvider(apiKey, model string) *GeminiProvider {
	if model == "" {
		model = "gemini-pro"
	}
	return &GeminiProvider{
		APIKey: apiKey,
		Model:  model,
		client: &http.Client{},
	}
}

// normalizeRole maps internal roles to Gemini's expected roles.
func normalizeRole(role string) string {
	switch role {
	case "assistant":
		return "model"
	case "user":
		return "user"
	default:
		return "user" // fallback
	}
}

// Generate sends messages to Gemini and returns the response.
func (p *GeminiProvider) Generate(ctx context.Context, messages []service.Message) (string, error) {
	url := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s",
		p.Model,
		p.APIKey,
	)

	// Convert []Message into Gemini API "contents"
	contents := []map[string]interface{}{}
	for _, msg := range messages {
		contents = append(contents, map[string]interface{}{
			"role": normalizeRole(msg.Role),
			"parts": []map[string]string{
				{"text": msg.Content},
			},
		})
	}

	reqBody := map[string]interface{}{
		"contents": contents,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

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

	var result struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Candidates) == 0 || len(result.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no candidates in response")
	}

	return result.Candidates[0].Content.Parts[0].Text, nil
}
