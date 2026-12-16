$d = Get-Content D:\MCG\internal\infrastructure\rtmp\dispatcher.go -Raw
$quiet = [regex]::Matches($d,'"([A-Za-z_]\w*)"\s*:\s*(?:true|false)') | ForEach-Object { $_.Groups[1].Value } | Sort-Object -Unique
$rate = [regex]::Matches($d,'d\.rateLimits\["([^"]+)"\]') | ForEach-Object { $_.Groups[1].Value } | Sort-Object -Unique
$srv = Get-Content D:\MCG\temp\_server_names.txt
"quiet entries: $($quiet.Count)"
"quiet but NOT registered: " + (($quiet | Where-Object { $srv -cnotcontains $_ }).Count)
($quiet | Where-Object { $srv -cnotcontains $_ }) -join ', '
"---"
"rate-limited but NOT registered: " + (($rate | Where-Object { $srv -cnotcontains $_ }).Count)
($rate | Where-Object { $srv -cnotcontains $_ }) -join ', '
