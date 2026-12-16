param([string]$Csv,[string]$MissingFile,[string]$OutJson)
$missing = New-Object System.Collections.Generic.HashSet[string]
Get-Content $MissingFile | Where-Object {$_ -ne ''} | ForEach-Object { [void]$missing.Add($_) }
$rows = Import-Csv $Csv | Where-Object { $_.kind -ne 'D' -and $missing.Contains($_.name) }
$byFile = $rows | Group-Object file
$result = New-Object System.Collections.Generic.List[object]
foreach($g in $byFile){
  $arr = @([System.IO.File]::ReadLines($g.Name))
  $fnAt = @{}
  $clsAt = @{}
  $class=''
  $fn=''
  $fnLine=0
  for($k=0;$k -lt $arr.Count;$k++){
    $l=$arr[$k]
    if($l -match '^\s*(?:public\s+|internal\s+|final\s+)*(?:dynamic\s+)?class\s+([A-Za-z_]\w*)'){ $class=$Matches[1] }
    if($l -match '^\s*(?:public\s+|private\s+|protected\s+|internal\s+|override\s+|static\s+|final\s+)*function\s+([A-Za-z_$]\w*)\s*\('){ $fn=$Matches[1]; $fnLine=$k+1 }
    $fnAt[$k]=$fn
    $clsAt[$k]=$class
  }
  foreach($r in $g.Group){
    $idx = [int]$r.line - 1
    if($idx -lt 0 -or $idx -ge $arr.Count){continue}
    $stmt = $arr[$idx].Trim()
    $depth = ($stmt.ToCharArray() | Where-Object {$_ -eq '('}).Count - ($stmt.ToCharArray() | Where-Object {$_ -eq ')'}).Count
    $j = $idx
    while($depth -gt 0 -and $j -lt $arr.Count-1 -and $j -lt $idx+8){
      $j++; $stmt = $stmt + ' ' + $arr[$j].Trim()
      $depth += (($arr[$j].ToCharArray() | Where-Object {$_ -eq '('}).Count - ($arr[$j].ToCharArray() | Where-Object {$_ -eq ')'}).Count)
    }
    $resp = ''
    $rm = [regex]::Match($stmt,'Responder\s*\(\s*([^\)]*)\)')
    if($rm.Success){ $resp = $rm.Groups[1].Value.Trim() }
    $lo = [Math]::Max(0,$idx-20); $hi=[Math]::Min($arr.Count-1,$idx+20)
    $vn = New-Object System.Collections.Generic.List[string]
    for($q=$lo;$q -le $hi;$q++){ if($arr[$q] -match '[ăâđêôơưàáảãạằắẳẵặầấẩẫậèéẻẽẹềếểễệìíỉĩịòóỏõọồốổỗộờớởỡợùúủũụừứửữựỳýỷỹỵ]'){ $vn.Add(($arr[$q].Trim() -replace '\s+',' ')) } }
    $result.Add([pscustomobject]@{name=$r.name;kind=$r.kind;recv=$r.recv;file=$g.Name;line=[int]$r.line;class=$clsAt[$idx];func=$fnAt[$idx];stmt=$stmt;responder=$resp;vietnamese=($vn -join ' | ')}) | Out-Null
  }
}
$result | ConvertTo-Json -Depth 4 | Set-Content $OutJson -Encoding UTF8
"sites: $($result.Count)"
