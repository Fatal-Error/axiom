. "$PSScriptRoot\..\tools\winval.ps1"
# Round B: user PATH with a single entry (P1 regression). V012-PATH-RESTORED always runs (finally).
$A = "$E\AXI-012"
try {
    Set-UserPathRaw $SingleEntryPath 'ExpandString'
    Save-Json "$A\V012-B-path-set.json" (Get-UserPathRaw)
    # V012-B-INSTALL
    $r = Invoke-Installer V012-B-INSTALL @('-AddToPath')
    Save-Json "$A\V012-B-INSTALL.json" ([ordered]@{ Result = $r; InstalledHash = (Get-InstalledHash); DistHash = (Get-DistHash); Leftovers = @(Get-InstallLeftovers) })
    # V012-B-PATH
    $u = Get-UserPathRaw
    Save-Json "$A\V012-B-PATH.json" ([ordered]@{ Kind = $u.Kind; Raw = $u.Raw; Expected = "$SingleEntryPath;$Prefix"; Match = ($u.Raw -ceq "$SingleEntryPath;$Prefix") })
    # V012-B-NEWTERM
    Save-Json "$A\V012-B-NEWTERM.json" (Test-NewTerminal V012-B-NEWTERM)
    # V012-B-UNINSTALL
    $r = Invoke-Installer V012-B-UNINSTALL @('-Uninstall')
    $u = Get-UserPathRaw
    Save-Json "$A\V012-B-UNINSTALL.json" ([ordered]@{ Result = $r; Kind = $u.Kind; Raw = $u.Raw; Expected = $SingleEntryPath; Match = ($u.Raw -ceq $SingleEntryPath)
                                                      PrefixExists = (Test-Path -LiteralPath $Prefix) })
} catch {
    Save-Text "$A\V012-B-error.txt" "$($_ | Out-String)"
    Save-Json "$A\cleanup.json" (Invoke-V012Cleanup)
} finally {
    # V012-PATH-RESTORED
    Save-Json "$A\path-restored.json" (Restore-UserPath)
}
