# AxonAI Gateway — ECR Push & Marketplace Submission Guide

## Step 1 — Upload project to EC2

Run this from your **Mac terminal** (not inside SSH):

```bash
# From the directory that CONTAINS AxonAIGateway/
rsync -avz --delete \
  --exclude '.DS_Store' \
  --exclude 'assets/*.svg' \
  -e "ssh -i /Users/admin/.ssh/private-ai-key.pem" \
  /Users/admin/Projects/AxonAIGateway/ \
  ubuntu@<YOUR_EC2_IP>:/home/ubuntu/axon-gateway/
```

Replace `<YOUR_EC2_IP>` with your EC2 instance's public IP address.

---

## Step 2 — Install Docker on EC2

SSH into EC2 and install Docker:

```bash
ssh -i /Users/admin/.ssh/private-ai-key.pem ubuntu@<YOUR_EC2_IP>

# Install Docker
sudo apt-get update
sudo apt-get install -y docker.io
sudo systemctl start docker
sudo systemctl enable docker
sudo usermod -aG docker ubuntu

# Log out and back in for group to take effect
exit
```

SSH back in:
```bash
ssh -i /Users/admin/.ssh/private-ai-key.pem ubuntu@<YOUR_EC2_IP>
docker --version   # should print Docker version
```

---

## Step 3 — Install AWS CLI on EC2

```bash
curl "https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip" -o awscliv2.zip
unzip awscliv2.zip
sudo ./aws/install
aws --version
```

Verify IAM role is working (your EC2 already has an IAM role):
```bash
aws sts get-caller-identity
# Should show your account ID without needing to set any keys
```

---

## Step 4 — Create ECR Repository

```bash
aws ecr create-repository \
  --repository-name axonai/axon-gateway \
  --region us-east-1 \
  --image-scanning-configuration scanOnPush=true

# Note the repositoryUri from the output — you'll need it for Marketplace
```

---

## Step 5 — Build and Push Docker Image

```bash
cd /home/ubuntu/axon-gateway

# Make script executable and run it
chmod +x scripts/ecr-push.sh
./scripts/ecr-push.sh

# If it asks for account ID: aws sts get-caller-identity --query Account --output text
```

The script will:
1. Authenticate Docker to ECR
2. Build the multi-stage image (~15MB final)
3. Push with both `1.0.0` and `latest` tags
4. Print the full ECR URI at the end

---

## Step 6 — Note the ECR Image URI

After the push, you'll see:
```
ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/axonai/axon-gateway:1.0.0
```

Copy this — you'll paste it into the Marketplace listing.

---

## Step 7 — AWS Marketplace — Create Container Listing

Go to: https://aws.amazon.com/marketplace/management/products/new

1. **Select product type**: Container
2. **Product title**: AxonAI Gateway — Enterprise AI Traffic Management
3. **Short description**: (copy from `docs/MARKETPLACE_LISTING.md`)
4. **Long description**: (copy from `docs/MARKETPLACE_LISTING.md`)
5. **Logo**: Upload `assets/marketplace-logo.png` (600×600 PNG)
6. **Categories**: Machine Learning, Developer Tools

---

## Step 8 — Fulfillment Options

Under "Fulfillment Options" → "Add container image":

| Field | Value |
|-------|-------|
| Image URI | `ACCOUNT_ID.dkr.ecr.us-east-1.amazonaws.com/axonai/axon-gateway:1.0.0` |
| Container port | `8080` |
| Health check URL | `/healthz` |
| Protocol | HTTP |

**Required environment variables** (add each):

| Name | Type | Description |
|------|------|-------------|
| `AXON_MASTER_KEY` | Secret | Admin key for creating API keys |

**Optional environment variables**:

| Name | Default | Description |
|------|---------|-------------|
| `PORT` | `8080` | Server port |
| `DATABASE_URL` | — | PostgreSQL for API key persistence |
| `REDIS_URL` | `redis://localhost:6379/0` | Semantic cache + rate limiting |
| `AXON_OPENAI_API_KEY` | — | OpenAI API key |
| `AXON_ANTHROPIC_API_KEY` | — | Anthropic API key |
| `AXON_GEMINI_API_KEY` | — | Google Gemini API key |
| `AXON_BEDROCK_ENABLED` | `true` | Use AWS Bedrock via IAM role |
| `AWS_REGION` | `us-east-1` | AWS region |
| `AXON_CACHE_ENABLED` | `true` | Enable semantic cache |
| `AXON_CACHE_TTL_SECONDS` | `3600` | Cache TTL |
| `AXON_RATE_LIMIT_ENABLED` | `true` | Per-key rate limiting |

---

## Step 9 — Pricing

Select **Container-based pricing** → **Usage-based**:

| Dimension Name | API Name | Description | Unit | Prices |
|---------------|----------|-------------|------|--------|
| API Requests | api_requests | Per 1,000 requests proxied | Per 1,000 | Starter: $0.10, Business: $0.08, Enterprise: $0.05 |

Or set up as tiered SaaS plans:

| Plan | Monthly Price | Included Requests |
|------|--------------|-----------------|
| Starter | $49/month | 100,000 |
| Business | $249/month | 1,000,000 |
| Enterprise | $999/month | 10,000,000 |

---

## Step 10 — Screenshots (1280×800)

Take 3 screenshots for the listing:

**Screenshot 1 — Architecture**
Open `docs/MARKETPLACE_LISTING.md` and screenshot the architecture diagram section, or draw a clean diagram in draw.io:
```
[Your App] → [AxonAI Gateway :8080] → [Redis Cache]
                                     → [Cost Router]
                                        ├── OpenAI
                                        ├── Anthropic  
                                        ├── AWS Bedrock (IAM)
                                        └── Gemini / Mistral
```

**Screenshot 2 — Quick Start**
```bash
docker compose up -d
curl http://localhost:8080/healthz   # → {"status":"ok"}
curl -X POST http://localhost:8080/v1/keys \
  -H "x-master-key: mykey" \
  -d '{"org_name":"acme","key_name":"prod","plan":"business"}'
```

**Screenshot 3 — Cost Savings**
Show a comparison table of cached vs uncached costs.

---

## Step 11 — Submit for AWS Review

1. Review all sections in the Marketplace Management Portal
2. Click **Submit for review**
3. AWS reviews container products in **3–5 business days**
4. You'll receive an email when approved or if changes are needed

---

## IAM Permissions Required for ECR Push

The EC2 instance role needs these permissions:

```json
{
  "Effect": "Allow",
  "Action": [
    "ecr:GetAuthorizationToken",
    "ecr:BatchCheckLayerAvailability",
    "ecr:GetDownloadUrlForLayer",
    "ecr:PutImage",
    "ecr:InitiateLayerUpload",
    "ecr:UploadLayerPart",
    "ecr:CompleteLayerUpload",
    "ecr:CreateRepository",
    "ecr:DescribeRepositories"
  ],
  "Resource": "*"
}
```

Add this policy to your EC2 instance role in IAM → Roles → your-role → Add permissions → Create inline policy.
