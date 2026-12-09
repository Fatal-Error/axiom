. "$PSScriptRoot\..\tools\winval.ps1"
New-Item -ItemType Directory -Force -Path "$E\AXI-012" | Out-Null
Save-Json "$E\AXI-012\clone.json" (New-Clone 'axiom-73a5de1' $C012)
Save-UserPathBackup | Out-Null
Save-Text "$E\AXI-012\repo-before.txt" @(Get-TreeSnapshot "$W\axiom-73a5de1")
Save-Text "$E\AXI-012\git-status-before.txt" @(& $Git -C "$W\axiom-73a5de1" status --porcelain --ignored)
