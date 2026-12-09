. "$PSScriptRoot\..\tools\winval.ps1"
$A = "$E\AXI-012"
# V012-ELEVATED: output pasted by the owner from an elevated Windows PowerShell (run by the owner, not by the agent).
Save-Text "$A\elevated-output.txt" @(
    'PS C:\WINDOWS\system32> powershell -NoProfile -ExecutionPolicy Bypass -File "C:\Users\<user>\Downloads\axiom-windows-validation-20261209-axi012\dist\axiom-73a5de1bdf13\install.ps1"; "exit=$LASTEXITCODE"'
    'ERROR: refusing to run elevated: Axiom installs per user (pass -AllowAdmin to override)'
    'exit=2'
    'PS C:\WINDOWS\system32>'
)
$elevStateAfter = [ordered]@{ InstalledHash = (Get-InstalledHash); DistHash = (Get-DistHash); Leftovers = @(Get-InstallLeftovers) }
Save-Json "$A\V012-ELEVATED-state-after.json" $elevStateAfter

$b = Get-UserPathBackup
$orig = Get-PathEntries $b.Raw
function PathState {
    $u = Get-UserPathRaw; $ent = Get-PathEntries $u.Raw
    [ordered]@{ Kind = $u.Kind; Raw = $u.Raw
                EntriesEqualOriginal = ((Join-Entries $ent) -ceq (Join-Entries $orig))
                RawEqualOriginal = (($u.Kind -eq $b.Kind) -and ($u.Raw -ceq $b.Raw))
                PrefixCount = @($ent | Where-Object { $_.TrimEnd('\') -eq $Prefix }).Count }
}
# V012-A-UNINSTALL
$r = Invoke-Installer V012-A-UNINSTALL @('-Uninstall')
$p1 = PathState
Save-Json "$A\V012-A-UNINSTALL.json" ([ordered]@{ Result = $r; PrefixExists = (Test-Path -LiteralPath $Prefix); Path = $p1 })
# V012-A-UNINSTALL-AGAIN
$r = Invoke-Installer V012-A-UNINSTALL-AGAIN @('-Uninstall')
$p2 = PathState
Save-Json "$A\V012-A-UNINSTALL-AGAIN.json" ([ordered]@{ Result = $r; PrefixExists = (Test-Path -LiteralPath $Prefix)
                                                        PathUnchanged = (($p2.Kind -eq $p1.Kind) -and ($p2.Raw -ceq $p1.Raw)); Path = $p2 })
