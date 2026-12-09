. "$PSScriptRoot\..\tools\winval.ps1"
$env:AXIOM_E2E_BIN = Join-Path $IsoPrefix 'axiom.exe'
$env:AXIOM_E2E_EXISTING = $GatlingSrc
$runner = Join-Path $P "native\windows-$NativeArch\run-native.ps1"
$r = Invoke-Logged 'W-NATIVE' $PS51 @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', $runner, '-RepoRoot', $AxiomClone) $P -Console
Save-Text "$E\native\runner-output.txt" @($r.Out, $r.Err, "exit=$($r.Exit)")
Copy-Item -Recurse -Force -LiteralPath (Join-Path $P "native\windows-$NativeArch\results") -Destination "$E\native\results"
$all = [ordered]@{}
Get-ChildItem -LiteralPath "$E\native\results" -Filter *.log | ForEach-Object { (Get-TestOutcomes $_.FullName).GetEnumerator() | ForEach-Object { $all[$_.Key] = $_.Value } }
Save-Json "$E\native\outcomes.json" $all
