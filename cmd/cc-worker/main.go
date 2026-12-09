package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/go-commoncompute/commoncompute/pkg/core"
	"github.com/go-commoncompute/commoncompute/pkg/worker"
)

func main() {
	if len(os.Args) < 2 {
		printWorkerUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "init":
		id, err := core.GenerateIdentity()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error generating identity: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Generated worker identity:\nnode_id: %s\n", id.NodeID)

	case "start":
		fs := flag.NewFlagSet("start", flag.ExitOnError)
		backend := fs.String("backend", "http://127.0.0.1:11434", "Local Ollama base URL")
		model := fs.String("model", "qwen3.8:27b", "Model name to test/advertise")
		priceIn := fs.Float64("price-in", 0.15, "Input price per 1M tokens in USD")
		priceOut := fs.Float64("price-out", 0.45, "Output price per 1M tokens in USD")
		prompt := fs.String("prompt", "Reply with OK and a one-sentence status check.", "Smoke-test prompt")
		_ = fs.Parse(os.Args[2:])

		id, err := core.GenerateIdentity()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error generating identity: %v\n", err)
			os.Exit(1)
		}

		w := worker.NewOllamaWorker(*backend, id, *priceIn, *priceOut)
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()

		msg, receipt, err := w.ExecuteChat(ctx, "job-smoke-001", "local-smoke-client", core.ChatCompletionRequest{
			Model: *model,
			Messages: []core.ChatMessage{
				{Role: "user", Content: *prompt},
			},
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "worker execution failed: %v\n", err)
			os.Exit(1)
		}

		valid, err := receipt.VerifyWorkerSignature()
		if err != nil || !valid {
			fmt.Fprintf(os.Stderr, "receipt signature verification failed: valid=%v err=%v\n", valid, err)
			os.Exit(1)
		}

		out := struct {
			WorkerNodeID string            `json:"worker_node_id"`
			AssistantMsg core.ChatMessage  `json:"assistant_message"`
			Receipt      *core.JobReceipt  `json:"receipt"`
		}{
			WorkerNodeID: id.NodeID,
			AssistantMsg: *msg,
			Receipt:      receipt,
		}

		enc, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "marshal output: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(enc))

	default:
		printWorkerUsage()
		os.Exit(1)
	}
}

func printWorkerUsage() {
	fmt.Println("Usage:")
	fmt.Println("  cc-worker init")
	fmt.Println("  cc-worker start [--backend http://127.0.0.1:11434] [--model qwen3.8:27b] [--price-in 0.15] [--price-out 0.45] [--prompt \"...\"]")
}