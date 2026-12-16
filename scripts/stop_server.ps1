# Stop MCGame Docker stack on Windows
$ErrorActionPreference = "Stop"

$RepoRoot = Split-Path -Parent $PSScriptRoot
Push-Location $RepoRoot
try {
    $GameExe = Join-Path $RepoRoot "bin\game.exe"
    if (Test-Path $GameExe) {
        & $GameExe -y down
        if ($LASTEXITCODE -ne 0) {
            throw "game down failed (exit code $LASTEXITCODE)"
        }
    } else {
        $EnvFile = Join-Path $RepoRoot "docker\.env"
        if (-not (Test-Path $EnvFile)) {
            $EnvFile = Join-Path $RepoRoot "docker\.env.example"
        }
        docker compose --env-file $EnvFile -f (Join-Path $RepoRoot "docker\docker-compose.yml") --profile "*" down --remove-orphans
        if ($LASTEXITCODE -ne 0) {
            throw "docker compose down failed (exit code $LASTEXITCODE)"
        }
    }
    Write-Host "MCGame stack stopped."
} finally {
    Pop-Location
}
