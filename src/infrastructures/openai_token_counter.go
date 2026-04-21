package infrastructures

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	defaultOpenAIInputTokenURL = "https://api.openai.com/v1/responses/input_tokens"
	defaultOpenAIChatModel     = "gpt-4o-mini"
)

type OpenAITokenCounter struct {
	apiKey     string
	model      string
	endpoint   string
	httpClient *http.Client
}

func NewOpenAITokenCounter(apiKey, model, endpoint string, httpClient *http.Client) *OpenAITokenCounter {
	if strings.TrimSpace(model) == "" {
		model = defaultOpenAIChatModel
	}
	if strings.TrimSpace(endpoint) == "" {
		endpoint = defaultOpenAIInputTokenURL
	}
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return &OpenAITokenCounter{
		apiKey:     strings.TrimSpace(apiKey),
		model:      model,
		endpoint:   endpoint,
		httpClient: httpClient,
	}
}

func (c *OpenAITokenCounter) CountInputTokens(ctx context.Context, text string) (int, error) {
	if c == nil || c.apiKey == "" {
		return 0, fmt.Errorf("openai token counter: missing api key")
	}

	body := map[string]interface{}{
		"model": c.model,
		"input": text,
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return 0, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(raw))
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("openai token api: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	var out struct {
		InputTokens int `json:"input_tokens"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, fmt.Errorf("decode response: %w", err)
	}
	return out.InputTokens, nil
}
