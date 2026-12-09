. "$PSScriptRoot\..\tools\winval.ps1"
# Round A, current user PATH: from V012-A-INSTALL to V012-FOREIGN (V012-ELEVATED and the uninstalls follow in 21b).
$A = "$E\AXI-012"
$orig = Get-PathEntries (Get-UserPathBackup).Raw
$distHash = Get-DistHash
function State { [ordered]@{ InstalledHash = (Get-InstalledHash); DistHash = $distHash; Leftovers = @(Get-InstallLeftovers); PrefixExists = (Test-Path -LiteralPath $Prefix) } }
function PathState {
    $u = Get-UserPathRaw; $ent = Get-PathEntries $u.Raw
    [ordered]@{ Kind = $u.Kind; Raw = $u.Raw
                EntriesEqualOriginalPlusPrefix = ((Join-Entries $ent) -ceq (Join-Entries (@($orig) + $Prefix)))
                PrefixCount = @($ent | Where-Object { $_.TrimEnd('\') -eq $Prefix }).Count }
}

# V012-A-INSTALL
$r = Invoke-Installer V012-A-INSTALL @('-AddToPath')
Save-Json "$A\V012-A-INSTALL.json" ([ordered]@{ Result = $r; State = (State) })

# V012-A-PATH
Save-Json "$A\V012-A-PATH.json" (PathState)

# V012-A-NEWTERM
Save-Json "$A\V012-A-NEWTERM.json" (Test-NewTerminal V012-A-NEWTERM)

# V012-A-REINSTALL
$r = Invoke-Installer V012-A-REINSTALL @('-AddToPath')
Save-Json "$A\V012-A-REINSTALL.json" ([ordered]@{ Result = $r; State = (State); Path = (PathState) })

# V012-TAMPER
Copy-Item -Recurse -LiteralPath $D -Destination "$W\dist-tampered"
Add-Content -LiteralPath "$W\dist-tampered\windows-$NativeArch\axiom.exe" -Value 'x' -NoNewline
$th = (Get-FileHash -LiteralPath "$W\dist-tampered\windows-$NativeArch\axiom.exe" -Algorithm SHA256).Hash.ToLowerInvariant()
$r = Invoke-Installer V012-TAMPER @() "$W\dist-tampered"
Save-Json "$A\V012-TAMPER.json" ([ordered]@{ TamperedHash = $th; Result = $r; State = (State) })

# V012-REL-PREFIX
$r = Invoke-Installer V012-REL-PREFIX @('-Prefix', 'rel\axiom')
Save-Json "$A\V012-REL-PREFIX.json" ([ordered]@{ Result = $r; RelDirInClone = (Test-Path -LiteralPath (Join-Path $Clone 'rel')) })

# V012-FOREIGN
Save-Text "$W\foreign\axiom.exe" 'not axiom'
$fh0 = (Get-FileHash -LiteralPath "$W\foreign\axiom.exe" -Algorithm SHA256).Hash.ToLowerInvariant()
$ri = Invoke-Installer V012-FOREIGN-INSTALL @('-Prefix', "$W\foreign")
$ru = Invoke-Installer V012-FOREIGN-UNINSTALL @('-Uninstall', '-Prefix', "$W\foreign")
$fh1 = (Get-FileHash -LiteralPath "$W\foreign\axiom.exe" -Algorithm SHA256).Hash.ToLowerInvariant()
Save-Json "$A\V012-FOREIGN.json" ([ordered]@{ HashBefore = $fh0; Install = $ri; Uninstall = $ru; HashAfter = $fh1; Unchanged = ($fh0 -eq $fh1)
                                              ForeignDirFiles = @(Get-ChildItem -LiteralPath "$W\foreign" -Force | ForEach-Object { $_.Name }) })
