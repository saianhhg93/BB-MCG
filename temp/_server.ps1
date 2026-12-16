$base = "D:\MCG\internal\presentation\rtmp\handlers"
$main = Get-Content D:\MCG\cmd\gameserver\main.go -Raw
$imp = [regex]::Matches($main,'"mcgame-server/internal/presentation/rtmp/handlers/([A-Za-z0-9_]+)"') | ForEach-Object { $_.Groups[1].Value } | Sort-Object -Unique
$names = New-Object System.Collections.Generic.HashSet[string]
$detail = New-Object System.Collections.Generic.List[object]
foreach($p in $imp){
  $dir = Join-Path $base $p
  foreach($f in (Get-ChildItem -LiteralPath $dir -Filter *.go -ErrorAction SilentlyContinue | Where-Object { $_.Name -notlike '*_test.go' })){
    $i=0
    foreach($ln in [System.IO.File]::ReadLines($f.FullName)){
      $i++
      foreach($m in [regex]::Matches($ln,'(?:\bRegister|\.Register|register)\s*\(\s*"([^"]+)"')){
        [void]$names.Add($m.Groups[1].Value)
        $detail.Add([pscustomobject]@{name=$m.Groups[1].Value;pkg=$p;file=$f.FullName.Replace($base+'\','');line=$i})
      }
    }
  }
}
# lotto route table
$routes = @(
 @{c='updateLottoBag';g='getLottoBag';s='getSingleItem';a='getAllItem';t='throwAllItem';o='lottoBagSort'},
 @{c='updateLotteryBag';g='getLotteryBag';s='getSingleLotteryItem';a='getAllLotteryItem';t='throwAllLotteryItem';o='lotteryBagSort'},
 @{c='updateLuckDrawBag';g='getLuckDrawBag';s='getSingleLuckDrawItem';a='getAllLuckDrawItem';t='throwAllLuckDrawItem';o='luckDrawBagSort'})
foreach($r in $routes){ foreach($k in @('g','s','a','t','o')){ [void]$names.Add($r[$k]); $detail.Add([pscustomobject]@{name=$r[$k];pkg='lotto';file='handler.go(route table)';line=0}) } }
# stub slice
foreach($m in [regex]::Matches((Get-Content (Join-Path $base 'stub\handler.go') -Raw),'"([A-Za-z_]\w*)"')){
  $v=$m.Groups[1].Value
  $names2 = $names
  if(-not ($v -match 'infrastructure|zap|rtmp')){
     [void]$names.Add($v); $detail.Add([pscustomobject]@{name=$v;pkg='stub';file='handler.go(slice)';line=0})
  }
}
$sorted = $names | Sort-Object
$sorted | Set-Content D:\MCG\temp\_server_names.txt -Encoding UTF8
$detail | Where-Object {$_.line -eq 0} | Group-Object name | ForEach-Object { "$($_.Name) <- $($_.Group[0].file)" } | Set-Content D:\MCG\temp\_server_helpers.txt -Encoding UTF8
"total registered: $($sorted.Count)"
