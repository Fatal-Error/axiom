. "$PSScriptRoot\..\tools\winval.ps1"
New-Item -ItemType Directory -Force -Path "$E\AXI-012" | Out-Null
Save-Json "$E\AXI-012\clone.json" (New-Clone 'axiom-73882c7' $C012)
Save-UserPathBackup | Out-Null
Save-Text "$E\AXI-012\repo-before.txt" @(Get-TreeSnapshot "$W\axiom-73882c7")
Save-Text "$E\AXI-012\git-status-before.txt" @(& $Git -C "$W\axiom-73882c7" status --porcelain --ignored)
Get-Content -LiteralPath "$E\AXI-012\clone.json" -Raw
Get-Content -LiteralPath "$E\AXI-012\user-path-backup.json" -Raw
"distHash=$(Get-DistHash)"
