package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	domainai "cloudpsi-backend/internal/domain/aiquery"
)

var errClientNotConfigured = errors.New("LLM_NOT_CONFIGURED")

type Config struct {
	Provider string
	Endpoint string
	Model    string
	APIKey   string
}

type Client struct {
	endpoint   string
	model      string
	apiKey     string
	httpClient *http.Client
}

func NewClient(cfg Config, httpClient *http.Client) (domainai.LLMClient, error) {
	if strings.TrimSpace(cfg.Endpoint) == "" || strings.TrimSpace(cfg.Model) == "" || strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errClientNotConfigured
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		endpoint:   strings.TrimSpace(cfg.Endpoint),
		model:      strings.TrimSpace(cfg.Model),
		apiKey:     strings.TrimSpace(cfg.APIKey),
		httpClient: httpClient,
	}, nil
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
		Text    string      `json:"text"`
	} `json:"choices"`
}

func (c *Client) GenerateSQL(ctx context.Context, question string, schemaHint string) (string, error) {
	if c == nil {
		return "", errClientNotConfigured
	}
	payload := chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{
				Role: "system",
				Content: "You generate exactly one SQL SELECT statement for a single-table business analytics query. " +
					"Never output markdown, comments, or explanations. Never output non-SELECT SQL.",
			},
			{
				Role:    "user",
				Content: fmt.Sprintf("Schema hint:\n%s\n\nQuestion:\n%s", strings.TrimSpace(schemaHint), strings.TrimSpace(question)),
			},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("llm request failed: %s", resp.Status)
	}

	var decoded chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", err
	}
	if len(decoded.Choices) == 0 {
		return "", errors.New("empty llm response")
	}
	sql := strings.TrimSpace(decoded.Choices[0].Message.Content)
	if sql == "" {
		sql = strings.TrimSpace(decoded.Choices[0].Text)
	}
	return sql, nil
}
