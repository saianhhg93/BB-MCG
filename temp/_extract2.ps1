param([string]$Root,[string]$Out)
$block = @('call','connect','close','nc','info','appCode','showAlert','kickCode','callProperty','setProperty','getProperty','deleteProperty','hasProperty','toString','valueOf','addEventListener','removeEventListener','length')
# any receiver chain ending in remote/global (covers _core.remote, _loc2_.remote, this.remote, RemoteNc.remote)
$rxLit = [regex]'((?:\b[A-Za-z_]\w*\s*\.\s*)*(?:remote|global))\s*\.\s*call\s*\(\s*(?:"([^"]*)"|''([^'']*)'')'
$rxMem = [regex]'((?:\b[A-Za-z_]\w*\s*\.\s*)*(?:remote|global))\s*\.\s*([A-Za-z_]\w*)\s*\('
$rxDyn = [regex]'((?:\b[A-Za-z_]\w*\s*\.\s*)*(?:remote|global))\s*\.\s*call\s*\(\s*([^"''\)\s][^,\)]*)'
$rows = New-Object System.Collections.Generic.List[object]
$seen = New-Object 'System.Collections.Generic.HashSet[string]'
foreach($f in (Get-ChildItem -LiteralPath $Root -Recurse -Filter *.as)){
  $i=0
  foreach($ln in [System.IO.File]::ReadLines($f.FullName)){
    $i++
    if($ln.Length -gt 800){ continue }
    foreach($m in $rxLit.Matches($ln)){
      $recv = ($m.Groups[1].Value -replace '\s','')
      $name = if($m.Groups[2].Success -and $m.Groups[2].Value -ne ''){$m.Groups[2].Value}else{$m.Groups[3].Value}
      if(-not $seen.Add("$($f.FullName)|$i|L|$name")){continue}
      $rows.Add([pscustomobject]@{kind='L';recv=$recv;name=$name;file=$f.FullName;line=$i;expr=$m.Value}) | Out-Null
    }
    foreach($m in $rxDyn.Matches($ln)){
      $recv = ($m.Groups[1].Value -replace '\s','')
      if(-not $seen.Add("$($f.FullName)|$i|D")){continue}
      $rows.Add([pscustomobject]@{kind='D';recv=$recv;name='<dynamic>';file=$f.FullName;line=$i;expr=$ln.Trim()}) | Out-Null
    }
    foreach($m in $rxMem.Matches($ln)){
      $recv = ($m.Groups[1].Value -replace '\s','')
      $name=$m.Groups[2].Value
      if($block -contains $name){continue}
      if(-not $seen.Add("$($f.FullName)|$i|M|$name")){continue}
      $rows.Add([pscustomobject]@{kind='M';recv=$recv;name=$name;file=$f.FullName;line=$i;expr=$m.Value}) | Out-Null
    }
  }
}
$rows | Export-Csv -LiteralPath $Out -NoTypeInformation -Encoding UTF8
"rows: $($rows.Count)  distinct names: " + (($rows | Where-Object {$_.kind -ne 'D'} | Group-Object name).Count)
$rows | Group-Object kind | Select-Object Name,Count | Out-String
