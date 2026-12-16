$files = @("D:\MCG\temp\_swf_bus2_full\scripts\com\qeedoo\game\system\CallBack.as","D:\MCG\temp\_swf_bus2_full\scripts\com\qeedoo\game\system\CallBackGlobal.as")
$h = New-Object System.Collections.Generic.HashSet[string]
foreach($f in $files){ foreach($m in [regex]::Matches((Get-Content $f -Raw),[regex]'(?m)^\s*public function ([A-Za-z_]\w*)\s*\(')){ [void]$h.Add($m.Groups[1].Value) } }
"client callback handlers: $($h.Count)"
$h | Sort-Object | Set-Content D:\MCG\temp\_client_callbacks.txt -Encoding UTF8
$srv = Get-Content D:\MCG\temp\_callbacks.txt
$noHandler = $srv | Where-Object { -not $h.Contains($_) }
"srv callbacks without client handler: $($noHandler.Count)"
$noHandler | Sort-Object | Set-Content D:\MCG\temp\_callbacks_missing_client.txt -Encoding UTF8
$noHandler -join ', '
