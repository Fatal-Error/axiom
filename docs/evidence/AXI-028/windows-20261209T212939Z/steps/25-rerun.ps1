. "$PSScriptRoot\..\tools\winval.ps1"
$env:AXIOM_E2E_BIN = Join-Path $IsoPrefix 'axiom.exe'
$env:AXIOM_E2E_EXISTING = $GatlingSrc
$bin = Join-Path $P "native\windows-$NativeArch\bin"
$a = Invoke-Logged 'W027-RERUN' (Join-Path $bin 'axiom-internal-project.test.exe') @('-test.v', '-test.count=20', '-test.run', '^TestInitPartialFailureRollsBack$') (Join-Path $AxiomClone 'internal\project')
Save-Text "$E\rerun\init-rollback-x20.txt" @($a.Out, $a.Err, "exit=$($a.Exit)")
$b = Invoke-Logged 'W028-E2E-RERUN' (Join-Path $bin 'axiom-e2e.test.exe') @('-test.v', '-test.count=3') (Join-Path $AxiomClone 'e2e')
Save-Text "$E\rerun\e2e-x3.txt" @($b.Out, $b.Err, "exit=$($b.Exit)")
Save-Json "$E\rerun\counts.json" ([ordered]@{
    init_rollback_exit = $a.Exit; init_rollback_pass = ([regex]::Matches($a.Out, '(?m)^--- PASS: TestInitPartialFailureRollsBack ')).Count
    init_rollback_fail = ([regex]::Matches($a.Out, '(?m)^--- FAIL: ')).Count
    e2e_exit = $b.Exit; e2e_new_pass = ([regex]::Matches($b.Out, '(?m)^--- PASS: TestE2ENewProject ')).Count
    e2e_existing_pass = ([regex]::Matches($b.Out, '(?m)^--- PASS: TestE2EExistingProjects ')).Count
    e2e_fail = ([regex]::Matches($b.Out, '(?m)^\s*--- FAIL: ')).Count })
Save-Text "$E\axiom-clone-after.txt" @(Get-TreeSnapshot $AxiomClone)
Save-Text "$E\gatling-src-after.txt" @(Get-TreeSnapshot $GatlingSrc)
"axiom clone diff lines: $(Compare-Snapshots "$E\axiom-clone-before.txt" "$E\axiom-clone-after.txt" "$E\axiom-clone-diff.txt")"
"gatling source diff lines: $(Compare-Snapshots "$E\gatling-src-before.txt" "$E\gatling-src-after.txt" "$E\gatling-src-diff.txt")"
Save-Text "$E\axiom-clone-status.txt" @(& $Git -C $AxiomClone status --porcelain --ignored)
