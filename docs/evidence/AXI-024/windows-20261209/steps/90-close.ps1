. "$PSScriptRoot\..\tools\winval.ps1"
Save-Json "$E\integrity-after.json" (Test-PackageIntegrity)
Save-Json "$E\final-state.json" ([ordered]@{ prefix_exists = (Test-Path -LiteralPath $Prefix); user_path = (Get-UserPathRaw) })
if (Test-Path -LiteralPath (Join-Path $Backup 'user-path-backup.json')) { "backup retired: $(Close-UserPathBackup)" }
Get-Content -LiteralPath "$E\integrity-after.json" -Raw
"prefix_exists=$(Test-Path -LiteralPath $Prefix)"
