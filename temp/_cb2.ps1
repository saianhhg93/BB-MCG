$j = Get-Content D:\MCG\temp\_missing_sites.json -Raw | ConvertFrom-Json
$srv = New-Object System.Collections.Generic.HashSet[string]
Get-Content D:\MCG\temp\_callbacks.txt | ForEach-Object { [void]$srv.Add($_) }
$ff = $j | Where-Object {$_.responder -eq ''}
"fire-and-forget sites: $($ff.Count)"
$res = New-Object System.Collections.Generic.List[object]
foreach($g in ($ff | Group-Object file)){
  $arr = @([System.IO.File]::ReadLines($g.Name))
  $fns = New-Object System.Collections.Generic.List[string]
  foreach($l in $arr){
    $m=[regex]::Match($l,'^\s*public function ((?:on|update|show|set|sync|init|fresh|refresh|add|del)[A-Za-z_]\w*)\s*\(\s*[^)]*:\s*Object')
    if($m.Success){ [void]$fns.Add($m.Groups[1].Value) }
  }
  $hit = $fns | Where-Object { $srv.Contains($_) } | Sort-Object -Unique
  $res.Add([pscustomobject]@{file=$g.Name;methods=(($g.Group | ForEach-Object {$_.name} | Sort-Object -Unique) -join ',');pushCandidates=($hit -join ',')}) | Out-Null
}
$res | Where-Object {$_.pushCandidates -ne ''} | ForEach-Object { "$([System.IO.Path]::GetFileNameWithoutExtension($_.file)) :: $($_.methods) => $($_.pushCandidates)" }
"--- classes with NO matching push callback: " + (($res | Where-Object {$_.pushCandidates -eq ''}).Count)
