#!/bin/bash

# Development runner script for GoMailbox
# This script sets up the development environment and runs the application

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}Starting GoMailbox in Development Mode${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Set development environment
export GOMAILBOX_ENV=development

# Load development environment if exists
if [ -f .env.development ]; then
    echo -e "${YELLOW}Loading .env.development${NC}"
    export $(cat .env.development | grep -v '^#' | xargs)
fi

# Check if Docker services are running
echo -e "\n${YELLOW}Checking Docker services...${NC}"
if ! docker ps | grep -q gomailbox-postgres; then
    echo -e "${RED}PostgreSQL container not running!${NC}"
    echo "Run 'make docker-up' first"
    exit 1
fi

# Wait for PostgreSQL to be ready
echo -e "${YELLOW}Waiting for PostgreSQL...${NC}"
for i in {1..30}; do
    if docker exec gomailbox-postgres pg_isready -U postgres >/dev/null 2>&1; then
        echo -e "${GREEN}PostgreSQL is ready!${NC}"
        break
    fi
    if [ $i -eq 30 ]; then
        echo -e "${RED}PostgreSQL failed to start${NC}"
        exit 1
    fi
    sleep 1
done

# Display configuration
echo -e "\n${GREEN}Configuration:${NC}"
echo "  Environment: development"
echo "  Database: ${GOMAILBOX_DATABASE_HOST:-localhost}:${GOMAILBOX_DATABASE_PORT:-5432}"
echo "  API Port: ${GOMAILBOX_SERVER_PORT:-8080}"
echo ""

# Warning message
echo -e "${YELLOW}⚠️  WARNING: Running with development defaults${NC}"
echo -e "${YELLOW}   Do not use these settings in production!${NC}"
echo ""

# Run the application
echo -e "${GREEN}Starting application...${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

exec go run cmd/server/main.go