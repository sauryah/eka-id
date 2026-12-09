Write-Host "=== Starting EKA ID Local Development Stack ===" -ForegroundColor Cyan
docker compose up -d --build
Write-Host "PostgreSQL running on localhost:5434" -ForegroundColor Green
Write-Host "Redis running on localhost:6380" -ForegroundColor Green
Write-Host "Meilisearch running on http://localhost:7701" -ForegroundColor Green
Write-Host "API Gateway running on http://localhost:8080" -ForegroundColor Green
Write-Host "Web Portal running on http://localhost:3000" -ForegroundColor Green
