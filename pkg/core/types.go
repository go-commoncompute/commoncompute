package core

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

type NodeIdentity struct {
	NodeID     string             `json:"node_id"`
	PrivateKey ed25519.PrivateKey `json:"-"`
	PublicKey  ed25519.PublicKey  `json:"-"`
}

func GenerateIdentity() (*NodeIdentity, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate ed25519 key: %w", err)
	}
	return &NodeIdentity{
		NodeID:     hex.EncodeToString(pub),
		PrivateKey: priv,
		PublicKey:  pub,
	}, nil
}

func SignPayload(priv ed25519.PrivateKey, v any) (string, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return "", errors.New("invalid ed25519 private key")
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("marshal payload: %w", err)
	}
	sig := ed25519.Sign(priv, raw)
	return hex.EncodeToString(sig), nil
}

func VerifyPayload(pubHex string, sigHex string, v any) (bool, error) {
	pubBytes, err := hex.DecodeString(pubHex)
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return false, errors.New("invalid public key hex")
	}
	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return false, errors.New("invalid signature hex")
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return false, fmt.Errorf("marshal payload: %w", err)
	}
	return ed25519.Verify(ed25519.PublicKey(pubBytes), raw, sigBytes), nil
}

type ModelCapability struct {
	ModelID             string  `json:"model_id"`
	ContextWindow       int     `json:"context_window"`
	PriceInputPer1MUSD  float64 `json:"price_input_per_1m_usd"`
	PriceOutputPer1MUSD float64 `json:"price_output_per_1m_usd"`
}

type CapabilityAd struct {
	NodeID      string            `json:"node_id"`
	TimestampMS int64             `json:"timestamp_ms"`
	TTLMS       int64             `json:"ttl_ms"`
	Models      []ModelCapability `json:"models"`
	Signature   string            `json:"signature,omitempty"`
}

func (ad *CapabilityAd) Sign(priv ed25519.PrivateKey) error {
	copyAd := *ad
	copyAd.Signature = ""
	sig, err := SignPayload(priv, copyAd)
	if err != nil {
		return err
	}
	ad.Signature = sig
	return nil
}

func (ad *CapabilityAd) Verify() (bool, error) {
	copyAd := *ad
	copyAd.Signature = ""
	return VerifyPayload(ad.NodeID, ad.Signature, copyAd)
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatCompletionRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
}

type UsageMetrics struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type JobReceipt struct {
	JobID                 string       `json:"job_id"`
	WorkerID              string       `json:"worker_id"`
	ClientID              string       `json:"client_id"`
	Status                string       `json:"status"`
	Usage                 UsageMetrics `json:"usage"`
	ComputedCostUSD       float64      `json:"computed_cost_usd"`
	WorkerSignature       string       `json:"worker_signature,omitempty"`
	ClientCountersignature string      `json:"client_countersignature,omitempty"`
}

func CalculateCostUSD(promptTokens, completionTokens int, priceInPer1M, priceOutPer1M float64) float64 {
	inCost := (float64(promptTokens) / 1_000_000.0) * priceInPer1M
	outCost := (float64(completionTokens) / 1_000_000.0) * priceOutPer1M
	return inCost + outCost
}

func (r *JobReceipt) SignByWorker(priv ed25519.PrivateKey) error {
	copyR := *r
	copyR.WorkerSignature = ""
	copyR.ClientCountersignature = ""
	sig, err := SignPayload(priv, copyR)
	if err != nil {
		return err
	}
	r.WorkerSignature = sig
	return nil
}

func (r *JobReceipt) VerifyWorkerSignature() (bool, error) {
	copyR := *r
	copyR.WorkerSignature = ""
	copyR.ClientCountersignature = ""
	return VerifyPayload(r.WorkerID, r.WorkerSignature, copyR)
}