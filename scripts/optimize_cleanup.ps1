param(
    [switch]$CompressBackups,
    [switch]$PruneDocker,
    [switch]$ProductionMinimal,
    [switch]$DryRun
)

$ErrorActionPreference = 'Stop'

function Write-Info($msg) {
    Write-Host "[optimize_cleanup] $msg"
}

$backupRoot = Join-Path $PSScriptRoot '..\backups'
if ($CompressBackups -and (Test-Path $backupRoot)) {
    $sqlFiles = Get-ChildItem -Path $backupRoot -Recurse -File -Filter *.sql
    foreach ($f in $sqlFiles) {
        $gzPath = "$($f.FullName).gz"
        if ($DryRun) {
            Write-Info "DRY-RUN compress $($f.FullName) -> $gzPath"
            continue
        }
        $inStream = [System.IO.File]::OpenRead($f.FullName)
        $outStream = [System.IO.File]::Create($gzPath)
        $gzip = New-Object System.IO.Compression.GZipStream($outStream, [System.IO.Compression.CompressionLevel]::Optimal)
        try {
            $inStream.CopyTo($gzip)
        } finally {
            $gzip.Dispose()
            $outStream.Dispose()
            $inStream.Dispose()
        }
        if ((Test-Path $gzPath) -and ((Get-Item $gzPath).Length -gt 0)) {
            Remove-Item -Force $f.FullName
            Write-Info "Compressed $($f.Name) -> $($f.Name).gz ($((Get-Item $gzPath).Length) bytes)"
        }
    }
}

if ($PruneDocker) {
    if ($DryRun) {
        Write-Info "DRY-RUN docker image prune -f & docker builder prune --filter until=24h -f"
    } else {
        docker image prune -f
        docker builder prune --filter "until=24h" -f
    }
}

if ($ProductionMinimal) {
    if ($DryRun) {
        Write-Info "DRY-RUN stop supabase-studio and supabase-meta"
    } else {
        docker stop supabase-studio supabase-meta | Out-Null
        Write-Info "Stopped supabase-studio and supabase-meta (~398 MiB RAM saved)"
    }
}

Write-Info "Done."
