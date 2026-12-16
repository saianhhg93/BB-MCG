$main = Get-Content D:\MCG\cmd\gameserver\main.go -Raw
$imp = [regex]::Matches($main,'"mcgame-server/internal/presentation/rtmp/handlers/([A-Za-z0-9_]+)"') | ForEach-Object { $_.Groups[1].Value } | Sort-Object -Unique
"imported packages: $($imp.Count)"
$imp -join ", "
