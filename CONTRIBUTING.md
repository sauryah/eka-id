# Contributing to EKA ID

We welcome contributions to the EKA ID universal digital identity platform.

## Development Workflow
1. Run automated backend tests:
   ```bash
   docker run --rm -v "${PWD}/services/api:/app" -w /app golang:latest go test -v ./...
   ```
2. Run frontend lint & build:
   ```bash
   cd web && npm run build
   ```
3. Submit Pull Requests with unit test coverage.