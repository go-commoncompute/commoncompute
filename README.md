# CommonCompute

**Decentralized peer-to-peer AI inference and batch-compute router.**  
Turn idle local GPU and unified-memory workstations into verifiable, OpenAI-compatible inference nodes—without centralized cloud lock-in or mandatory blockchain tokens.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Language: Go](https://img.shields.io/badge/Language-Go%201.23+-00ADD8.svg)](https://go.dev/)
[![Protocol: libp2p](https://img.shields.io/badge/Network-go--libp2p-orange.svg)](https://libp2p.io/)

---

## What It Does

CommonCompute connects **Requesters** (developers, SMEs, and autonomous AI agents) directly to **Providers** (node operators running Ollama, vLLM, llama.cpp, or SGLang) over an encrypted peer-to-peer network.

- **Drop-In OpenAI API:** Run a local proxy (`http://127.0.0.1:8787/v1`) that works out of the box with existing agents, Open WebUI, LangChain, and Python/Node SDKs.
- **Single-Binary Node:** Written in Go (`go-libp2p`) for low memory overhead (~25 MB idle RAM) and zero-dependency deployment across Linux, macOS, and Windows.
- **Verifiable Metering:** Every inference request generates a cryptographically signed `JobReceipt` tracking exact prompt/completion tokens, latency, and cost.
- **Practical Privacy:** Ephemeral zero-retention execution on worker nodes, plus client-side document chunking across multiple independent peers for batch workloads.
- **Flexible Settlement:** Pluggable escrow supporting fiat (Stripe Connect) or optional USDC/ledger settlement—no speculative token staking required.

---

## Architecture

```text
+-------------------+       Local HTTP        +-----------------------+
| Your App / Agent  | ----------------------> | CommonCompute Client  |
| (OpenAI SDK)      |  (/v1/chat/completions) | (Local Proxy + Router)|
+-------------------+                         +-----------+-----------+
                                                          |
                                   1. Capability Gossip   | 2. Encrypted Noise
                                      (libp2p PubSub)     |    Stream + Receipt
                                                          v
+-------------------+       Local HTTP        +-----------------------+
| Ollama / vLLM /   | <---------------------- | CommonCompute Worker  |
| llama.cpp Backend |                         | (Daemon + Meter)      |
+-------------------+                         +-----------------------+
```

---

## Repository Structure

```text
commoncompute/
├── README.md        # Project overview and quickstart
├── VISION.md        # Long-term architectural thesis and multi-phase roadmap
├── SPEC.md          # v1 technical & wire-protocol specification (source of truth)
├── cmd/             # CLI entrypoints (cc-client, cc-worker)
└── pkg/
    ├── core/        # Ed25519 identity, canonical JSON signing, JobReceipt schemas
    ├── net/         # go-libp2p discovery (mDNS + Kademlia DHT) and GossipSub
    ├── proxy/       # OpenAI-compatible HTTP server, peer scoring, batch chunker
    ├── worker/      # Local backend adapter (Ollama/vLLM) and RAM-only buffer guard
    └── ledger/      # Escrow state machine and settlement adapters
```

---

## Quickstart (Target CLI UX)

> **Note:** CommonCompute is currently in **v1-rc1 implementation**. See [`SPEC.md`](SPEC.md) for active milestones.

### 1. Run a Worker Node (Monetize Idle Hardware)
```bash
# Initialize Ed25519 node identity
cc-worker init

# Connect to local Ollama instance and advertise available models
cc-worker start --backend [http://127.0.0.1:11434](http://127.0.0.1:11434) --price-in 0.15 --price-out 0.45
```

### 2. Run a Client Proxy (Consume Decentralized Inference)
```bash
# Start local OpenAI-compatible proxy on port 8787
cc-client start --listen 127.0.0.1:8787

# Send a standard OpenAI request
curl [http://127.0.0.1:8787/v1/chat/completions](http://127.0.0.1:8787/v1/chat/completions) \
  -H "Content-Type: application/json" \
  -d '{
    "model": "qwen3.8:27b",
    "messages": [{"role": "user", "content": "Summarize this invoice."}]
  }'
```

---

## Contributing (Humans & AI Coding Agents)

We welcome both human engineers and AI-assisted pull requests. Before writing code:

1. Read [`SPEC.md`](SPEC.md) — it defines exact schemas, wire formats, and acceptance tests.
2. Pick an open milestone from Section 7 of `SPEC.md` (starting with **Milestone 1: `pkg/core` & `pkg/worker`**).
3. Ensure all PRs include unit tests (`go test ./...`) and adhere to canonical JSON signing rules.

---

## License

MIT License. See [`LICENSE`](LICENSE) for details.