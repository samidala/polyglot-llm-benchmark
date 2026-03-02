package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type GenerateRequest struct {
	Prompt      string  `json:"prompt"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
}

type Metrics struct {
	TTFTMs           float64 `json:"ttft_ms"`
	TotalLatencyMs   float64 `json:"total_latency_ms"`
	TokensPerSecond  float64 `json:"tokens_per_second"`
	InputTokens      int     `json:"input_tokens"`
	OutputTokens     int     `json:"output_tokens"`
	RetryCount       int     `json:"retry_count"`
}

type GenerateResponse struct {
	ValidatedOutput  map[string]interface{} `json:"validated_output"`
	RawOutput        string                 `json:"raw_output"`
	ValidationPassed bool                   `json:"validation_passed"`
	Metrics          Metrics                `json:"metrics"`
	Error            string                 `json:"error,omitempty"`
}

type PythonClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewPythonClient(baseURL string) *PythonClient {
	return &PythonClient{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (c *PythonClient) Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error) {
	url := fmt.Sprintf("%s/generate", c.BaseURL)
	
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var genResp GenerateResponse
	if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusUnprocessableEntity {
		return &genResp, fmt.Errorf("python service returned status %d", resp.StatusCode)
	}

	return &genResp, nil
}
