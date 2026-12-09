# CommonCompute Vision & Roadmap

> **Note:** This document outlines the long-term architectural thesis and multi-phase roadmap for CommonCompute. For the active v1 engineering specification and wire protocol, see [`SPEC.md`](SPEC.md).

---

## 1. Thesis: Distributed Compute & Automated Labor Infrastructure

AI inference, data processing, and autonomous task execution are rapidly becoming core utilities for small and medium-sized enterprises (SMEs), researchers, and independent developers. Today, that infrastructure is heavily concentrated in a small number of centralized cloud providers—creating three structural bottlenecks:

1. **Data Sovereignty & Privacy Risk:** Organizations handling sensitive financial, legal, medical, or proprietary engineering records must upload raw context to third-party centralized APIs.
2. **Underutilized Edge Hardware:** High-memory workstations, local servers, and regional micro-datacenters sit idle for large portions of the day while cloud GPU pricing remains high.
3. **Opaque Intermediaries:** Existing compute and task marketplaces often rely on high platform take-rates, mandatory speculative crypto tokens, or centralized gatekeeping.

**CommonCompute** addresses these bottlenecks by building an open, peer-to-peer routing and settlement protocol that lets independent operators pool spare compute—and, in later phases, broader digital and physical automation—under transparent, verifiable rules.

---

## 2. Core Design Principles

### 1. Voluntary, Standards-Based Participation
Nodes join and leave the network freely without lock-in contracts. Compatibility with open standards (OpenAI HTTP APIs, libp2p networking, standard fiat and stablecoin settlement rails) ensures participants can adopt or exit the network without rewriting their existing software stacks.

### 2. Local Ownership & Realistic Unit Economics
While renewable energy lowers long-term operating costs, hardware capital expenditure, cooling, maintenance, and bandwidth remain real expenses. CommonCompute routes ~95% of job revenue directly to the node operators who own and maintain the hardware, keeping protocol overhead minimal (5% treasury fee for core maintenance and verification infrastructure).

### 3. Privacy by Architecture, Not Just Policy
Privacy guarantees must be enforced technically rather than through terms-of-service promises:
- **Zero-Retention Workers:** Worker daemons process prompts in volatile memory and purge buffers immediately after signing an execution receipt.
- **Client-Side Chunking:** Multi-part workloads (such as batch document extraction) are split locally and distributed across distinct peers so no single operator reconstructs the full dataset.

### 4. Merit-Weighted, Sybil-Resistant Governance
Protocol upgrades and network parameters (such as minimum anti-spam fee floors and verification thresholds) evolve through open RFCs. Voting and routing weight are tied to verified node identity, bonded collateral, and historical settled work—preventing automated Sybil attacks from distorting network rules.

### 5. Incremental Expansion from Compute to General Tasks
Rather than launching an overly broad marketplace on day one, CommonCompute follows a staged engineering rollout: proving deterministic metering, verification, and settlement on stateless AI inference before expanding to complex multi-step workflows.

---

## 3. Multi-Phase Roadmap

### Phase 1 (Current — v1): Decentralized AI Inference & Batch Compute
- **Focus:** Stateless LLM chat completions, embeddings, structured JSON extraction, and chunked document processing.
- **Verification:** Deterministic token metering, schema validation, probabilistic canary probes, and dual-signature `JobReceipt` settlement.
- **Target Users:** SMEs, local AI agent operators, and workstation owners monetizing idle GPU/unified memory.

### Phase 2: Verifiable Agent Workflows & Human-in-the-Loop Tasks
- **Focus:** Multi-step pipelines combining AI inference with human review (e.g., edge-case data labeling, domain-specific audit verification, localized translation).
- **Additions:** Milestone-based escrow, domain credential attestation, and standardized dispute arbitration for subjective outputs.

### Phase 3: Cyber-Physical & Robotics Dispatch
- **Focus:** Extending the Distributed Intent Table (DIT) to autonomous mobile robots and local service operators (e.g., last-mile delivery, facility inspection, hardware maintenance).
- **Additions:** Geospatial routing constraints, real-time telemetry SLAs, verified identity/insurance registries, and jurisdiction-specific compliance modules.

---

## 4. Open Ecosystem Commitment

CommonCompute is released under the **MIT License** to ensure the core protocol remains an open public utility. No single vendor controls network routing, model availability, or node participation—allowing independent developers, hardware builders, and enterprise users to build on shared infrastructure with predictable economics.