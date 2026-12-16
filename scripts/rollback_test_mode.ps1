param(
    [switch]$UseGitRevert,
    [string]$CommitHash = "",
    [switch]$SkipRebuild
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$BackupDir = Join-Path $RepoRoot "backups\pre_test_sandbox"
$DumpPath = Join-Path $BackupDir "pre_test_shop_tables.sql"

Push-Location $RepoRoot
try {
    if ($UseGitRevert) {
        $target = if ([string]::IsNullOrWhiteSpace($CommitHash)) { "HEAD" } else { $CommitHash }
        Write-Host "[1/4] Reverting git commit $target..."
        git revert --no-edit $target
        if ($LASTEXITCODE -ne 0) { throw "git revert failed with exit code $LASTEXITCODE" }
    } else {
        if (-not (Test-Path $BackupDir)) {
            throw "Backup directory not found: $BackupDir"
        }
        Write-Host "[1/4] Restoring backed-up files from $BackupDir..."
        $restoreFiles = @(
            "internal\domain\character\character.go",
            "internal\domain\character\character_dto_test.go",
            "internal\presentation\rtmp\handlers\shop\handler.go",
            "internal\presentation\rtmp\handlers\shop\config.go",
            "cmd\gameserver\main.go",
            "supabase\seeds\data_tbl_shop.sql",
            "supabase\seeds\data_tbl_shop_slot.sql",
            "supabase\seeds\z_vietnamese_deep_sync.sql"
        )
        foreach ($rel in $restoreFiles) {
            $src = Join-Path $BackupDir $rel
            $dst = Join-Path $RepoRoot $rel
            if (Test-Path $src) {
                Copy-Item -Path $src -Destination $dst -Force
                Write-Host "  Restored: $rel"
            }
        }
        $removePaths = @(
            "supabase\seeds\zz_test_gold_shop.sql",
            "scripts\gen_test_gold_shop",
            "bin\gen_test_gold_shop.exe",
            "internal\presentation\rtmp\handlers\shop\config_test.go"
        )
        foreach ($rel in $removePaths) {
            $p = Join-Path $RepoRoot $rel
            if (Test-Path $p) {
                Remove-Item -Path $p -Recurse -Force
                Write-Host "  Removed: $rel"
            }
        }
    }

    if (-not (Test-Path $DumpPath)) {
        throw "Shop table dump not found: $DumpPath"
    }

    Write-Host "[2/4] Resetting data.data_tbl_shop and data.data_tbl_shop_slot in PostgreSQL..."
    $clearSql = "BEGIN; DELETE FROM data.data_tbl_shop_slot; DELETE FROM data.data_tbl_shop; COMMIT;"
    $clearSql | docker exec -i supabase-db psql -v ON_ERROR_STOP=1 -U postgres -d postgres
    if ($LASTEXITCODE -ne 0) { throw "Failed to clear shop tables in PostgreSQL" }

    docker cp $DumpPath supabase-db:/tmp/pre_test_shop_tables.sql
    if ($LASTEXITCODE -ne 0) { throw "Failed to copy backup SQL to supabase-db container" }
    docker exec supabase-db psql -v ON_ERROR_STOP=1 -U postgres -d postgres -f /tmp/pre_test_shop_tables.sql | Out-Null
    $restoreExit = $LASTEXITCODE
    docker exec supabase-db rm -f /tmp/pre_test_shop_tables.sql
    if ($restoreExit -ne 0) { throw "Failed to restore shop tables from $DumpPath" }

    if (-not $SkipRebuild) {
        Write-Host "[3/4] Rebuilding bin\gameserver.exe and mcgame-server container..."
        $env:GOARCH = "amd64"
        go build -o bin\gameserver.exe ./cmd/gameserver
        if ($LASTEXITCODE -ne 0) { throw "go build failed with exit code $LASTEXITCODE" }
        docker compose -f docker\docker-compose.yml up -d --build mcgame-server
        if ($LASTEXITCODE -ne 0) { throw "docker compose rebuild mcgame-server failed" }
    } else {
        Write-Host "[3/4] Skipped rebuild (-SkipRebuild)."
    }

    Write-Host "[4/4] Verifying restored shop table counts..."
    docker exec -i supabase-db psql -U postgres -d postgres -c "SELECT 'data_tbl_shop' AS tbl, count(*) FROM data.data_tbl_shop UNION ALL SELECT 'data_tbl_shop_slot', count(*) FROM data.data_tbl_shop_slot;"
    Write-Host "Rollback completed successfully."
}
finally {
    Pop-Location
}
