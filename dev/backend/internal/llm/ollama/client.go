package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ai-knowledge-hub/internal/llm"
)

const maxResponseSize = 4 << 20

type Client struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

func New(baseURL, model string, httpClient *http.Client) (*Client, error) {
	parsedURL, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return nil, errors.New("invalid Ollama URL")
	}
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("Ollama model cannot be empty")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 90 * time.Second}
	}

	return &Client{
		baseURL:    strings.TrimRight(parsedURL.String(), "/"),
		model:      strings.TrimSpace(model),
		httpClient: httpClient,
	}, nil
}

func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
	if strings.TrimSpace(prompt) == "" {
		return "", llm.ErrEmptyPrompt
	}

	request := struct {
		Model  string `json:"model"`
		Prompt string `json:"prompt"`
		Stream bool   `json:"stream"`
	}{
		Model:  c.model,
		Prompt: prompt,
		Stream: false,
	}

	var result struct {
		Response string `json:"response"`
	}
	if err := c.postJSON(ctx, "/api/generate", request, &result); err != nil {
		return "", fmt.Errorf("generate with Ollama: %w", err)
	}
	if strings.TrimSpace(result.Response) == "" {
		return "", errors.New("Ollama returned an empty response")
	}

	return result.Response, nil
}

func (c *Client) Embed(ctx context.Context, inputs []string) ([][]float32, error) {
	if len(inputs) == 0 {
		return nil, errors.New("embedding inputs cannot be empty")
	}
	for _, input := range inputs {
		if strings.TrimSpace(input) == "" {
			return nil, errors.New("embedding input cannot be empty")
		}
	}

	request := struct {
		Model    string   `json:"model"`
		Input    []string `json:"input"`
		Truncate bool     `json:"truncate"`
	}{
		Model:    c.model,
		Input:    inputs,
		Truncate: false,
	}
	var result struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := c.postJSON(ctx, "/api/embed", request, &result); err != nil {
		return nil, fmt.Errorf("embed with Ollama: %w", err)
	}
	if len(result.Embeddings) != len(inputs) {
		return nil, fmt.Errorf("Ollama returned %d embeddings for %d inputs", len(result.Embeddings), len(inputs))
	}
	dimensions := len(result.Embeddings[0])
	if dimensions == 0 {
		return nil, errors.New("Ollama returned an empty embedding")
	}
	for _, embedding := range result.Embeddings[1:] {
		if len(embedding) != dimensions {
			return nil, errors.New("Ollama returned inconsistent embedding dimensions")
		}
	}
	return result.Embeddings, nil
}

func (c *Client) postJSON(ctx context.Context, path string, input, output any) error {
	payload, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if len(body) > maxResponseSize {
		return errors.New("Ollama response exceeds size limit")
	}
	if response.StatusCode != http.StatusOK {
		var failure struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &failure)
		if failure.Error == "" {
			failure.Error = http.StatusText(response.StatusCode)
		}
		return fmt.Errorf("Ollama returned status %d: %s", response.StatusCode, failure.Error)
	}
	if err := json.Unmarshal(body, output); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
