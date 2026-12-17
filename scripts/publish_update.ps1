param(
    [string]$Message = "chore(release): update BB MCG server",
    [switch]$IncludeAssets,
    [switch]$Push,
    [switch]$DryRun
)

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
$env:GOARCH = "amd64"
$env:GOOS = "windows"

$binPublish = Join-Path $repoRoot "bin\bb-publish.exe"
Write-Output "Dang bien dich bin/bb-publish.exe..."
Push-Location $repoRoot
try {
    go build -o $binPublish ./cmd/bbpublish
    if ($LASTEXITCODE -ne 0) {
        throw "Bien dich bb-publish.exe that bai."
    }
    $argsList = @("-Message", $Message)
    if ($IncludeAssets) { $argsList += "-IncludeAssets" }
    if ($Push) { $argsList += "-Push" }
    if ($DryRun) { $argsList += "-DryRun" }

    & $binPublish @argsList
    if ($LASTEXITCODE -ne 0) {
        throw "bb-publish.exe tra ve ma loi $LASTEXITCODE"
    }
} finally {
    Pop-Location
}
