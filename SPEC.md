# CommonCompute v1 Technical & Protocol Specification

- **Status:** Draft v1.0-rc1
- **Scope:** Decentralized Peer-to-Peer AI Inference & Batch Compute Network
- **Out of Scope for v1:** Physical labor dispatch, robotics, unencrypted sparse tensor fragmentation, on-chain token governance (see `VISION.md` for Phase 2+ roadmap).

---

## 1. System Overview

CommonCompute v1 is a decentralized peer-to-peer marketplace for **stateless AI inference and chunked batch processing**.

It connects two primary roles over a libp2p gossip and direct-stream network:
1. **Requesters (Clients):** Applications, CLI tools, or autonomous agents sending OpenAI-compatible HTTP requests (`POST /v1/chat/completions`, `POST /v1/embeddings`) to a local CommonCompute proxy.
2. **Providers (Worker Nodes):** Node operators running local inference engines (Ollama, vLLM, llama.cpp, SGLang) who advertise available models, hardware throughput, and per-token pricing.

### Design Goals
- **Drop-in Compatibility:** Local proxy exposes standard OpenAI REST endpoints (`http://127.0.0.1:8787/v1`).
- **Deterministic Metering:** Every job is metered by exact token counts, latency, and cryptographic receipts.
- **Sybil-Resistant Routing:** Nodes are identified by Ed25519 keypairs; routing prioritizes verified completion history and stake/bond or reputation score.
- **No Mandatory Blockchain:** Settlement supports a dual-rail escrow ledger (Stripe Connect fiat balance or lightweight signed IOU/stablecoin rail) abstracted behind a clean `SettlementProvider` interface.

---

## 2. Architecture & Components

```text
+-------------------+       Local HTTP        +-----------------------+
| Requester App /   | ----------------------> | CommonCompute Client  |
| AI Agent          |  (/v1/chat/completions) | (Local Proxy + Router)|
+-------------------+                         +-----------+-----------+
                                                          |
                                     1. Intent Gossip     | 2. Direct TLS/Noise
                                        (libp2p PubSub)   |    Stream + Receipt
                                                          v
+-------------------+       Local HTTP        +-----------------------+
| Ollama / vLLM /   | <---------------------- | CommonCompute Worker  |
| llama.cpp Backend |                         | (Daemon + Meter)      |
+-------------------+                         +-----------------------+
```

### Core Modules to Implement
1. `cc-core`: Cryptographic identity (Ed25519), canonical JSON/CBOR serialization, signed receipts, and pricing math.
2. `cc-net`: libp2p transport (Noise encryption, Yamux multiplexing), Kademlia DHT for peer discovery, and GossipSub topics for capability advertisements.
3. `cc-client`: Local OpenAI-compatible HTTP proxy, peer selection engine, request chunker (for batch jobs), and verification engine.
4. `cc-worker`: Worker daemon wrapping local inference backends, concurrency limiter, GPU/memory telemetry reporter, and receipt signer.
5. `cc-ledger`: Escrow, balance tracking, dispute resolution state machine, and pluggable payout adapters.

---

## 3. Wire Protocol & Data Schemas

All network messages MUST be signed by the sender's Ed25519 private key and encoded in canonical JSON (or CBOR for binary payloads).

### 3.1 Node Identity (`NodeIdentity`)
- `node_id`: Base58-encoded Ed25519 public key (`peer_id`).
- `role`: `"client" | "worker" | "verifier"`.
- `protocol_version`: SemVer string (e.g., `"1.0.0"`).

### 3.2 Capability Advertisement (`CapabilityAd`)
Broadcast periodically (default: every `30s`, TTL `90s`) on GossipSub topic `/commoncompute/v1/capabilities`.

```json
{
  "node_id": "12D3KooW...",
  "timestamp_ms": 1796832000000,
  "ttl_ms": 90000,
  "hardware": {
    "accelerator": "AMD_STRIX_HALO_128GB",
    "vram_free_mb": 98304,
    "max_concurrent_jobs": 2
  },
  "models": [
    {
      "model_id": "qwen3.8:27b",
      "quantization": "Q4_K_M",
      "context_window": 65536,
      "est_tokens_per_sec": 34.5,
      "price_input_per_1m_usd": 0.15,
      "price_output_per_1m_usd": 0.45,
      "min_job_fee_usd": 0.0005
    }
  ],
  "terms": {
    "zero_data_retention": true,
    "supported_settlement": ["fiat_escrow", "usdc_base"]
  },
  "signature": "<hex_ed25519_sig>"
}
```

### 3.3 Job Request (`JobDispatch`)
Sent directly from Client to selected Worker over libp2p stream `/commoncompute/v1/job/1.0.0`.

```json
{
  "job_id": "uuid-v4",
  "client_id": "12D3KooW...",
  "worker_id": "12D3KooW...",
  "model_id": "qwen3.8:27b",
  "escrow_lock_id": "esc_987654321",
  "max_cost_usd": 0.02,
  "timeout_ms": 120000,
  "payload": {
    "endpoint": "/v1/chat/completions",
    "body": {
      "messages": [{"role": "user", "content": "..."}],
      "max_tokens": 2048,
      "temperature": 0.2,
      "seed": 42
    }
  },
  "client_signature": "<hex_ed25519_sig>"
}
```

### 3.4 Execution Receipt (`JobReceipt`)
Returned by Worker upon stream completion; counter-signed by Client upon verification.

```json
{
  "job_id": "uuid-v4",
  "worker_id": "12D3KooW...",
  "client_id": "12D3KooW...",
  "status": "SUCCESS",
  "metrics": {
    "prompt_tokens": 412,
    "completion_tokens": 890,
    "ttft_ms": 380,
    "total_duration_ms": 26100
  },
  "hashes": {
    "request_sha256": "<hex>",
    "response_sha256": "<hex>"
  },
  "computed_cost_usd": 0.000462,
  "worker_signature": "<hex_ed25519_sig>",
  "client_countersignature": "<hex_ed25519_sig>"
}
```

---

## 4. Routing, Verification & Privacy Mechanisms

### 4.1 Worker Selection Score
When a Client receives a local inference request for `model_id`, it filters cached `CapabilityAd` records where `now < timestamp_ms + ttl_ms` and `context_window >= estimated_input_tokens`, then ranks candidates using:

$$\text{Score} = w_1 \cdot \text{Reputation} + w_2 \cdot \frac{1}{\text{NormalizedPrice}} + w_3 \cdot \text{NormalizedTPS} - w_4 \cdot \text{RTT}$$

### 4.2 Privacy via Document Chunking (v1 Practical Privacy)
For batch document tasks (e.g., summarizing, redacting, or extracting structured data from multi-page records):
1. `cc-client` splits the document locally into independent chunks (e.g., per page or paragraph) and strips direct PII identifiers locally if configured.
2. Chunks are dispatched across $N$ distinct `worker_id` peers.
3. No single worker receives the full document context.

### 4.3 Verification & Anti-Cheating
Because LLM outputs can vary across hardware/quantizations, v1 uses a tiered verification model:
1. **Schema & Bounds Check (Mandatory):** Response must be valid JSON/text matching requested schema, non-empty, within `max_tokens`, and completed before `timeout_ms`.
2. **Canary / Honeypot Probes (Probabilistic):** Clients inject ~5% known-answer benchmark prompts (e.g., deterministic math, needle-in-a-haystack, fixed-seed classification). Failing a canary slashes the worker's reputation score immediately.
3. **Spot-Check Redundancy (High-Value Jobs):** For jobs marked `verify_mode: "redundant"`, the client dispatches the identical prompt (with fixed `seed`) to 2 independent workers and compares embedding similarity or exact structured fields before releasing escrow.

---

## 5. Economics & Settlement State Machine

### 5.1 Pricing Rules
- Workers set their own `price_input_per_1m_usd` and `price_output_per_1m_usd`.
- Network enforces a configurable **anti-spam minimum floor** (default: `$0.0001` per job) so nodes cannot flood the routing table with zero-cost garbage ads.
- Protocol treasury fee: **5%** of settled job cost (95% goes directly to the Worker operator).

### 5.2 Escrow Lifecycle
```text
[CREATED] ---> (Client locks max_cost_usd) ---> [LOCKED]
   |                                               |
   | (Timeout / Worker Reject)                     | (Valid JobReceipt with both sigs)
   v                                               v
[REFUNDED]                                     [SETTLED] (Worker 95%, Treasury 5%)
                                                   |
                                                   | (Missing client countersig + valid canary)
                                                   v
                                               [DISPUTED] ---> Third-party Verifier adjudicates
```

---

## 6. Reputation & Sybil Resistance

To prevent an attacker from spinning up 10,000 fake nodes to manipulate routing or voting:
1. **Proof-of-Work / Bonded Identity:** Generating a new `node_id` requires either a small refundable escrow bond (e.g., `$5 USD`) OR passing an automated hardware/inference benchmark challenge signed by at least 2 existing trusted bootstrap verifiers.
2. **Earning-Weighted Reputation:** Reputation grows logarithmically with **settled paid volume** and **passed canary checks**, not raw node count. New nodes start in a probationary tier (`max_job_value <= $0.01`).

---

## 7. Implementation Milestones (For Contributors & AI Agents)

Contributors should build and test in strict sequential order:

- **Milestone 1: `cc-core` & `cc-worker` Local Adapter**
  - Ed25519 keygen, canonical JSON signing/verification, `JobReceipt` generator.
  - Adapter connecting `cc-worker` to a local Ollama (`http://127.0.0.1:11434`) or OpenAI-compatible backend.
  - *Acceptance Test:* Worker executes a prompt, counts tokens, and outputs a valid signed `JobReceipt`.
- **Milestone 2: `cc-net` P2P Discovery & Gossip**
  - libp2p node startup, mDNS (LAN) + Kademlia DHT (WAN) discovery, GossipSub `CapabilityAd` broadcast/receive.
  - *Acceptance Test:* Two nodes on separate machines discover each other and exchange live `CapabilityAd` payloads.
- **Milestone 3: `cc-client` OpenAI Proxy & Routing**
  - Local HTTP server implementing `POST /v1/chat/completions` and `GET /v1/models`.
  - Routes incoming requests to remote `cc-worker` over libp2p stream and streams tokens back to the caller.
  - *Acceptance Test:* `curl http://127.0.0.1:8787/v1/chat/completions` succeeds transparently via a remote worker node.
- **Milestone 4: `cc-client` Verification & Batch Chunker**
  - Implement JSON schema validator, 5% canary probe injector, and multi-node document chunker.
  - *Acceptance Test:* Bad/corrupted worker response is rejected and retried on a second worker automatically.
- **Milestone 5: `cc-ledger` Escrow & Settlement**
  - Implement SQLite/Postgres escrow ledger, signed receipt ingestion, and Stripe Connect / USDC payout adapter.
  - *Acceptance Test:* End-to-end paid job locks funds, verifies receipt, credits worker 95%, and updates reputation.

---

## 8. Non-Functional Requirements

- **Language & Stack:** Rust or Go preferred for `cc-core`/`cc-net` (single binary deployment for Linux/macOS/Windows); Python or TypeScript acceptable for `cc-client` proxy if packaged cleanly.
- **Latency Overhead:** P2P routing + signing overhead MUST add `< 50ms` to Time-To-First-Token (TTFT) excluding network RTT.
- **Zero Data Persistence on Workers:** Worker daemons MUST hold prompt/response buffers in RAM only and zero memory upon `JobReceipt` generation unless explicitly opted into debug logging by both parties.