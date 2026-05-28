#!/usr/bin/env bash
# Run this script on your EC2 instance (or any machine with Docker + AWS CLI + IAM permissions).
# It builds the AxonAI Gateway Docker image and pushes it to ECR.
#
# Prerequisites on the EC2 instance:
#   sudo yum install -y docker git
#   sudo systemctl start docker
#   sudo usermod -aG docker ec2-user   (then log out and back in)
#
# Usage:
#   chmod +x scripts/ecr-push.sh
#   ./scripts/ecr-push.sh 123456789012 us-east-1

set -euo pipefail

ACCOUNT_ID="${1:-$(aws sts get-caller-identity --query Account --output text)}"
REGION="${2:-us-east-1}"
REPO_NAME="axonai/axon-gateway"
IMAGE_TAG="1.0.0"

ECR_URI="${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com"
FULL_URI="${ECR_URI}/${REPO_NAME}:${IMAGE_TAG}"
LATEST_URI="${ECR_URI}/${REPO_NAME}:latest"

echo "==> Account:  ${ACCOUNT_ID}"
echo "==> Region:   ${REGION}"
echo "==> Image:    ${FULL_URI}"
echo ""

# 1. Create ECR repository if it doesn't exist
echo "==> Creating ECR repository (if not exists)..."
aws ecr create-repository \
  --repository-name "${REPO_NAME}" \
  --region "${REGION}" \
  --image-scanning-configuration scanOnPush=true \
  --image-tag-mutability IMMUTABLE \
  2>/dev/null || echo "    (repository already exists)"

# 2. Authenticate Docker to ECR
echo "==> Authenticating Docker to ECR..."
aws ecr get-login-password --region "${REGION}" \
  | docker login --username AWS --password-stdin "${ECR_URI}"

# 3. Build the image
echo "==> Building Docker image..."
docker build \
  --platform linux/amd64 \
  --build-arg BUILD_VERSION="${IMAGE_TAG}" \
  -t "axon-gateway:${IMAGE_TAG}" \
  -t "axon-gateway:latest" \
  .

# 4. Tag for ECR
echo "==> Tagging for ECR..."
docker tag "axon-gateway:${IMAGE_TAG}" "${FULL_URI}"
docker tag "axon-gateway:latest"       "${LATEST_URI}"

# 5. Push to ECR
echo "==> Pushing to ECR..."
docker push "${FULL_URI}"
docker push "${LATEST_URI}"

echo ""
echo "✓ Done!"
echo ""
echo "  Versioned image: ${FULL_URI}"
echo "  Latest image:    ${LATEST_URI}"
echo ""
echo "Use this URI in your AWS Marketplace listing:"
echo "  ${FULL_URI}"
