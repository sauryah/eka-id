Write-Host "==================================================" -ForegroundColor Cyan
Write-Host "   EKA ID - First-Time Setup & Docker Launcher    " -ForegroundColor Cyan
Write-Host "==================================================" -ForegroundColor Cyan

$envFile = Join-Path $PSScriptRoot ".env"
$envExample = Join-Path $PSScriptRoot ".env.example"

if (-not (Test-Path $envFile)) {
    Write-Host "[1/3] Creating .env from .env.example with fresh cryptographic secrets..." -ForegroundColor Yellow
    $content = Get-Content $envExample -Raw

    $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    $jwtBytes = New-Object byte[] 32
    $rng.GetBytes($jwtBytes)
    $jwtHex = ($jwtBytes | ForEach-Object { $_.ToString("x2") }) -join ""

    $meiliBytes = New-Object byte[] 24
    $rng.GetBytes($meiliBytes)
    $meiliHex = ($meiliBytes | ForEach-Object { $_.ToString("x2") }) -join ""

    $content = $content -replace "JWT_SECRET=.*", "JWT_SECRET=$jwtHex"
    $content = $content -replace "MEILI_MASTER_KEY=.*", "MEILI_MASTER_KEY=$meiliHex"
    Set-Content -Path $envFile -Value $content -Encoding UTF8
    Write-Host "      Created $envFile" -ForegroundColor Green
} else {
    Write-Host "[1/3] Existing .env found — keeping current configuration." -ForegroundColor Green
}

Write-Host "[2/3] Building and starting Docker Compose stack (postgres, redis, meilisearch, api, web)..." -ForegroundColor Yellow
docker compose up -d --build --wait
if ($LASTEXITCODE -ne 0) {
    Write-Error "Docker Compose failed to start cleanly."
    exit 1
}

Write-Host "[3/3] Verifying API health and readiness..." -ForegroundColor Yellow
$ready = Invoke-RestMethod -Uri "http://localhost:8080/ready"
Write-Host "      Status: $($ready.status) | DB: $($ready.features.storage) | Redis: $($ready.features.rate_limiter) | Search: $($ready.features.search)" -ForegroundColor Green

Write-Host "`n[OK] EKA ID Web Platform is ready:" -ForegroundColor Cyan
Write-Host " - Web App:     http://localhost:3000" -ForegroundColor Green
Write-Host " - API Docs:    http://localhost:8080/api/v1/docs" -ForegroundColor Green
Write-Host " - Meilisearch: http://localhost:7701" -ForegroundColor Green
