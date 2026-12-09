#!/bin/bash
set -e

echo "=== Running EKA ID Backend Vet & Automated Tests ==="
docker run --rm -v "$(pwd)/services/api:/app" -w /app golang:latest sh -c "go vet ./... && go test -v ./..."

echo "=== Running EKA ID Frontend Typecheck, Lint & Build ==="
(cd web && npx tsc --noEmit && npm run lint && npm run build)

echo "=== All Checks Succeeded ==="
