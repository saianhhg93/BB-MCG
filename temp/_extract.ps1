param([string]$Root,[string]$Out)
$block = @('call','connect','close','nc','info','appCode','showAlert','kickCode','callProperty','setProperty','getProperty','deleteProperty','hasProperty','toString','valueOf','addEventListener','removeEventListener')
$rxLit = [regex]'(?<![A-Za-z0-9_$])(remote|global)\s*\.\s*call\s*\(\s*(?:"([^"]*)"|''([^'']*)'')'
$rxMem = [regex]'(?<![A-Za-z0-9_$])(remote|global)\s*\.\s*([A-Za-z_]\w*)\s*\('
$rows = New-Object System.Collections.Generic.List[object]
$files = Get-ChildItem -LiteralPath $Root -Recurse -Filter *.as
foreach($f in $files){
  $i=0
  foreach($ln in [System.IO.File]::ReadLines($f.FullName)){
    $i++
    if($ln.Length -gt 800){ continue }
    foreach($m in $rxLit.Matches($ln)){
      $name = if($m.Groups[2].Success -and $m.Groups[2].Value -ne ''){$m.Groups[2].Value}else{$m.Groups[3].Value}
      $rows.Add([pscustomobject]@{kind='lit';name=$name;file=$f.FullName;line=$i;expr=$m.Value}) | Out-Null
    }
    foreach($m in $rxMem.Matches($ln)){
      $name=$m.Groups[2].Value
      if($block -contains $name){continue}
      $rows.Add([pscustomobject]@{kind='mem';name=$name;file=$f.FullName;line=$i;expr=$m.Value}) | Out-Null
    }
  }
}
$rows | Export-Csv -LiteralPath $Out -NoTypeInformation -Encoding UTF8
"rows: $($rows.Count)"
"distinct: " + (($rows | Group-Object name).Count)
