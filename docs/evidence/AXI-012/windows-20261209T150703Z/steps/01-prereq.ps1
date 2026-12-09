. "$PSScriptRoot\..\tools\winval.ps1"
# V0-ENV
Save-Json "$E\machine.json" (Get-MachineInfo)
# V0-INTEGRITY
Save-Json "$E\integrity-before.json" (Test-PackageIntegrity)
# V0-UNBLOCK
$zoneBefore = @(Get-ChildItem -LiteralPath $P -Recurse -File | Where-Object { Get-Item -LiteralPath $_.FullName -Stream 'Zone.Identifier' -ErrorAction SilentlyContinue } | ForEach-Object { $_.FullName.Substring($P.Length + 1) })
Get-ChildItem -LiteralPath $P -Recurse -File | Unblock-File
$zoneAfter = @(Get-ChildItem -LiteralPath $P -Recurse -File | Where-Object { Get-Item -LiteralPath $_.FullName -Stream 'Zone.Identifier' -ErrorAction SilentlyContinue } | ForEach-Object { $_.FullName.Substring($P.Length + 1) })
Save-Json "$E\unblock.json" ([ordered]@{ ZoneIdentifierBefore = $zoneBefore; ZoneIdentifierAfter = $zoneAfter; IntegrityAfterUnblock = (Test-PackageIntegrity) })
# V0-BUNDLE
Save-Json "$E\bundle-heads.json" (Test-BundleHeads)
# CodeIntegrity events (unprivileged read, if allowed)
try {
    $ev = @(Get-WinEvent -LogName 'Microsoft-Windows-CodeIntegrity/Operational' -MaxEvents 20 -ErrorAction Stop | Select-Object TimeCreated, Id, LevelDisplayName, Message)
    Save-Json "$E\codeintegrity-before.json" $ev
} catch { Save-Text "$E\codeintegrity-before.txt" "not readable: $($_.Exception.Message)" }
