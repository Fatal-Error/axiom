. "$PSScriptRoot\..\tools\winval.ps1"
Save-Text "$E\AXI-012\repo-after.txt" @(Get-TreeSnapshot "$W\axiom-73882c7")
Save-Text "$E\AXI-012\git-status-after.txt" @(& $Git -C "$W\axiom-73882c7" status --porcelain --ignored)
$d1 = @(Compare-Object -CaseSensitive @(Get-Content "$E\AXI-012\repo-before.txt") @(Get-Content "$E\AXI-012\repo-after.txt"))
$d2 = @(Compare-Object -CaseSensitive @(Get-Content "$E\AXI-012\git-status-before.txt") @(Get-Content "$E\AXI-012\git-status-after.txt"))
Save-Text "$E\AXI-012\repo-diff.txt" @($d1 + $d2 | ForEach-Object { "$($_.SideIndicator) $($_.InputObject)" })
"repo-diff lines: $(@(Get-Content "$E\AXI-012\repo-diff.txt" | Where-Object { $_ }).Count)"
Get-Content "$E\AXI-012\repo-diff.txt"
