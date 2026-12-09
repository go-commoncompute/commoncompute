package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-commoncompute/commoncompute/pkg/core"
)

func main() {
	listenAddr := flag.String("listen", "127.0.0.1:8787", "Local proxy listen address")
	flag.Parse()

	id, err := core.GenerateIdentity()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error generating client identity: %v\n", err)
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":    "stub_ready",
			"client_id": id.NodeID,
			"milestone": "M3 pending (libp2p router not yet attached)",
		})
	})

	srv := &http.Server{
		Addr:              *listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		fmt.Printf("cc-client stub listening on http://%s (client_id=%s)\n", *listenAddr, id.NodeID)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "proxy server error: %v\n", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	fmt.Println("\ncc-client stopped.")
}