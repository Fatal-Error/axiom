. "$PSScriptRoot\..\tools\winval.ps1"
$A = "$E\AXI-012"
try {
    Set-UserPathRaw $SingleEntryPath 'ExpandString'
    Save-Json "$A\V012-B-PATH-SET.json" (Get-UserPathRaw)
    # V012-B-INSTALL
    $r = Invoke-Installer V012-B-INSTALL @('-AddToPath')
    Save-Json "$A\V012-B-INSTALL.json" ([ordered]@{ Result = $r; InstalledHash = (Get-InstalledHash); DistHash = (Get-DistHash); Leftovers = @(Get-InstallLeftovers) })
    # V012-B-PATH
    $p = Get-UserPathRaw
    Save-Json "$A\V012-B-PATH.json" ([ordered]@{ Path = $p; Expected = "$SingleEntryPath;$Prefix"; RawMatch = ($p.Raw -ceq "$SingleEntryPath;$Prefix"); KindOk = ($p.Kind -eq 'ExpandString') })
    # V012-B-NEWTERM
    Save-Json "$A\V012-B-NEWTERM.json" (Test-NewTerminal V012-B-NEWTERM)
    # V012-B-UNINSTALL
    $r = Invoke-Installer V012-B-UNINSTALL @('-Uninstall')
    $p = Get-UserPathRaw
    Save-Json "$A\V012-B-UNINSTALL.json" ([ordered]@{ Result = $r; Path = $p; RawMatch = ($p.Raw -ceq $SingleEntryPath); PrefixExists = (Test-Path -LiteralPath $Prefix) })
} finally {
    # V012-PATH-RESTORED: sempre
    if ((Test-Path -LiteralPath $Prefix) -or -not (Test-PathIsOurs)) { Save-Json "$A\cleanup.json" (Invoke-V012Cleanup) }
    Save-Json "$A\path-restored.json" (Restore-UserPath)
}
foreach ($f in 'V012-B-PATH-SET', 'V012-B-INSTALL', 'V012-B-PATH', 'V012-B-NEWTERM', 'V012-B-UNINSTALL', 'path-restored') { "===== $f"; Get-Content -LiteralPath "$A\$f.json" -Raw }
