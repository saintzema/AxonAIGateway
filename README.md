# AxonAI Gateway

**Enterprise AI Traffic Management with Cost-Intelligent Routing and Semantic Caching**

AxonAI Gateway is a high-performance, OpenAI-compatible AI infrastructure platform that reduces AI costs by up to 60% through semantic caching and cost-aware model routing — deployable inside your AWS environment in minutes.

---

## Quick Start

```bash
# Pull from AWS Marketplace ECR
docker pull ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/axonai/axon-gateway:1.0.0

# Run with Docker Compose
curl -O https://raw.githubusercontent.com/axonai/gateway/main/deployments/docker/docker-compose.yml
AXON_OPENAI_API_KEY=sk-... docker compose up -d

# Verify
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz

# Create your first API key
curl -X POST http://localhost:8080/v1/keys \
  -H "x-master-key: your-master-key" \
  -H "Content-Type: application/json" \
  -d '{"org_name": "acme-corp", "key_name": "production", "plan": "business"}'

# Send a request
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer axon_sk_..." \
  -H "Content-Type: application/json" \
  -d '{"messages": [{"role": "user", "content": "Hello"}]}'
```

---

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | No | — | PostgreSQL connection string for API key persistence |
| `REDIS_URL` | No | `redis://localhost:6379/0` | Redis for semantic cache + rate limiting |
| `AXON_MASTER_KEY` | Yes | — | Admin key for creating API keys |
| `AXON_OPENAI_API_KEY` | No | — | OpenAI API key |
| `AXON_ANTHROPIC_API_KEY` | No | — | Anthropic API key |
| `AXON_GEMINI_API_KEY` | No | — | Google Gemini API key |
| `AXON_BEDROCK_ENABLED` | No | `true` | Use AWS Bedrock (uses EC2 IAM role) |
| `AWS_REGION` | No | `us-east-1` | AWS region for Bedrock |
| `AXON_CACHE_ENABLED` | No | `true` | Enable semantic cache |
| `AXON_CACHE_TTL_SECONDS` | No | `3600` | Cache TTL in seconds |
| `AXON_RATE_LIMIT_ENABLED` | No | `true` | Enable per-key rate limiting |
| `PORT` | No | `8080` | Server port |

---

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/v1/chat/completions` | OpenAI-compatible chat completions |
| `GET` | `/v1/providers` | List available providers |
| `POST` | `/v1/keys` | Create API key (master key required) |
| `GET` | `/healthz` | Liveness probe |
| `GET` | `/readyz` | Readiness probe |
| `GET` | `/version` | Version info |
| `GET` | `/metrics` | Prometheus metrics |

---

## Routing Headers

| Header | Values | Description |
|--------|--------|-------------|
| `x-provider` | `openai`, `anthropic`, `gemini`, `bedrock`, `mistral` | Force a specific provider |
| `x-strategy` | `cost`, `latency`, `quality`, `round_robin` | Routing strategy (default: `cost`) |

---

## Supported Providers

| Provider | Models | Auth |
|----------|--------|------|
| OpenAI | gpt-4o, gpt-4o-mini, gpt-4-turbo | `AXON_OPENAI_API_KEY` |
| Anthropic | claude-3-5-sonnet, claude-3-haiku, claude-3-opus | `AXON_ANTHROPIC_API_KEY` |
| Google Gemini | gemini-1.5-flash, gemini-1.5-pro | `AXON_GEMINI_API_KEY` |
| AWS Bedrock | Claude Sonnet 4.5, Titan | EC2 IAM role (no keys needed) |
| Mistral | mistral-small, mistral-large | `AXON_MISTRAL_API_KEY` |

---

## Deployment Options

- **Docker Compose**: `deployments/docker/docker-compose.yml`
- **Amazon ECS (Fargate)**: `deployments/ecs/task-definition.json`
- **Kubernetes / EKS**: `deployments/k8s/deployment.yaml`

---

## Support

- Email: info@privateaiknowledge.com
- Website: https://privateaiknowledge.com
