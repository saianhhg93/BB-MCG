# Start MCGame Docker stack on Windows
$ErrorActionPreference = "Stop"

$RepoRoot = Split-Path -Parent $PSScriptRoot
Push-Location $RepoRoot
try {
    $GameExe = Join-Path $RepoRoot "bin\game.exe"
    if (-not (Test-Path $GameExe)) {
        Write-Host "===> Building bin\game.exe..."
        go build -o bin\game.exe ./cmd/game
        if ($LASTEXITCODE -ne 0) {
            throw "Failed to build bin\game.exe (exit code $LASTEXITCODE)"
        }
    }

    $EnvFile = Join-Path $RepoRoot "docker\.env"
    if (-not (Test-Path $EnvFile)) {
        Write-Host "===> Generating docker\.env via game setup..."
        & $GameExe -y setup
        if ($LASTEXITCODE -ne 0) {
            throw "game setup failed (exit code $LASTEXITCODE)"
        }
    }

    Write-Host "===> Starting MCGame stack..."
    & $GameExe -y up
    if ($LASTEXITCODE -ne 0) {
        throw "game up failed (exit code $LASTEXITCODE)"
    }

    Write-Host ""
    Write-Host "MCGame Server is running:"
    Write-Host "  - Static/Assets HTTP : http://localhost:8888"
    Write-Host "  - Flash Client URL   : http://localhost:8888/s/sv/GameLoaders.swf?isExpand=true"
    Write-Host "  - RTMP Edge          : 127.0.0.1:1935"
    Write-Host "  - Admin Dashboard    : http://localhost:3000"
    docker compose --env-file $EnvFile -f (Join-Path $RepoRoot "docker\docker-compose.yml") ps --format "table {{.Name}}\t{{.State}}\t{{.Status}}"
} finally {
    Pop-Location
}
