package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ErayOnder/chat-core/internal/models"
)

type LLMClient interface {
	Generate(prompt string, model string) (string, error)
}

type llmClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewLLMClient(baseURL string) LLMClient {
	return &llmClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

func (c *llmClient) Generate(prompt string, model string) (string, error) {
	reqBody := models.GenerateMessageRequest{
		Prompt: prompt,
		Model:  model,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/chat/generate", c.baseURL)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to call LLM service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("LLM service returned status %d: %s", resp.StatusCode, string(body))
	}

	var llmResponse models.GenerateMessageResponse
	if err := json.NewDecoder(resp.Body).Decode(&llmResponse); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return llmResponse.Response, nil
}
