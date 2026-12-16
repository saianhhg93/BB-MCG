# Backup PostgreSQL database (UTF-8) with 7-file rotation
$ErrorActionPreference = "Stop"

$RepoRoot = Split-Path -Parent $PSScriptRoot
$BackupDir = Join-Path $RepoRoot "docker\backups"
if (-not (Test-Path $BackupDir)) {
    New-Item -ItemType Directory -Path $BackupDir -Force | Out-Null
}

$Running = docker inspect -f "{{.State.Running}}" supabase-db 2>$null
if ($LASTEXITCODE -ne 0 -or $Running.Trim() -ne "true") {
    throw "Container supabase-db is not running. Start the stack first with scripts\start_server.ps1"
}

$Timestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$BackupFile = Join-Path $BackupDir "mcgame_$Timestamp.sql"
$ContainerTmp = "/tmp/mcgame_backup_$Timestamp.sql"

try {
    docker exec supabase-db pg_dump -U postgres -d postgres --encoding=UTF8 --no-owner --no-privileges -f $ContainerTmp
    if ($LASTEXITCODE -ne 0) {
        throw "pg_dump failed (exit code $LASTEXITCODE)"
    }
    docker cp "supabase-db:$ContainerTmp" $BackupFile
    if ($LASTEXITCODE -ne 0) {
        throw "docker cp failed (exit code $LASTEXITCODE)"
    }
} finally {
    docker exec supabase-db rm -f $ContainerTmp 2>$null | Out-Null
}

$Info = Get-Item $BackupFile
Write-Host ("Backup created: {0} ({1:N0} bytes)" -f $BackupFile, $Info.Length)

$KeepCount = 7
$AllBackups = Get-ChildItem -Path $BackupDir -Filter "mcgame_*.sql" | Sort-Object LastWriteTime -Descending
if ($AllBackups.Count -gt $KeepCount) {
    $ToRemove = $AllBackups | Select-Object -Skip $KeepCount
    foreach ($Old in $ToRemove) {
        Remove-Item -Path $Old.FullName -Force
        Write-Host ("Removed old backup: {0}" -f $Old.Name)
    }
}
