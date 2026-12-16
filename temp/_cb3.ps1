$j = Get-Content D:\MCG\temp\_missing_sites.json -Raw | ConvertFrom-Json
$srvCb = New-Object System.Collections.Generic.HashSet[string]
Get-Content D:\MCG\temp\_callbacks.txt | ForEach-Object { [void]$srvCb.Add($_) }
$clCb = New-Object System.Collections.Generic.HashSet[string]
Get-Content D:\MCG\temp\_client_callbacks.txt | ForEach-Object { [void]$clCb.Add($_) }
$rows = New-Object System.Collections.Generic.List[object]
foreach($g in ($j | Group-Object name)){
  $m = $g.Name
  $cap = $m.Substring(0,1).ToUpper() + $m.Substring(1)
  $cands = @("on$cap","update$cap","set$cap","show$cap","sync$cap","init$cap","fresh$cap","refresh$cap","add$cap","del$cap")
  $hitSrv = $cands | Where-Object { $srvCb.Contains($_) }
  $hitCli = $cands | Where-Object { $clCb.Contains($_) }
  $rows.Add([pscustomobject]@{method=$m;sites=$g.Count;hasResponder=(($g.Group | Where-Object {$_.responder -ne ''}).Count);cand=($cands[0..2] -join '/');srv=($hitSrv -join ',');cli=($hitCli -join ',')}) | Out-Null
}
"methods with server-pushed name per convention: " + (($rows | Where-Object {$_.srv -ne ''}).Count)
$rows | Where-Object {$_.srv -ne ''} | Format-Table method,sites,hasResponder,srv -AutoSize | Out-String -Width 160
"methods where convention name exists client-side but NOT server-pushed: " + (($rows | Where-Object {$_.cli -ne '' -and $_.srv -eq ''}).Count)
($rows | Where-Object {$_.cli -ne '' -and $_.srv -eq ''} | ForEach-Object { "$($_.method) -> $($_.cli)" }) -join '; '
