# Axiom validation kit for Windows, made by tests/windows_kit.py.
#
#   RUN.cmd (double click), or: powershell -NoProfile -ExecutionPolicy Bypass -File kit.ps1
#
# Tries the distribution on this machine and leaves next to this script one zip of
# results to give back. Works in a folder of its own under %LOCALAPPDATA%, removed at
# the end; never touches the PATH, an installed Axiom or a repository of the user.
# The results hold no user name, computer name or PATH.
# Exit: 0 all PASS, 2 something SKIP or NOT_RUN, 1 a FAIL, 3 prerequisites missing.
[CmdletBinding()]
param()
Set-StrictMode -Version 3
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
Remove-TypeData System.Array -ErrorAction SilentlyContinue # or ConvertTo-Json of 5.1 may write an array as {value, Count}
$kit = $PSScriptRoot
$started = (Get-Date).ToUniversalTime()
$stamp = $started.ToString('yyyyMMddTHHmmssZ')
$onWindows = $env:OS -eq 'Windows_NT'
$utf8 = New-Object Text.UTF8Encoding($false)
$checks = [ordered]@{}
$log = New-Object System.Collections.Generic.List[string]
$secrets = New-Object System.Collections.ArrayList

# --- results ---------------------------------------------------------------

function Set-Check([string]$Id, [string]$Status, [string]$Note = '') {
    $checks[$Id] = [ordered]@{ status = $Status; note = $Note }
    if ($Status -ne 'NOT_RUN' -or $Note -ne 'not reached') { Write-Host ('{0,-8} {1}  {2}' -f $Status, $Id, $Note) }
}

# Runs a check: its last output is the note of the PASS, an exception is a FAIL.
function Invoke-Check([string]$Id, [scriptblock]$Body) {
    Write-Host "...      $Id"
    try { Set-Check $Id 'PASS' "$(& $Body | Select-Object -Last 1)" }
    catch { Set-Check $Id 'FAIL' $_.Exception.Message }
}

function Test-Passed([string]$Id) { return $checks[$Id].status -eq 'PASS' }

# The code pages with which a program may have written a name, or this script read it.
$encodings = @($utf8, [Console]::OutputEncoding, [Text.Encoding]::Default)
foreach ($page in [Globalization.CultureInfo]::CurrentCulture.TextInfo.OEMCodePage, [Globalization.CultureInfo]::CurrentCulture.TextInfo.ANSICodePage) {
    try { $encodings += [Text.Encoding]::GetEncoding($page) } catch { Write-Verbose "no code page $page" }
}

# A value as programs may print it: separators either way, escaped in JSON and Go or as
# Git quotes a name, and what is left of its accents when it is read in another code page.
function Add-Secret([string]$Value, [string]$Label, [switch]$Word) {
    if ([string]::IsNullOrEmpty($Value)) { return }
    $forms = @($Value, $Value.Replace('\', '/'), $Value.Replace('\', '\\'))
    $forms += foreach ($f in $forms) {
        foreach ($w in $encodings) { foreach ($r in $encodings) { $r.GetString($w.GetBytes($f)) } }
        [regex]::Replace($f, '[''&<>]', { param($m) '\u{0:x4}' -f [int]$m.Value[0] }) # 5.1 leaves the accents
        [regex]::Replace($f, '[^\x20-\x7E]|[''&<>]', { param($m) '\u{0:x4}' -f [int]$m.Value[0] })
        [regex]::Replace($f, '[^\x20-\x7E]', { param($m) -join ($utf8.GetBytes($m.Value) | ForEach-Object { '\' + [Convert]::ToString($_, 8) }) })
    }
    foreach ($form in $forms | Select-Object -Unique) {
        $pattern = [regex]::Escape($form)
        if ($Word) { $pattern = "(?<![A-Za-z0-9])$pattern(?![A-Za-z0-9])" }
        [void]$secrets.Add(@($pattern, $Label))
    }
}

function Hide-Personal([string]$Text) {
    foreach ($s in $secrets) { $Text = [regex]::Replace($Text, $s[0], $s[1], 'IgnoreCase') }
    return [regex]::Replace($Text, '(?im)\bPATH=.*$', 'PATH=<path>') # a failed test may print its environment
}

function Save-Result([string]$Name, [string]$Text) {
    [IO.File]::WriteAllText((Join-Path $results $Name), (Hide-Personal $Text), $utf8)
}

# --- programs ----------------------------------------------------------------

function Invoke-Tool([string]$File, [string[]]$Arguments, [string]$Dir, [switch]$Show) {
    $ErrorActionPreference = 'Continue' # 5.1 turns what a program writes on stderr into errors
    $lines = New-Object System.Collections.Generic.List[string]
    $global:LASTEXITCODE = -1 # stays so when the program cannot be started
    Push-Location -LiteralPath $Dir
    try {
        & $File @Arguments 2>&1 | ForEach-Object {
            $line = if ($_ -is [Management.Automation.ErrorRecord]) { $_.Exception.Message } else { "$_" }
            $lines.Add($line)
            if ($Show) { Write-Host "         $line" }
        }
    } catch {
        $lines.Add($_.Exception.Message)
    } finally {
        Pop-Location
    }
    $out = $lines -join "`n"
    $log.Add("> $File $($Arguments -join ' ')`nin $Dir`nexit $LASTEXITCODE`n$out`n")
    return [pscustomobject]@{ Exit = $LASTEXITCODE; Out = $out }
}

function Invoke-Git([string]$Dir, [string[]]$Arguments) {
    $own = @('-c', 'core.autocrlf=false', '-c', 'core.longpaths=true', '-c', 'commit.gpgsign=false', '-c', 'user.name=kit', '-c', 'user.email=kit@example.invalid')
    $r = Invoke-Tool 'git' ($own + $Arguments) $Dir
    if ($r.Exit -ne 0) { throw "git $($Arguments[0]): exit $($r.Exit): $($r.Out)" }
    return $r.Out.Trim()
}

function Invoke-Axiom([string]$Bin, [string]$Dir, [int]$Want, [string]$Text, [string[]]$Arguments) {
    $r = Invoke-Tool $Bin $Arguments $Dir
    if ($r.Exit -ne $Want -or -not $r.Out.Contains($Text)) {
        throw "axiom $($Arguments -join ' '): exit $($r.Exit), expected $Want with '$Text'; see commands.log"
    }
    return $r.Out
}

# --- small projects for the checks of this kit ---------------------------------

function Read-Json([string]$Path) { return [IO.File]::ReadAllText($Path) | ConvertFrom-Json }
function Write-Json([string]$Path, $Value) { [IO.File]::WriteAllText($Path, ($Value | ConvertTo-Json -Depth 20) + "`n", $utf8) }

# A repository with a Macro backlog where only $Person decides; a space and an accent in its path.
function New-Project([string]$Name, [string]$Person) {
    $root = Join-Path $work ("$Name caff" + [char]0xE8)
    New-Item -ItemType Directory -Path $root | Out-Null
    [void](Invoke-Git $root @('init', '-q', '-b', 'main'))
    [IO.File]::WriteAllText((Join-Path $root 'README.md'), "x`n", $utf8)
    [void](Invoke-Git $root @('add', 'README.md'))
    [void](Invoke-Git $root @('commit', '-qm', 'base'))
    [void](Invoke-Axiom $script:axiom $root 0 '"init"' @('init', '--apply', '--integration-branch', 'main'))
    $backlog = Read-Json (Join-Path $root 'tasks.json')
    $backlog.authorized_people = @($Person)
    Write-Json (Join-Path $root 'tasks.json') $backlog
    [void](Invoke-Git $root @('add', '-A'))
    [void](Invoke-Git $root @('commit', '-qm', 'adopt axiom'))
    return $root
}

function New-Task([string]$Id, [string]$Mode, [string]$Block, [string[]]$After) {
    $t = [ordered]@{ id = $Id; milestone = 'MICRO'; title = $Id; priority = 'P0'; dependencies = @($After)
        specification = ".axiom/request.md#$($Id.ToLowerInvariant())"; deliverable = $Id
        acceptance_criteria = @([ordered]@{ id = "$Id-AC01"; description = 'done' })
        execution_mode = $Mode; mode_rationale = 'kit'; review_block = $Block; status = 'TODO'; attempt = 0; evidence = @() }
    foreach ($k in 'owner', 'claim_id', 'branch', 'worktree', 'base_sha', 'head_sha', 'integrated_sha', 'claimed_at', 'updated_at', 'review', 'blocker') { $t[$k] = $null }
    return $t
}

function Set-Plan([string]$Project) {
    $path = Join-Path $Project '.axiom/tasks.json'
    $d = Read-Json $path
    $d.tasks = @((New-Task 'MT-001' 'STANDARD' 'A' @()), (New-Task 'MT-002' 'DEEP' 'FINAL' @('MT-001')))
    $d.milestones = @([ordered]@{ id = 'MICRO'; task_count = 2 })
    $d.execution_policy.gates = [ordered]@{ MICRO = 'MT-002' }
    Write-Json $path $d
    [IO.File]::WriteAllText((Join-Path $Project '.axiom/request.md'), "<a id=`"mt-001`"></a>`none`n<a id=`"mt-002`"></a>`ngate`n", $utf8)
}

# Micro writes at the revision found in the state.
function Invoke-Micro([string]$Bin, [string]$Dir, [string]$Root, [string]$Project, [int]$Want, [string]$Text, [string[]]$Arguments) {
    $revision = (Read-Json (Join-Path $Project '.axiom/tasks.json')).revision
    return Invoke-Axiom $Bin $Dir $Want $Text (@('--micro') + $Arguments + @('--root', $Root, '--expect-revision', "$revision"))
}

function Get-Approval([string]$Dir, [string]$Root, [string]$By) {
    $r = Invoke-Tool $script:axiom @('--micro', 'validate', '--root', $Root) $Dir
    if ($r.Out -notmatch '"fingerprint":\s*"([0-9a-f]{12})') { throw 'no fingerprint from --micro validate; see commands.log' }
    return @('approve', '--by', $By, '--summary', 'kit', '--fingerprint', $Matches[1])
}

# --- facts of the machine --------------------------------------------------------

function Get-UserPath {
    if (-not (Test-Path 'HKCU:\Environment')) { return '' }
    return (Get-Item -LiteralPath 'HKCU:\Environment').GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
}

function Get-RegistryValue([string]$Path, [string]$Name) {
    try { return "$((Get-ItemProperty -LiteralPath $Path -Name $Name).$Name)" } catch { return 'unknown' }
}

function Find-Python {
    foreach ($c in @(, @('py', '-3')) + @(, @('python3')) + @(, @('python'))) {
        if (-not (Get-Command $c[0] -ErrorAction SilentlyContinue)) { continue }
        $rest = @($c | Select-Object -Skip 1)
        # the alias of the Microsoft Store is found too, and does not answer
        $r = Invoke-Tool $c[0] ($rest + @('-c', 'import sys; print(sys.version_info[0] * 100 + sys.version_info[1])')) $work
        if ($r.Exit -eq 0 -and $r.Out.Trim() -match '^\d{3}$' -and [int]$r.Out.Trim() -ge 309) { return , $c }
    }
    return $null
}

# --- the run -----------------------------------------------------------------------

$machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
$arch = "$machine".ToLowerInvariant()
$work = Join-Path $env:LOCALAPPDATA "axiom-kit-$stamp"
$results = Join-Path $work 'results'
$zip = Join-Path $kit "axiom-windows-results-$stamp.zip"
$prefix = Join-Path $work 'installed'
$installed = Join-Path $prefix 'axiom.exe'
$axiom = ''
$prerequisites = $true
$info = [ordered]@{}
New-Item -ItemType Directory -Path $work | Out-Null # fails if it exists: what is removed at the end is ours
New-Item -ItemType Directory -Path $results, (Join-Path $work 'tmp') | Out-Null
$before = @{ TEMP = $env:TEMP; TMP = $env:TMP; PATH = $env:PATH; HOME = $env:HOME }

# longest paths first, names last
Add-Secret $work '<work>'
Add-Secret $kit '<kit>'
Add-Secret $env:TEMP '<temp>'
Add-Secret $env:LOCALAPPDATA '<localappdata>'
Add-Secret $env:USERPROFILE '<home>'
Add-Secret $env:HOME '<home>'
Add-Secret $env:COMPUTERNAME '<computer>' -Word
Add-Secret $env:USERDOMAIN '<computer>' -Word
Add-Secret ([Net.Dns]::GetHostName()) '<computer>' -Word # COMPUTERNAME stops at 15 characters
Add-Secret $env:USERNAME '<user>' -Word
[void]$secrets.Add(@('[A-Z]:[\\/]+Users[\\/]+[^\\/"\r\n:*?<>|]+', '<home>')) # whatever is left: another form of the name, or another user

try {
    foreach ($id in 'INTEGRITY', 'PREREQUISITES', 'INSTALL', 'SOURCE', 'NATIVE') { $checks[$id] = [ordered]@{ status = 'NOT_RUN'; note = 'not reached' } }
    $manifestPath = Join-Path $kit "native/windows-$arch/manifest.json"
    $packages = if (Test-Path -LiteralPath $manifestPath) { @((Read-Json $manifestPath).binaries) } else { @() }
    foreach ($id in @($packages | ForEach-Object { "NATIVE $($_.dir)" }) + 'LITE', 'MICRO-SUBDIRECTORY', 'MICRO-WORKTREE', 'MICRO-FROM-0.2.2', 'CLEAN', 'UNINSTALL') {
        $checks[$id] = [ordered]@{ status = 'NOT_RUN'; note = 'not reached' }
    }

    Invoke-Check 'INTEGRITY' {
        $bad = New-Object System.Collections.ArrayList
        $n = 0
        foreach ($line in [IO.File]::ReadAllLines((Join-Path $kit 'SHA256SUMS'))) {
            $sum, $rel = $line -split '  ', 2
            $path = Join-Path $kit $rel
            if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { [void]$bad.Add("$rel missing") }
            elseif ((Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant() -ne $sum) { [void]$bad.Add("$rel changed") }
            $n++
        }
        if ($bad.Count -or $n -eq 0) { throw "extract the zip again: $($bad -join ', ')" }
        "$n files"
    }

    if (Test-Passed 'INTEGRITY') {
        Invoke-Check 'PREREQUISITES' {
            $missing = New-Object System.Collections.ArrayList
            if ($arch -ne 'amd64' -and $arch -ne 'arm64') { [void]$missing.Add("a 64-bit Windows (this is $arch)") }
            $git = if (Get-Command git -ErrorAction SilentlyContinue) { (Invoke-Tool 'git' @('--version') $work).Out } else { '' }
            if ($git -notmatch '(\d+)\.(\d+)') { [void]$missing.Add('Git for Windows (https://git-scm.com), then open a new window') }
            elseif ([int]$Matches[1] * 1000 + [int]$Matches[2] -lt 2032) { [void]$missing.Add("Git 2.32 or later (this is $git)") }
            if ($onWindows) {
                $me = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
                if ($me.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { [void]$missing.Add('a window that is not of the administrator') }
            }
            if ($missing.Count) { throw "missing: $($missing -join '; ')" }
            $git
        }
        $prerequisites = Test-Passed 'PREREQUISITES'
    }

    if ((Test-Passed 'INTEGRITY') -and $prerequisites) {
        $facts = Read-Json (Join-Path $kit 'kit.json')
        $info = [ordered]@{ commit = $facts.commit; version = $facts.version; os = [Environment]::OSVersion.VersionString; arch = $arch
            powershell = $PSVersionTable.PSVersion.ToString(); git = $checks['PREREQUISITES'].note; culture = [Globalization.CultureInfo]::CurrentCulture.Name
            ansi_code_page = Get-RegistryValue 'HKLM:\SYSTEM\CurrentControlSet\Control\Nls\CodePage' 'ACP'
            oem_code_page = Get-RegistryValue 'HKLM:\SYSTEM\CurrentControlSet\Control\Nls\CodePage' 'OEMCP'
            developer_mode = Get-RegistryValue 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock' 'AllowDevelopmentWithoutDevLicense'
            smart_app_control = Get-RegistryValue 'HKLM:\SYSTEM\CurrentControlSet\Control\CI\Policy' 'VerifiedAndReputablePolicyState' }

        # The outcome must not depend on whose machine this is: no settings of the user for Axiom, Git and Python...
        Get-ChildItem Env: | Where-Object { $_.Name -match '^(AXIOM|GIT|PYTHON)' } | ForEach-Object { Remove-Item -LiteralPath "Env:$($_.Name)" }
        $env:GIT_CONFIG_GLOBAL = Join-Path $work 'gitconfig'
        # with a name of its own, or Git makes one up from the user and the host, and refuses a host without domain
        [IO.File]::WriteAllText($env:GIT_CONFIG_GLOBAL, "[user]`n`tname = kit`n`temail = kit@example.invalid`n", $utf8)
        $env:HOME = $env:XDG_CONFIG_HOME = $work # Axiom calls Git without the GIT_* variables: no settings of the user there either
        [IO.File]::Copy($env:GIT_CONFIG_GLOBAL, (Join-Path $work '.gitconfig'))
        # ...and a stand-in for Go: the tests give tasks to the Go skill, which looks for the program and never starts it
        New-Item -ItemType Directory -Path (Join-Path $work 'tools') | Out-Null
        Copy-Item -LiteralPath (Join-Path $kit "dist/windows-$arch/axiom.exe") -Destination (Join-Path $work $(if ($onWindows) { 'tools/go.exe' } else { 'tools/go' }))
        $env:PATH = (Join-Path $work 'tools') + [IO.Path]::PathSeparator + $env:PATH
        $env:TEMP = $env:TMP = Join-Path $work 'tmp'
        $env:PYTHON_MANAGER_AUTOMATIC_INSTALL = 'false' # looking for Python must not install it
        $shell = (Get-Process -Id $PID).Path
        $userPath = Get-UserPath

        Invoke-Check 'INSTALL' {
            $r = Invoke-Tool $shell @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', (Join-Path $kit 'dist/install.ps1'), '-Prefix', $prefix) $work
            if ($r.Exit -ne 0) { throw "install.ps1: exit $($r.Exit): $($r.Out)" }
            $out = Invoke-Axiom $installed $work 0 $facts.version @('version')
            if ((Get-FileHash -LiteralPath $installed).Hash -ne (Get-FileHash -LiteralPath (Join-Path $kit "dist/windows-$arch/axiom.exe")).Hash) { throw 'the installed file is not the one of the distribution' }
            if ((Get-UserPath) -cne $userPath) { throw 'the PATH of the user changed' }
            "version $($facts.version)"
        }
        # without the installer the binary can still be tried
        $axiom = if (Test-Passed 'INSTALL') { $installed } else { Join-Path $kit "dist/windows-$arch/axiom.exe" }
        $old = Join-Path $work 'axiom-0.2.2.exe'
        Copy-Item -LiteralPath (Join-Path $kit "old/windows-$arch/axiom.exe") -Destination $old

        $repo = Join-Path $work 'repo'
        Invoke-Check 'SOURCE' {
            [void](Invoke-Git $work @('clone', '-q', (Join-Path $kit 'repo/axiom.bundle'), $repo))
            $head = Invoke-Git $repo @('rev-parse', 'HEAD')
            if ($head -ne $facts.commit) { throw "the bundle is at $head, the kit is for $($facts.commit)" }
            $head
        }

        if (Test-Passed 'SOURCE') {
            Invoke-Check 'NATIVE' {
                $native = Join-Path $work 'native'
                Copy-Item -Recurse -LiteralPath (Join-Path $kit "native/windows-$arch") -Destination $native
                if ($onWindows) { Get-ChildItem -LiteralPath $native -Recurse -File | Unblock-File } # files of a downloaded zip
                $env:AXIOM_E2E_BIN = $axiom
                $env:AXIOM_E2E_OLD_BIN = $old
                try { $r = Invoke-Tool $shell @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', (Join-Path $native 'run-native.ps1'), '-RepoRoot', $repo) $work -Show }
                finally { Remove-Item Env:AXIOM_E2E_BIN, Env:AXIOM_E2E_OLD_BIN }
                $report = Join-Path $native 'results/report.json'
                if (-not (Test-Path -LiteralPath $report)) { throw "no report from run-native.ps1: exit $($r.Exit): $($r.Out)" }
                foreach ($p in (Read-Json $report).packages) {
                    $id = "NATIVE $($p.dir)"
                    $name = (Split-Path -Leaf $p.binary) + '.log'
                    $text = [IO.File]::ReadAllText((Join-Path $native "results/$name"))
                    Save-Result $name $text
                    $why = '' # `go test -v` prints the reason above the SKIP
                    $failed = New-Object System.Collections.ArrayList
                    foreach ($line in $text -split '\r?\n') {
                        if ($line -like '=== RUN*') { $why = '' }
                        if ($line -match '^\s*--- (SKIP|FAIL): (\S+)') {
                            if ($Matches[1] -eq 'FAIL') { [void]$failed.Add($Matches[2]); continue }
                            # shortcut: a variable that is not set means a test of something the kit does not hold
                            Set-Check "$id $($Matches[2])" $(if ($why -like '*not set') { 'NOT_RUN' } else { 'SKIP' }) $why
                        } elseif ($line -match '^\s+\S+\.go:\d+: (.*)') { $why = $Matches[1] }
                    }
                    if ($p.exit -ne '0' -or $failed.Count) { Set-Check $id 'FAIL' "exit $($p.exit), $($p.pass) passed, failed: $($failed -join ', ')" }
                    elseif ($p.pass -eq 0) { Set-Check $id 'NOT_RUN' 'no test passed or failed' }
                    else { Set-Check $id 'PASS' "$($p.pass) passed" }
                }
                "exit $($r.Exit), the results are those of each package"
            }

            $python = Find-Python
            if ($null -eq $python) { Set-Check 'LITE' 'NOT_RUN' 'Python 3.9 or later not found: only the old Python tracker needs it' }
            else {
                Invoke-Check 'LITE' {
                    $env:PYTHONDONTWRITEBYTECODE = '1'
                    $r = Invoke-Tool $python[0] (@($python | Select-Object -Skip 1) + @((Join-Path $kit 'lite.py'), '-v')) $repo
                    Save-Result 'lite.log' $r.Out
                    if ($r.Out -notmatch 'Ran (\d+) tests?') { throw "exit $($r.Exit), no test ran; see lite.log" }
                    $n = [int]$Matches[1]
                    if ($r.Exit -ne 0) { throw "exit $($r.Exit), $n tests; see lite.log" }
                    $skipped = [regex]::Matches($r.Out, '(?m)\.\.\. skipped [''"](.*)[''"]')
                    foreach ($s in $skipped) { Set-Check "LITE skipped: $($s.Groups[1].Value)" 'SKIP' }
                    if ($n -eq $skipped.Count) { throw 'every test was skipped' }
                    "$($n - $skipped.Count) passed"
                }
            }
        }

        $project = $null
        Invoke-Check 'MICRO-SUBDIRECTORY' {
            $script:project = New-Project 'top' 'owner'
            $app = Join-Path $project 'app'
            New-Item -ItemType Directory -Path $app | Out-Null
            $backlog = Read-Json (Join-Path $project 'tasks.json')
            $backlog.authorized_people = @('ada')
            Write-Json (Join-Path $app 'tasks.json') $backlog
            [void](Invoke-Git $project @('add', 'app'))
            [void](Invoke-Git $project @('commit', '-qm', 'project in app'))
            Remove-Item -LiteralPath (Join-Path $app 'tasks.json') # only the committed one is left to say who decides
            $n = 0
            foreach ($from in @($project, 'app'), @($app, '.'), @($project, $app)) {
                $again = if ($n++) { @('--cancel', 'again', '--expect-revision', "$((Read-Json (Join-Path $app '.axiom/tasks.json')).revision)") } else { @() }
                [void](Invoke-Axiom $axiom $from[0] 0 '"new"' (@('--micro', 'new', '--root', $from[1]) + $again))
                Set-Plan $app
                [void](Invoke-Micro $axiom $from[0] $from[1] $app 5 'authorized_people' (Get-Approval $from[0] $from[1] 'owner'))
                [void](Invoke-Micro $axiom $from[0] $from[1] $app 0 '"ada"' (Get-Approval $from[0] $from[1] 'ada'))
            }
            'relative and absolute root, the people of the project and not those of the repository'
        }
        if (Test-Passed 'MICRO-SUBDIRECTORY') {
            Invoke-Check 'MICRO-WORKTREE' {
                $tree = Join-Path $project 'wt'
                [void](Invoke-Git $project @('worktree', 'add', '-q', '--detach', $tree))
                [void](Invoke-Axiom $axiom $work 4 'worktrees are not writers' @('--micro', 'new', '--root', (Join-Path $tree 'app')))
                [void](Invoke-Axiom $axiom $tree 4 'worktrees are not writers' @('--micro', 'new', '--root', 'app'))
                'refused'
            }
        }
        Invoke-Check 'MICRO-FROM-0.2.2' {
            $p = New-Project 'released' 'owner'
            [void](Invoke-Axiom $old $p 0 '"new"' @('--micro', 'new', '--root', '.'))
            Set-Plan $p
            [void](Invoke-Micro $old $p '.' $p 0 'fingerprint' (Get-Approval $p '.' 'some-agent'))
            [void](Invoke-Micro $axiom $p '.' $p 1 'approval.missing' @('claim', 'MT-001', '--owner', 'dev'))
            [void](Invoke-Micro $axiom $p '.' $p 5 'some-agent is not in authorized_people' (Get-Approval $p '.' 'some-agent'))
            [void](Invoke-Micro $axiom $p '.' $p 0 '"owner"' (Get-Approval $p '.' 'owner'))
            [void](Invoke-Micro $axiom $p '.' $p 0 'claim_id' @('claim', 'MT-001', '--owner', 'dev'))
            'refused until somebody of the list approves'
        }

        if (Test-Passed 'SOURCE') {
            Invoke-Check 'CLEAN' {
                $status = Invoke-Git $repo @('status', '--porcelain')
                if ($status) { throw "the tests changed the source: $status" }
                'the source is as it was'
            }
        }
        if (Test-Passed 'INSTALL') {
            Invoke-Check 'UNINSTALL' {
                $r = Invoke-Tool $shell @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', (Join-Path $kit 'dist/install.ps1'), '-Uninstall', '-Prefix', $prefix) $work
                if ($r.Exit -ne 0 -or (Test-Path -LiteralPath $prefix)) { throw "exit $($r.Exit): $($r.Out)" }
                if ((Get-UserPath) -cne $userPath) { throw 'the PATH of the user changed' }
                'the PATH of the user is as it was'
            }
        }
    }
} catch {
    Set-Check 'KIT' 'FAIL' "$($_.Exception.Message) $($_.ScriptStackTrace)"
}
$env:TEMP = $before.TEMP
$env:TMP = $before.TMP
$env:PATH = $before.PATH
$env:HOME = $before.HOME

# --- report ---------------------------------------------------------------------------

# hidden before they become JSON, whose escapes hide a name and whose quotes end no line
$clean = [ordered]@{}
foreach ($id in $checks.Keys) { $clean[(Hide-Personal $id)] = [ordered]@{ status = $checks[$id].status; note = Hide-Personal $checks[$id].note } }
$checks = $clean
foreach ($key in @($info.Keys)) { if ($info[$key] -is [string]) { $info[$key] = Hide-Personal $info[$key] } }

$count = [ordered]@{ PASS = 0; FAIL = 0; SKIP = 0; NOT_RUN = 0 }
foreach ($c in $checks.Values) { $count[$c.status]++ }
$overall, $code = if (-not $prerequisites) { 'PREREQUISITES', 3 } elseif ($count.FAIL) { 'FAIL', 1 } elseif ($count.SKIP + $count.NOT_RUN) { 'PARTIAL', 2 } else { 'PASS', 0 }
$total = "${overall}: $(($count.GetEnumerator() | ForEach-Object { "$($_.Key) $($_.Value)" }) -join ', ')"
$finished = (Get-Date).ToUniversalTime()
$text = @("Axiom validation kit for Windows, $stamp, $([int]($finished - $started).TotalSeconds) seconds", $total, '')
$text += $info.GetEnumerator() | ForEach-Object { '{0,-18} {1}' -f $_.Key, $_.Value }
$text += ''
$text += $checks.GetEnumerator() | ForEach-Object { '{0,-8} {1}  {2}' -f $_.Value.status, $_.Key, $_.Value.note }
Save-Result 'REPORT.txt' (($text -join "`n") + "`n")
Write-Json (Join-Path $results 'report.json') ([ordered]@{ overall = $overall; started = $started.ToString('o'); finished = $finished.ToString('o'); machine = $info; checks = $checks })
Save-Result 'commands.log' ($log -join "`n")
try {
    Compress-Archive -Path (Join-Path $results '*') -DestinationPath $zip
    Remove-Item -Recurse -Force -LiteralPath $work
} catch {
    Write-Host "ERROR: $($_.Exception.Message)"
    Write-Host "The results or the temporary files are still in $work"
}
Write-Host ''
Write-Host $total
if (Test-Path -LiteralPath $zip) { Write-Host "Give back this file: $zip" }
exit $code
