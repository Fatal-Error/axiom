. "$PSScriptRoot\..\tools\winval.ps1"
$u = Invoke-Logged 'W028-UNINSTALL' $PS51 @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', (Join-Path $D 'install.ps1'), '-Uninstall', '-Prefix', $IsoPrefix) $W -Console
Save-Json "$E\cli\uninstall.json" ([ordered]@{ Exit = $u.Exit; Out = $u.Out; Err = $u.Err; prefix_removed = -not (Test-Path -LiteralPath $IsoPrefix) })
