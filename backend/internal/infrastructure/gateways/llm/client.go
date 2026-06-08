package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	domainai "cloudpsi-backend/internal/domain/aiquery"
)

const (
	protocolResponse  = "response"
	protocolChat      = "chat"
	protocolAnthropic = "anthropic"

	defaultHTTPTimeout = 20 * time.Second
)

var errClientNotConfigured = errors.New("LLM_NOT_CONFIGURED")

type Config struct {
	Provider string
	Endpoint string
	Model    string
	APIKey   string
}

type Client struct {
	protocol   string
	baseURL    string
	model      string
	apiKey     string
	httpClient *http.Client
}

func NewClient(cfg Config, httpClient *http.Client) (domainai.LLMClient, error) {
	if strings.TrimSpace(cfg.Endpoint) == "" || strings.TrimSpace(cfg.Model) == "" {
		return nil, errClientNotConfigured
	}
	if httpClient == nil {
		httpClient = defaultHTTPClient()
	}
	return &Client{
		protocol:   normalizeProtocol(cfg.Provider),
		baseURL:    domainai.NormalizeEndpointBaseURL(cfg.Provider, cfg.Endpoint),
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

type responsesRequest struct {
	Model        string `json:"model"`
	Instructions string `json:"instructions"`
	Input        string `json:"input"`
}

type responsesResponse struct {
	OutputText string `json:"output_text"`
	Output     []struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
}

type anthropicRequest struct {
	Model     string        `json:"model"`
	MaxTokens int           `json:"max_tokens"`
	System    string        `json:"system"`
	Messages  []chatMessage `json:"messages"`
}

type anthropicResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

func (c *Client) GenerateSQL(ctx context.Context, question string, schemaHint string) (string, error) {
	if c == nil {
		return "", errClientNotConfigured
	}
	systemPrompt := "You generate exactly one SQL SELECT statement for a single-table business analytics query. " +
		"Never output markdown, comments, or explanations. Never output non-SELECT SQL."
	userPrompt := fmt.Sprintf("Schema hint:\n%s\n\nQuestion:\n%s", strings.TrimSpace(schemaHint), strings.TrimSpace(question))

	switch c.protocol {
	case protocolResponse:
		return c.generateWithResponses(ctx, systemPrompt, userPrompt)
	case protocolAnthropic:
		return c.generateWithAnthropic(ctx, systemPrompt, userPrompt)
	default:
		return c.generateWithChat(ctx, systemPrompt, userPrompt)
	}
}

func (c *Client) generateWithChat(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	payload := chatRequest{
		Model: c.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
	}
	var decoded chatResponse
	if err := c.postJSON(ctx, "/chat/completions", payload, &decoded); err != nil {
		return "", err
	}
	if len(decoded.Choices) == 0 {
		return "", errors.New("empty llm response")
	}
	sql := strings.TrimSpace(decoded.Choices[0].Message.Content)
	if sql == "" {
		sql = strings.TrimSpace(decoded.Choices[0].Text)
	}
	if sql == "" {
		return "", errors.New("empty llm response")
	}
	return sql, nil
}

func (c *Client) generateWithResponses(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	payload := responsesRequest{
		Model:        c.model,
		Instructions: systemPrompt,
		Input:        userPrompt,
	}
	var decoded responsesResponse
	if err := c.postJSON(ctx, "/responses", payload, &decoded); err != nil {
		return "", err
	}
	if text := strings.TrimSpace(decoded.OutputText); text != "" {
		return text, nil
	}
	for _, output := range decoded.Output {
		for _, content := range output.Content {
			if text := strings.TrimSpace(content.Text); text != "" {
				return text, nil
			}
		}
	}
	return "", errors.New("empty llm response")
}

func (c *Client) generateWithAnthropic(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	payload := anthropicRequest{
		Model:     c.model,
		MaxTokens: 1024,
		System:    systemPrompt,
		Messages:  []chatMessage{{Role: "user", Content: userPrompt}},
	}
	var decoded anthropicResponse
	if err := c.postJSON(ctx, "/messages", payload, &decoded); err != nil {
		return "", err
	}
	for _, content := range decoded.Content {
		if text := strings.TrimSpace(content.Text); text != "" {
			return text, nil
		}
	}
	return "", errors.New("empty llm response")
}

func (c *Client) postJSON(ctx context.Context, suffix string, payload any, target any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL(c.baseURL, suffix), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	setAuthHeaders(req, c.protocol, c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("llm request failed: %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return err
	}
	return nil
}

func ListModels(ctx context.Context, cfg Config, httpClient *http.Client) ([]string, error) {
	protocol := normalizeProtocol(cfg.Provider)
	baseURL := domainai.NormalizeEndpointBaseURL(protocol, cfg.Endpoint)
	if baseURL == "" {
		return nil, errClientNotConfigured
	}
	if httpClient == nil {
		httpClient = defaultHTTPClient()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpointURL(baseURL, "/models"), nil)
	if err != nil {
		return nil, err
	}
	setAuthHeaders(req, protocol, strings.TrimSpace(cfg.APIKey))

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("llm model request failed: %s", resp.Status)
	}
	var decoded struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			ID string `json:"id"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	models := make([]string, 0, len(decoded.Data)+len(decoded.Models))
	for _, item := range decoded.Data {
		addModelID(item.ID, seen, &models)
	}
	for _, item := range decoded.Models {
		addModelID(item.ID, seen, &models)
	}
	sort.Strings(models)
	return models, nil
}

func defaultHTTPClient() *http.Client {
	return &http.Client{Timeout: defaultHTTPTimeout}
}

func addModelID(id string, seen map[string]struct{}, models *[]string) {
	id = strings.TrimSpace(id)
	if id == "" {
		return
	}
	if _, ok := seen[id]; ok {
		return
	}
	seen[id] = struct{}{}
	*models = append(*models, id)
}

func normalizeProtocol(protocol string) string {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case protocolResponse, "responses":
		return protocolResponse
	case protocolAnthropic, "claude":
		return protocolAnthropic
	default:
		return protocolChat
	}
}

func endpointURL(baseURL, suffix string) string {
	cleanBase := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if cleanBase == "" {
		return suffix
	}
	if strings.HasSuffix(cleanBase, suffix) {
		return cleanBase
	}
	return cleanBase + suffix
}

func setAuthHeaders(req *http.Request, protocol, apiKey string) {
	if req == nil {
		return
	}
	if protocol == protocolAnthropic {
		req.Header.Set("anthropic-version", "2023-06-01")
		if apiKey != "" {
			req.Header.Set("x-api-key", apiKey)
		}
		return
	}
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
}
