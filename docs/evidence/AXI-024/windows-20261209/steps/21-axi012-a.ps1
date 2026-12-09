. "$PSScriptRoot\..\tools\winval.ps1"
# Giro A (fino a V012-ELEVATED escluso). Ogni controllo salva esito grezzo e verifiche in $E\AXI-012\<ID>.json
$A = "$E\AXI-012"
$orig = Get-PathEntries (Get-UserPathBackup).Raw
$dist = Get-DistHash
function Count-Prefix($raw) { @(Get-PathEntries $raw | Where-Object { $_.TrimEnd('\') -eq $Prefix }).Count }

# V012-A-INSTALL
$r = Invoke-Installer V012-A-INSTALL @('-AddToPath')
Save-Json "$A\V012-A-INSTALL.json" ([ordered]@{ Result = $r; InstalledHash = (Get-InstalledHash); DistHash = $dist; Leftovers = @(Get-InstallLeftovers) })

# V012-A-PATH
$p = Get-UserPathRaw
$exp = @($orig) + $Prefix
Save-Json "$A\V012-A-PATH.json" ([ordered]@{ Path = $p; Entries = @(Get-PathEntries $p.Raw); ExpectedEntries = $exp
    EntriesMatch = ((Join-Entries (Get-PathEntries $p.Raw)) -ceq (Join-Entries $exp)); PrefixCount = (Count-Prefix $p.Raw) })

# V012-A-NEWTERM
Save-Json "$A\V012-A-NEWTERM.json" (Test-NewTerminal V012-A-NEWTERM)

# V012-A-REINSTALL
$r = Invoke-Installer V012-A-REINSTALL @('-AddToPath')
$p = Get-UserPathRaw
Save-Json "$A\V012-A-REINSTALL.json" ([ordered]@{ Result = $r; InstalledHash = (Get-InstalledHash); DistHash = $dist; Leftovers = @(Get-InstallLeftovers)
    PrefixCount = (Count-Prefix $p.Raw); EntriesUnchanged = ((Join-Entries (Get-PathEntries $p.Raw)) -ceq (Join-Entries $exp)) })

# V012-TAMPER
Copy-Item -Recurse -LiteralPath $D -Destination "$W\dist-tampered"
Add-Content -LiteralPath "$W\dist-tampered\windows-$NativeArch\axiom.exe" -Value 'x' -NoNewline
$r = Invoke-Installer V012-TAMPER @() "$W\dist-tampered"
Save-Json "$A\V012-TAMPER.json" ([ordered]@{ Result = $r; TamperedHash = (Get-FileHash -LiteralPath "$W\dist-tampered\windows-$NativeArch\axiom.exe" -Algorithm SHA256).Hash.ToLowerInvariant()
    InstalledHash = (Get-InstalledHash); DistHash = $dist; Leftovers = @(Get-InstallLeftovers) })

# V012-REL-PREFIX
$r = Invoke-Installer V012-REL-PREFIX @('-Prefix', 'rel\axiom')
Save-Json "$A\V012-REL-PREFIX.json" ([ordered]@{ Result = $r; RelDirExists = (Test-Path -LiteralPath "$W\axiom-73882c7\rel") })

# V012-FOREIGN
Save-Text "$W\foreign\axiom.exe" 'not axiom'
$h0 = (Get-FileHash -LiteralPath "$W\foreign\axiom.exe" -Algorithm SHA256).Hash.ToLowerInvariant()
$r1 = Invoke-Installer V012-FOREIGN-INSTALL @('-Prefix', "$W\foreign")
$h1 = (Get-FileHash -LiteralPath "$W\foreign\axiom.exe" -Algorithm SHA256).Hash.ToLowerInvariant()
$r2 = Invoke-Installer V012-FOREIGN-UNINSTALL @('-Uninstall', '-Prefix', "$W\foreign")
$h2 = (Get-FileHash -LiteralPath "$W\foreign\axiom.exe" -Algorithm SHA256).Hash.ToLowerInvariant()
Save-Json "$A\V012-FOREIGN.json" ([ordered]@{ Install = $r1; Uninstall = $r2; HashBefore = $h0; HashAfterInstall = $h1; HashAfterUninstall = $h2
    Unchanged = (($h0 -eq $h1) -and ($h0 -eq $h2)); ForeignDirFiles = @(Get-ChildItem -LiteralPath "$W\foreign" -Force | ForEach-Object { $_.Name }) })

foreach ($f in 'V012-A-INSTALL', 'V012-A-PATH', 'V012-A-NEWTERM', 'V012-A-REINSTALL', 'V012-TAMPER', 'V012-REL-PREFIX', 'V012-FOREIGN') {
    "===== $f"; Get-Content -LiteralPath "$A\$f.json" -Raw
}
