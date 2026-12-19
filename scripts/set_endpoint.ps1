param(
    [Parameter(Mandatory = $true)]
    [string]$PublicHost,

    [int]$HttpPort = 8888,

    [int]$RtmpPort = 1935,

    [int]$DashboardPort = 3000,

    [switch]$DryRun
)

$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
$envPath = Join-Path $repoRoot "docker\.env"
$composePath = Join-Path $repoRoot "docker\docker-compose.yml"
$launcherJsonPath = Join-Path $repoRoot "bin\launcher.json"
$configTmplPath = Join-Path $repoRoot "frontend\s\sv\profile\config.xml.template"
$configXmlPath = Join-Path $repoRoot "frontend\s\sv\profile\config.xml"

if (-not (Test-Path $envPath)) {
    throw "Khong tim thay file $envPath. Hay tao docker/.env tu docker/.env.example truoc."
}

$trimmedHost = $PublicHost.Trim()
if ([string]::IsNullOrWhiteSpace($trimmedHost)) {
    throw "PublicHost khong duoc de trong."
}
if ($trimmedHost -match "[\s'""`r`n;]") {
    throw "PublicHost chua ky tu khong hop le."
}
if ($HttpPort -lt 1 -or $HttpPort -gt 65535 -or $RtmpPort -lt 1 -or $RtmpPort -gt 65535 -or $DashboardPort -lt 1 -or $DashboardPort -gt 65535) {
    throw "Cong (Port) phai nam trong khoang 1..65535."
}

$updates = [ordered]@{
    "SERVER_PUBLIC_HOST"   = $trimmedHost
    "WEB_HTTP_PORT"        = "$HttpPort"
    "RTMP_PORT"            = "$RtmpPort"
    "DASHBOARD_PORT"       = "$DashboardPort"
    "ADMIN_DASHBOARD_PORT" = "$DashboardPort"
    "SUPABASE_PUBLIC_URL"  = "http://${trimmedHost}:8000"
    "API_EXTERNAL_URL"     = "http://${trimmedHost}:8000/auth/v1"
}

$sqlGateway = @"
UPDATE public.gateway_config
SET url = 'rtmp://${trimmedHost}:${RtmpPort}/line/' || id
WHERE id IN (0, 1, 2);
"@

$flashUrl = "http://${trimmedHost}:${HttpPort}/s/sv/GameLoaders.swf?isExpand=true"

if ($DryRun) {
    Write-Output "=== [DRY-RUN] BB MCG Endpoint Update ==="
    Write-Output "Target docker/.env ($envPath):"
    foreach ($entry in $updates.GetEnumerator()) {
        Write-Output "  $($entry.Key)=$($entry.Value)"
    }
    Write-Output "SQL to apply on supabase-db:"
    Write-Output $sqlGateway.Trim()
    if (Test-Path $launcherJsonPath) {
        Write-Output "Launcher config ($launcherJsonPath): url -> $flashUrl"
    }
    if (Test-Path $configTmplPath) {
        Write-Output "Config XML ($configXmlPath): render from config.xml.template -> http://${trimmedHost}:${HttpPort}/s/ , ${trimmedHost}:${RtmpPort}/master/test/"
    }
    Write-Output "Containers to recreate: rtmp-edge, dashboard, mcgame-server"
    Write-Output "DRY_RUN_OK"
    exit 0
}

$lines = [System.IO.File]::ReadAllLines($envPath)
$seen = @{}
$outLines = New-Object System.Collections.Generic.List[string]
foreach ($line in $lines) {
    $matched = $false
    foreach ($key in $updates.Keys) {
        if ($line -match ("^" + [regex]::Escape($key) + "=")) {
            $outLines.Add("$key=$($updates[$key])")
            $seen[$key] = $true
            $matched = $true
            break
        }
    }
    if (-not $matched) {
        $outLines.Add($line)
    }
}
foreach ($key in $updates.Keys) {
    if (-not $seen.ContainsKey($key)) {
        $outLines.Add("$key=$($updates[$key])")
    }
}
[System.IO.File]::WriteAllLines($envPath, $outLines.ToArray(), [System.Text.UTF8Encoding]::new($false))
Write-Output "Da cap nhat $envPath"

if (Test-Path $configTmplPath) {
    $serverName = "BB MCG"
    foreach ($line in $outLines) {
        if ($line -match "^SERVER_NAME=(.*)$") {
            $candidate = $Matches[1].Trim()
            if (-not [string]::IsNullOrWhiteSpace($candidate)) {
                $serverName = $candidate
            }
            break
        }
    }
    $tmplContent = [System.IO.File]::ReadAllText($configTmplPath, [System.Text.UTF8Encoding]::new($false))
    $renderedXml = $tmplContent.Replace('${SERVER_NAME}', $serverName).Replace('${SERVER_PUBLIC_HOST}', $trimmedHost).Replace('${WEB_HTTP_PORT}', "$HttpPort").Replace('${RTMP_PORT}', "$RtmpPort")
    [System.IO.File]::WriteAllText($configXmlPath, $renderedXml, [System.Text.UTF8Encoding]::new($false))
    Write-Output "Da sinh $configXmlPath tu config.xml.template"
}

if (Test-Path $launcherJsonPath) {
    $launcherObj = @{
        title = "BB MCG"
        url   = $flashUrl
    }
    $launcherJson = ($launcherObj | ConvertTo-Json -Depth 3) + "`n"
    [System.IO.File]::WriteAllText($launcherJsonPath, $launcherJson, [System.Text.UTF8Encoding]::new($false))
    Write-Output "Da cap nhat $launcherJsonPath"
}

$sqlGateway | docker exec -i supabase-db psql -U postgres -d postgres -v ON_ERROR_STOP=1
if ($LASTEXITCODE -ne 0) {
    throw "Cap nhat public.gateway_config that bai."
}

docker compose -f $composePath up -d rtmp-edge dashboard mcgame-server
if ($LASTEXITCODE -ne 0) {
    throw "Khoi dong lai container that bai."
}

Start-Sleep -Seconds 2
try {
    Invoke-RestMethod -Uri "http://127.0.0.1:${DashboardPort}/api/game-editor/reload" -Method Post | Out-Null
    Write-Output "Da gui lenh reload config/store toi mcgame-server."
} catch {
    Write-Warning "Khong goi duoc /api/game-editor/reload (co the dashboard dang khoi dong): $($_.Exception.Message)"
}

Write-Output "Hoan tat cap nhat endpoint: Host=$trimmedHost HTTP=$HttpPort RTMP=$RtmpPort Dashboard=$DashboardPort"
