# AxonAI Gateway — AWS Marketplace Listing Copy

## Product Title
AxonAI Gateway — Enterprise AI Traffic Management

## Short Description (256 chars max)
High-performance, OpenAI-compatible AI gateway that cuts AI inference costs by up to 60% through semantic caching and cost-intelligent routing. Deploy inside your AWS VPC in minutes. No data leaves your environment.

## Long Description

### What is AxonAI Gateway?

AxonAI Gateway is an enterprise AI infrastructure platform that sits between your applications and AI providers — intelligently routing requests, caching semantically similar queries, and tracking costs per team or API key. It exposes a single OpenAI-compatible endpoint, so migrating existing apps requires only a base URL change.

### Key Capabilities

**Semantic Caching — Cut Costs by 30–60%**
Instead of sending every query to an LLM, AxonAI Gateway checks its Redis-backed semantic cache for a prior answer to a semantically equivalent question. Similar questions return cached answers in <5ms rather than spending tokens. Cache TTL is fully configurable.

**Cost-Intelligent Routing**
The gateway automatically selects the cheapest provider and model that satisfies a quality threshold for each request. A simple factual lookup routes to gpt-4o-mini or Gemini Flash; a complex reasoning task routes to Claude or GPT-4o. You get the right model at the right price without changing your application code.

**AWS Bedrock Native**
AxonAI Gateway treats AWS Bedrock as a first-class provider. It authenticates via the EC2 IAM role — no API keys to manage or rotate. Supported Bedrock models include Claude Sonnet 4.5, Amazon Titan, and more.

**OpenAI-Compatible API**
Drop-in replacement for the OpenAI SDK. Change one line:
```python
client = OpenAI(base_url="http://your-gateway:8080/v1", api_key="axon_sk_...")
```

**Multi-Provider Support**
Route to OpenAI, Anthropic, Google Gemini, AWS Bedrock, and Mistral from a single endpoint. Switch providers without touching application code.

**Per-Key Rate Limiting & Cost Tracking**
Issue scoped API keys for each team, product, or customer. Each key has its own RPM and daily request limits and tracks cumulative token spend. View usage in your monitoring stack via the Prometheus `/metrics` endpoint.

**Streaming Support**
Full Server-Sent Events (SSE) streaming passthrough — real-time token streaming works exactly as it does with the OpenAI API.

**Ultra-Lightweight Container**
Built with Go and compiled to a scratch container. The final Docker image is ~15MB (vs. 400–600MB for Python-based gateways), resulting in faster cold starts, lower ECR storage, and minimal attack surface.

### Deployment Options

| Option | Description |
|--------|-------------|
| Docker Compose | `docker compose up -d` — ideal for single-instance or VM deployments |
| Amazon ECS (Fargate) | Pre-built task definition included — serverless, auto-scaling |
| Amazon EKS / Kubernetes | Helm-ready manifests included — production-grade HA |

All options use AWS Secrets Manager or Kubernetes secrets for credentials. No keys are baked into images.

### Architecture

```
Your App → AxonAI Gateway → Semantic Cache (Redis)
                          → Cost Router → OpenAI
                                       → Anthropic
                                       → AWS Bedrock (IAM)
                                       → Google Gemini
                                       → Mistral
                          → PostgreSQL (usage logs, API keys)
                          → Prometheus /metrics
```

### Security

- All provider API keys injected via environment variables or AWS Secrets Manager
- AWS Bedrock uses EC2 instance IAM role — no static credentials
- API keys are SHA-256 hashed at rest; plaintext never stored
- No request content is logged by default — GDPR / HIPAA friendly
- Container runs as non-root (scratch image — no shell, no package manager)

### Pricing Dimensions

| Dimension | Description |
|-----------|-------------|
| Requests | Per 1,000 API calls proxied through the gateway |

Plans:

| Plan | Included Requests/Month | Overage per 1K requests |
|------|------------------------|------------------------|
| Starter | 100,000 | $0.10 |
| Business | 1,000,000 | $0.08 |
| Enterprise | 10,000,000 | $0.05 |

---

## Search Keywords
AI gateway, LLM proxy, OpenAI compatible, semantic cache, cost optimization, AWS Bedrock, AI routing, GPT proxy, Claude proxy, enterprise AI, FinOps AI, AI cost reduction, token caching

## Categories
- Machine Learning
- Developer Tools
- Infrastructure Software

## Support Information
- Email: info@privateaiknowledge.com
- Website: https://privateaiknowledge.com
- Documentation: Included in container at /docs

## Version Information
- Version: 1.0.0
- Release Date: 2026-05-28
- OS: Linux
- Architecture: x86-64 (amd64)

---

## Marketplace Listing Assets Required

### Logo
- File: `assets/marketplace-logo.png`
- Size: 600×600 px
- Format: PNG with transparent background
- Description: AxonAI Gateway hexagonal icon on transparent background

### Screenshots (1280×800 px each)
1. **Architecture Diagram** — Show the request flow: App → Gateway → Cache/Router → Providers
2. **Quick Start** — Terminal showing docker compose up, health check curl, key creation, and first request
3. **Multi-Provider Config** — Table of supported providers and routing strategies

---

## ECR Image URI Format (fill in after push)
```
ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/axonai/axon-gateway:1.0.0
```

## Fulfillment Option

**Container Image**
- Image URI: (filled after ECR push)
- Port: 8080
- Health check: `GET /healthz`
- Required env vars:
  - `AXON_MASTER_KEY` (secret)
- Optional env vars:
  - `DATABASE_URL`, `REDIS_URL`, `AXON_OPENAI_API_KEY`, `AXON_ANTHROPIC_API_KEY`,
    `AXON_GEMINI_API_KEY`, `AXON_BEDROCK_ENABLED`, `AWS_REGION`
