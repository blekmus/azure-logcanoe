#!/bin/bash
set -e

# ============================================================
# LogCanoe Deploy Script
# Usage: ./deploy.sh [environment]
#   environment: dev (default), staging, prod
# ============================================================

GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

ENVIRONMENT="${1:-dev}"

echo -e "${BLUE}╔══════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║     🪵 LogCanoe Deployment — ${ENVIRONMENT}         ║${NC}"
echo -e "${BLUE}╚══════════════════════════════════════════╝${NC}"
echo ""

# ============================================================
# 1. Terraform — Format, Init, Validate, Apply
# ============================================================
echo -e "${BLUE}[1/4] Terraform Infrastructure...${NC}"
cd terraform

echo "  → Formatting..."
terraform fmt -recursive

echo "  → Initializing..."
terraform init -backend-config="key=${ENVIRONMENT}.terraform.tfstate"

echo "  → Validating..."
terraform validate

echo "  → Applying (${ENVIRONMENT})..."
terraform apply -var-file="environments/${ENVIRONMENT}.tfvars" -auto-approve

# Read Terraform outputs
FUNCTION_APP_NAME=$(terraform output -raw function_app_name)
SWA_NAME=$(terraform output -raw static_web_app_name)
SWA_API_KEY=$(terraform output -raw static_web_app_api_key)
APIM_URL=$(terraform output -raw apim_gateway_url)
ADX_ENDPOINT=$(terraform output -raw adx_endpoint)
ADX_DATABASE=$(terraform output -raw adx_database_name)
AGENT_CLIENT_ID=$(terraform output -raw agent_client_id)
AGENT_TENANT_ID=$(terraform output -raw agent_tenant_id)

echo -e "${GREEN}  ✓ Infrastructure deployed${NC}"
cd ..

# ============================================================
# 2. Backend — Build Go binary and deploy to Function App
# ============================================================
echo -e "${BLUE}[2/4] Backend Functions...${NC}"
cd backend

echo "  → Building Go handler..."
mkdir -p dist
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o dist/handler .

echo "  → Creating deployment package..."
cd dist
cp ../host.json .
cp -r ../api .
zip -r backend.zip handler host.json api/
cd ..

echo "  → Deploying to Azure Function App: ${FUNCTION_APP_NAME}..."
az functionapp deployment source config-zip \
  --resource-group "logcanoe-${ENVIRONMENT}-rg" \
  --name "${FUNCTION_APP_NAME}" \
  --src dist/backend.zip

echo -e "${GREEN}  ✓ Backend deployed${NC}"
cd ..

# ============================================================
# 3. Agent — Build cross-platform binaries
# ============================================================
echo -e "${BLUE}[3/4] Agent Binary...${NC}"
cd agent

mkdir -p dist

echo "  → Building linux/amd64..."
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build \
  -ldflags "-X main.version=$(git describe --tags --always --dirty 2>/dev/null || echo 'dev')" \
  -o dist/logcanoe-agent-linux-amd64 .

echo "  → Building linux/arm64..."
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build \
  -ldflags "-X main.version=$(git describe --tags --always --dirty 2>/dev/null || echo 'dev')" \
  -o dist/logcanoe-agent-linux-arm64 .

echo -e "${GREEN}  ✓ Agent binaries built in agent/dist/${NC}"
cd ..

# ============================================================
# 4. Frontend — Build and deploy to Static Web App
# ============================================================
echo -e "${BLUE}[4/4] Frontend...${NC}"
cd frontend

echo "  → Installing dependencies..."
npm ci

echo "  → Building..."
VITE_API_BASE_URL="${APIM_URL}/api" npm run build

echo "  → Deploying to Azure Static Web App: ${SWA_NAME}..."
npx -y @azure/static-web-apps-cli deploy dist \
  --deployment-token "${SWA_API_KEY}" \
  --env "${ENVIRONMENT}"

echo -e "${GREEN}  ✓ Frontend deployed${NC}"
cd ..

# ============================================================
# Summary
# ============================================================
echo ""
echo -e "${GREEN}╔══════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║        🎉 Deployment Complete!           ║${NC}"
echo -e "${GREEN}╚══════════════════════════════════════════╝${NC}"
echo ""
echo -e "  ${BLUE}Environment:${NC}  ${ENVIRONMENT}"
echo -e "  ${BLUE}APIM Gateway:${NC} ${APIM_URL}"
echo -e "  ${BLUE}ADX Endpoint:${NC} ${ADX_ENDPOINT}"
echo -e "  ${BLUE}ADX Database:${NC} ${ADX_DATABASE}"
echo ""
echo -e "  ${YELLOW}Agent Setup:${NC}"
echo -e "    1. Copy agent/dist/logcanoe-agent-linux-* to target servers"
echo -e "    2. Copy agent/logcanoe-agent.service to /etc/systemd/system/"
echo -e "    3. Create config at /etc/logcanoe/config.yaml:"
echo -e "       client_id: ${AGENT_CLIENT_ID}"
echo -e "       tenant_id: ${AGENT_TENANT_ID}"
echo -e "       adx_endpoint: ${ADX_ENDPOINT}"
echo -e "       adx_database: ${ADX_DATABASE}"
echo -e "    4. sudo systemctl enable --now logcanoe-agent"
echo ""
