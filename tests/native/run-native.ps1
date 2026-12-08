# AXI-024 native validation runner (Windows).
#
#   powershell -NoProfile -ExecutionPolicy Bypass -File run-native.ps1 -RepoRoot C:\path\to\axiom-checkout
#
# Checks that the checkout is clean and at the package's source commit and that
# every test binary matches its SHA-256, then runs each package's tests from its
# own directory in the checkout. Writes results\ next to this script (one log per
# package and report.json); nothing else is written outside %TEMP%. No admin needed.
# Exit: 0 all PASS, 2 PARTIAL (skips), 1 failures or hash mismatch, 3 prerequisites.
[CmdletBinding()]
param([Parameter(Mandatory = $true)][string]$RepoRoot)
Set-StrictMode -Version 3
$ErrorActionPreference = 'Stop'

function Stop-Prereq([string]$Message) {
    [Console]::Error.WriteLine("ERROR: $Message")
    exit 3
}

$here = $PSScriptRoot
if (-not (Get-Command git -ErrorAction SilentlyContinue)) { Stop-Prereq 'git not found on PATH (Git for Windows, no admin needed)' }
if (-not (Test-Path -LiteralPath $RepoRoot -PathType Container)) { Stop-Prereq "$RepoRoot is not a directory" }
$repo = (Resolve-Path -LiteralPath $RepoRoot).ProviderPath
$manifest = Get-Content -LiteralPath (Join-Path $here 'manifest.json') -Raw | ConvertFrom-Json
$have = (& git -C $repo rev-parse HEAD | Out-String).Trim()
if ($have -ne $manifest.source_commit) {
    Stop-Prereq "checkout is at $have, package is for $($manifest.source_commit): git -C `"$repo`" checkout $($manifest.source_commit)"
}
$dirty = (& git -C $repo status --porcelain --untracked-files=no | Out-String).Trim()
if ($dirty -ne '') { Stop-Prereq 'checkout has tracked changes' }

$results = Join-Path $here 'results'
if (Test-Path -LiteralPath $results) { Stop-Prereq "$results exists: move it away before a new run" }
New-Item -ItemType Directory -Path $results | Out-Null

$packages = New-Object System.Collections.ArrayList
$status = 0
$totals = [ordered]@{ pass = 0; fail = 0; skip = 0 }
foreach ($b in @($manifest.binaries)) {
    $bin = Join-Path $here ($b.path -replace '/', '\')
    $log = Join-Path $results ((Split-Path -Leaf $bin) + '.log')
    $actual = (Get-FileHash -LiteralPath $bin -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $b.sha256) {
        Set-Content -LiteralPath $log -Value 'hash mismatch'
        $exit = 'hash-mismatch'
        $status = 1
    } else {
        Push-Location -LiteralPath (Join-Path $repo ($b.dir -replace '/', '\'))
        try {
            # cmd /c: redirection of native output without PowerShell rewriting stderr as errors
            & cmd.exe /d /c "`"$bin`" -test.v -test.count=1 -test.timeout 15m > `"$log`" 2>&1"
            $exit = $LASTEXITCODE
        } finally {
            Pop-Location
        }
        if ($exit -ne 0) { $status = 1 }
    }
    $lines = @(Get-Content -LiteralPath $log)
    $p = @($lines | Where-Object { $_ -match '--- PASS:' }).Count
    $f = @($lines | Where-Object { $_ -match '--- FAIL:' }).Count
    $s = @($lines | Where-Object { $_ -match '--- SKIP:' }).Count
    $totals.pass += $p; $totals.fail += $f; $totals.skip += $s
    Write-Output "$($b.dir): exit=$exit pass=$p fail=$f skip=$s"
    [void]$packages.Add([ordered]@{ dir = $b.dir; binary = $b.path; exit = "$exit"; pass = $p; fail = $f; skip = $s })
}

$overall = 'PASS'
if ($status -ne 0 -or $totals.fail -ne 0) { $overall = 'FAIL'; $status = 1 }
elseif ($totals.skip -ne 0) { $overall = 'PARTIAL'; $status = 2 }
$report = [ordered]@{
    task           = 'AXI-024'
    source_commit  = $manifest.source_commit
    os             = "Windows $([Environment]::OSVersion.VersionString) $($env:PROCESSOR_ARCHITECTURE)"
    powershell     = $PSVersionTable.PSVersion.ToString()
    git            = (& git --version | Out-String).Trim()
    generated_at   = (Get-Date).ToUniversalTime().ToString('o')
    overall        = $overall
    totals         = $totals
    packages       = $packages.ToArray()
}
# UTF-8 without BOM (Set-Content -Encoding UTF8 adds one in PowerShell 5.1)
[IO.File]::WriteAllText((Join-Path $results 'report.json'), ($report | ConvertTo-Json -Depth 5), (New-Object Text.UTF8Encoding($false)))
Write-Output "${overall}: pass=$($totals.pass) fail=$($totals.fail) skip=$($totals.skip) (results in $results)"
exit $status
