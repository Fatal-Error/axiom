. "$PSScriptRoot\..\tools\winval.ps1"
# Diagnostica aggiuntiva (non prevista dal protocollo, non sostituisce alcun controllo):
# delimita il FAIL di V012-A-INSTALL (-Dist di default risolto nella directory corrente).
# Scrive solo in $W e $E. Nessun -AddToPath, prefisso isolato, cwd = $W (non il clone).
$A = "$E\AXI-012"
$probeDir = Join-Path $W 'diag-psscriptroot'
New-Item -ItemType Directory -Force -Path $probeDir | Out-Null
Save-Text "$probeDir\probe-cmdletbinding.ps1" @('[CmdletBinding()]', 'param([string]$Dist = $PSScriptRoot)', '"param-default=[$Dist] body=[$PSScriptRoot]"')
Save-Text "$probeDir\probe-plain.ps1" @('param([string]$Dist = $PSScriptRoot)', '"param-default=[$Dist] body=[$PSScriptRoot]"')
$p1 = Invoke-Logged 'DIAG-PSSCRIPTROOT-PS51-CMDLETBINDING' $PS51 @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', "$probeDir\probe-cmdletbinding.ps1") $env:SystemRoot -Console
$p2 = Invoke-Logged 'DIAG-PSSCRIPTROOT-PS51-PLAIN' $PS51 @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', "$probeDir\probe-plain.ps1") $env:SystemRoot -Console
$pwsh = (Get-Command pwsh -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1).Source
$p3 = $null; $i3 = $null
if ($pwsh) {
    $p3 = Invoke-Logged 'DIAG-PSSCRIPTROOT-PWSH' $pwsh @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', "$probeDir\probe-cmdletbinding.ps1") $env:SystemRoot -Console
}
# Installer con -Dist esplicito, prefisso isolato
$diagPrefix = Join-Path $W 'diag-prefix'
$i1 = Invoke-Logged 'DIAG-INSTALL-EXPLICIT-DIST' $PS51 @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', (Join-Path $D 'install.ps1'), '-Dist', $D, '-Prefix', $diagPrefix) $W -Console
$h = if (Test-Path -LiteralPath "$diagPrefix\axiom.exe") { (Get-FileHash -LiteralPath "$diagPrefix\axiom.exe" -Algorithm SHA256).Hash.ToLowerInvariant() } else { $null }
$i2 = Invoke-Logged 'DIAG-UNINSTALL-EXPLICIT-PREFIX' $PS51 @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', (Join-Path $D 'install.ps1'), '-Uninstall', '-Prefix', $diagPrefix) $W -Console
# Installer di default invocato con cwd = cartella dist (conferma che -Dist segue la cwd); prefisso isolato
$diagPrefix2 = Join-Path $W 'diag-prefix-cwd'
$i4 = Invoke-Logged 'DIAG-INSTALL-DEFAULT-DIST-CWD-IS-DIST' $PS51 @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', (Join-Path $D 'install.ps1'), '-Prefix', $diagPrefix2) $D -Console
$i5 = Invoke-Logged 'DIAG-UNINSTALL-DEFAULT-DIST-CWD-IS-DIST' $PS51 @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', (Join-Path $D 'install.ps1'), '-Uninstall', '-Prefix', $diagPrefix2) $W -Console
Save-Json "$A\DIAG-dist-default.json" ([ordered]@{
    PS51_CmdletBinding = $p1; PS51_Plain = $p2; Pwsh = $p3; PwshPath = $pwsh
    InstallExplicitDist = $i1; InstalledHash = $h; DistHash = (Get-DistHash); UninstallExplicitPrefix = $i2
    DiagPrefixRemoved = -not (Test-Path -LiteralPath $diagPrefix)
    InstallDefaultDistFromDistCwd = $i4; UninstallDefaultDistFromDistCwd = $i5
    UserPathUnchanged = ((Get-UserPathRaw).Raw -ceq (Get-UserPathBackup).Raw) })
Get-Content -LiteralPath "$A\DIAG-dist-default.json" -Raw
