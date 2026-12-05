package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatClient struct {
	baseURL      string
	apiKey       string
	http         *http.Client
	maxTokens    int
	extraHeaders map[string]string
}

type Response struct {
	Content      string
	FinishReason string
}

type wireMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type request struct {
	Model       string        `json:"model"`
	Messages    []wireMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
}

type response struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func NewChatClient() *ChatClient {
	return NewChatClientAt(os.Getenv("LLM_BASE_URL"), os.Getenv("OPENAI_API_KEY"))
}

func NewChatClientAt(baseURL, apiKey string) *ChatClient {
	return &ChatClient{
		baseURL:      strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:       strings.TrimSpace(apiKey),
		http:         &http.Client{Timeout: 300 * time.Second},
		maxTokens:    4096,
		extraHeaders: parseExtraHeaders(os.Getenv("LLM_EXTRA_HEADERS")),
	}
}

func (c *ChatClient) Configured() bool { return c.baseURL != "" && c.apiKey != "" }

func (c *ChatClient) SetMaxTokens(n int) {
	if n > 0 {
		c.maxTokens = n
	}
}

func (c *ChatClient) Chat(ctx context.Context, model string, messages []Message, temperature float64) (*Response, error) {
	if c == nil || !c.Configured() {
		return nil, fmt.Errorf("llm: нужны LLM_BASE_URL и OPENAI_API_KEY")
	}
	model = strings.TrimSpace(model)
	if model == "" {
		return nil, fmt.Errorf("llm: пустая модель")
	}
	if len(messages) == 0 {
		return nil, fmt.Errorf("llm: пустая история сообщений")
	}

	body := request{Model: model, Temperature: temperature, MaxTokens: c.maxTokens}
	for _, m := range messages {
		body.Messages = append(body.Messages, wireMessage{Role: m.Role, Content: m.Content})
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	for k, v := range c.extraHeaders {
		req.Header.Set(k, v)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("llm: %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}

	var out response
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("llm: разбор ответа: %w", err)
	}
	if out.Error != nil && out.Error.Message != "" {
		return nil, fmt.Errorf("llm: %s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return nil, fmt.Errorf("llm: пустой ответ")
	}
	content := strings.TrimSpace(out.Choices[0].Message.Content)
	if content == "" {
		return nil, fmt.Errorf("llm: пустой content (finish_reason=%s)", out.Choices[0].FinishReason)
	}
	return &Response{Content: content, FinishReason: out.Choices[0].FinishReason}, nil
}

func parseExtraHeaders(raw string) map[string]string {
	headers := map[string]string{}
	for _, pair := range strings.FieldsFunc(raw, func(r rune) bool { return r == ';' || r == '\n' }) {
		name, value, ok := strings.Cut(pair, ":")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			continue
		}
		headers[name] = strings.TrimSpace(value)
	}
	return headers
}
