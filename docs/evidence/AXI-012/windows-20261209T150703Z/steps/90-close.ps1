. "$PSScriptRoot\..\tools\winval.ps1"
Save-Json "$E\integrity-after.json" (Test-PackageIntegrity)
Save-Json "$E\final-state.json" ([ordered]@{ prefix_exists = (Test-Path -LiteralPath $Prefix); user_path = (Get-UserPathRaw) })
if (Test-Path -LiteralPath (Join-Path $Backup 'user-path-backup.json')) { "backup retired: $(Close-UserPathBackup)" }
# CodeIntegrity events after the run (unprivileged read, if allowed)
try {
    $ev = @(Get-WinEvent -LogName 'Microsoft-Windows-CodeIntegrity/Operational' -MaxEvents 20 -ErrorAction Stop | Select-Object TimeCreated, Id, LevelDisplayName, Message)
    Save-Json "$E\codeintegrity-after.json" $ev
} catch { Save-Text "$E\codeintegrity-after.txt" "not readable: $($_.Exception.Message)" }
