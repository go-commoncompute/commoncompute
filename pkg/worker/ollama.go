package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/commoncompute/commoncompute/pkg/core"
)

type OllamaWorker struct {
	BaseURL      string
	Identity     *core.NodeIdentity
	PriceInPer1M float64
	PriceOutPer1M float64
	HTTPClient   *http.Client
}

type ollamaChatRequest struct {
	Model    string             `json:"model"`
	Messages []core.ChatMessage `json:"messages"`
	Stream   bool               `json:"stream"`
}

type ollamaChatResponse struct {
	Message         core.ChatMessage `json:"message"`
	PromptEvalCount int              `json:"prompt_eval_count"`
	EvalCount       int              `json:"eval_count"`
}

func NewOllamaWorker(baseURL string, id *core.NodeIdentity, priceIn, priceOut float64) *OllamaWorker {
	return &OllamaWorker{
		BaseURL:       baseURL,
		Identity:      id,
		PriceInPer1M:  priceIn,
		PriceOutPer1M: priceOut,
		HTTPClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (w *OllamaWorker) ExecuteChat(ctx context.Context, jobID, clientID string, req core.ChatCompletionRequest) (*core.ChatMessage, *core.JobReceipt, error) {
	payload, err := json.Marshal(ollamaChatRequest{
		Model:    req.Model,
		Messages: req.Messages,
		Stream:   false,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("marshal ollama request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, w.BaseURL+"/api/chat", bytes.NewReader(payload))
	if err != nil {
		return nil, nil, fmt.Errorf("create http request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := w.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, nil, fmt.Errorf("call ollama backend: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}

	var out ollamaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, nil, fmt.Errorf("decode ollama response: %w", err)
	}

	cost := core.CalculateCostUSD(out.PromptEvalCount, out.EvalCount, w.PriceInPer1M, w.PriceOutPer1M)
	receipt := &core.JobReceipt{
		JobID:    jobID,
		WorkerID: w.Identity.NodeID,
		ClientID: clientID,
		Status:   "SUCCESS",
		Usage: core.UsageMetrics{
			PromptTokens:     out.PromptEvalCount,
			CompletionTokens: out.EvalCount,
			TotalTokens:      out.PromptEvalCount + out.EvalCount,
		},
		ComputedCostUSD: cost,
	}

	if err := receipt.SignByWorker(w.Identity.PrivateKey); err != nil {
		return nil, nil, fmt.Errorf("sign receipt: %w", err)
	}

	return &out.Message, receipt, nil
}