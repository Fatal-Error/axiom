. "$PSScriptRoot\..\tools\winval.ps1"
Save-Json "$E\machine.json" (Get-MachineInfo)
Save-Json "$E\integrity-before.json" (Test-PackageIntegrity)
Get-ChildItem -LiteralPath $P -Recurse -File | Unblock-File
Save-Json "$E\bundle-heads.json" (Test-BundleHeads)
Get-Content -LiteralPath "$E\machine.json" -Raw
Get-Content -LiteralPath "$E\integrity-before.json" -Raw
Get-Content -LiteralPath "$E\bundle-heads.json" -Raw
