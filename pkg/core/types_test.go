package core

import "testing"

func TestIdentityAndReceiptSignature(t *testing.T) {
	id, err := GenerateIdentity()
	if err != nil {
		t.Fatalf("GenerateIdentity failed: %v", err)
	}

	receipt := &JobReceipt{
		JobID:           "job-001",
		WorkerID:        id.NodeID,
		ClientID:        "client-abc",
		Status:          "SUCCESS",
		Usage:           UsageMetrics{PromptTokens: 100, CompletionTokens: 200, TotalTokens: 300},
		ComputedCostUSD: CalculateCostUSD(100, 200, 0.15, 0.45),
	}

	if err := receipt.SignByWorker(id.PrivateKey); err != nil {
		t.Fatalf("SignByWorker failed: %v", err)
	}

	ok, err := receipt.VerifyWorkerSignature()
	if err != nil || !ok {
		t.Fatalf("VerifyWorkerSignature failed: ok=%v err=%v", ok, err)
	}

	// Tampering with cost should invalidate signature
	receipt.ComputedCostUSD = 999.99
	ok, _ = receipt.VerifyWorkerSignature()
	if ok {
		t.Fatal("expected tampered receipt signature to fail verification")
	}
}