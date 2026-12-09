. "$PSScriptRoot\..\tools\winval.ps1"
$A = "$E\AXI-012"
# V012-ELEVATED: output riportato dal proprietario (PowerShell amministratore, cwd C:\WINDOWS\system32)
Save-Text "$A\elevated-output.txt" @(
  'PS C:\WINDOWS\system32> powershell -NoProfile -ExecutionPolicy Bypass -File "C:\Users\<user>\Downloads\axiom-windows-validation-20261208\dist\axiom-73882c7f00d2\install.ps1"; "exit=$LASTEXITCODE"',
  'ERROR: refusing to run elevated: Axiom installs per user (pass -AllowAdmin to override)',
  'exit=2')
$orig = Get-PathEntries (Get-UserPathBackup).Raw
# V012-A-UNINSTALL
$r = Invoke-Installer V012-A-UNINSTALL @('-Uninstall')
$p = Get-UserPathRaw
Save-Json "$A\V012-A-UNINSTALL.json" ([ordered]@{ Result = $r; PrefixExists = (Test-Path -LiteralPath $Prefix); Path = $p
    EntriesMatchOriginal = ((Join-Entries (Get-PathEntries $p.Raw)) -ceq (Join-Entries $orig)); RawMatchOriginal = ($p.Raw -ceq (Get-UserPathBackup).Raw) })
# V012-A-UNINSTALL-AGAIN
$before = Get-UserPathRaw
$r = Invoke-Installer V012-A-UNINSTALL-AGAIN @('-Uninstall')
$p = Get-UserPathRaw
Save-Json "$A\V012-A-UNINSTALL-AGAIN.json" ([ordered]@{ Result = $r; PrefixExists = (Test-Path -LiteralPath $Prefix)
    PathUnchanged = (($p.Raw -ceq $before.Raw) -and ($p.Kind -eq $before.Kind)) })
foreach ($f in 'V012-A-UNINSTALL', 'V012-A-UNINSTALL-AGAIN') { "===== $f"; Get-Content -LiteralPath "$A\$f.json" -Raw }
