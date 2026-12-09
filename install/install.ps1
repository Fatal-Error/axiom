# Axiom installer for Windows (offline, per-user).
#
#   powershell -ExecutionPolicy Bypass -File install.ps1 [-Dist DIR] [-Prefix DIR] [-AddToPath] [-AllowAdmin]
#   powershell -ExecutionPolicy Bypass -File install.ps1 -Uninstall [-Prefix DIR]
#
# Installs DIST\windows-<arch>\axiom.exe into PREFIX (default %LOCALAPPDATA%\Programs\Axiom)
# after checking it against DIST\SHA256SUMS. Never needs administrator rights
# (refused unless -AllowAdmin). Changes the user PATH only with -AddToPath (user
# scope, never machine). Never touches the current directory or any repository.
# Uninstall removes only PREFIX\axiom.exe (if it is Axiom), the PREFIX entry from the
# user PATH and PREFIX itself when left empty.
[CmdletBinding()]
param(
    [string]$Dist, # default: the directory of this script (resolved below)
    [string]$Prefix = (Join-Path $env:LOCALAPPDATA 'Programs\Axiom'),
    [switch]$AddToPath,
    [switch]$AllowAdmin,
    [switch]$Uninstall
)
Set-StrictMode -Version 3
$ErrorActionPreference = 'Stop'
# Not a param() default: Windows PowerShell 5.1 leaves $PSScriptRoot empty there in a
# [CmdletBinding()] script run with -File, and $Dist would silently become the current directory.
if (-not $Dist) { $Dist = $PSScriptRoot }

function Fail([string]$Message, [int]$Code = 1) {
    [Console]::Error.WriteLine("ERROR: $Message")
    exit $Code
}

function Test-Axiom([string]$Path) {
    Push-Location -LiteralPath $env:SystemRoot # never runs from the caller's directory
    try {
        $out = & $Path version 2>$null | Out-String
        return ($LASTEXITCODE -eq 0) -and ($out -match '"command": "version"')
    } catch {
        return $false
    } finally {
        Pop-Location
    }
}

# The user PATH is read and written raw in HKCU\Environment as REG_EXPAND_SZ, so
# entries such as %USERPROFILE%\bin stay unexpanded (SetEnvironmentVariable would not).
function Get-UserPathEntries {
    $key = Get-Item -LiteralPath 'HKCU:\Environment'
    $raw = $key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
    if ([string]::IsNullOrEmpty($raw)) { return @() }
    return @($raw -split ';' | Where-Object { $_ -ne '' })
}

function Set-UserPathEntries([string[]]$Entries) {
    Set-ItemProperty -LiteralPath 'HKCU:\Environment' -Name 'Path' -Value ($Entries -join ';') -Type ExpandString
    # Deleting an unset variable is a no-op that broadcasts WM_SETTINGCHANGE, so new terminals see the change.
    [Environment]::SetEnvironmentVariable('AXIOM_INSTALL_REFRESH', $null, 'User')
}

if ($Prefix -notmatch '^([A-Za-z]:\\|\\\\)') { Fail '-Prefix must be an absolute path (C:\... or \\server\...)' 2 }
if (-not [IO.Path]::IsPathRooted($Dist)) { $Dist = Join-Path (Get-Location).ProviderPath $Dist }
$Prefix = [IO.Path]::GetFullPath($Prefix).TrimEnd('\')
$Dist = [IO.Path]::GetFullPath($Dist)

$principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if ($principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator) -and -not $AllowAdmin) {
    Fail 'refusing to run elevated: Axiom installs per user (pass -AllowAdmin to override)' 2
}
$target = Join-Path $Prefix 'axiom.exe'

if ($Uninstall) {
    $item = Get-Item -LiteralPath $target -Force -ErrorAction SilentlyContinue
    if ($null -ne $item) {
        if ($item.Attributes -band [IO.FileAttributes]::ReparsePoint) { Fail "$target is a link: not removed" }
        if ($item.PSIsContainer) { Fail "$target is a directory: not removed" }
        if (-not (Test-Axiom $target)) { Fail "$target is not Axiom: not removed" }
        Remove-Item -LiteralPath $target -Force
        Write-Output "removed $target"
    } else {
        Write-Output "axiom is not installed in $Prefix"
    }
    $entries = @(Get-UserPathEntries) # @(): a single entry would otherwise come back as a bare string
    $kept = @($entries | Where-Object { $_.TrimEnd('\') -ne $Prefix })
    if ($kept.Count -ne $entries.Count) {
        Set-UserPathEntries $kept
        Write-Output "removed $Prefix from the user PATH"
    }
    if ((Test-Path -LiteralPath $Prefix -PathType Container) -and -not (Get-ChildItem -LiteralPath $Prefix -Force)) {
        Remove-Item -LiteralPath $Prefix -Force
    }
    exit 0
}

# 32-bit PowerShell on 64-bit Windows reports x86 here and the real architecture in PROCESSOR_ARCHITEW6432.
$machine = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
switch ($machine) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { Fail "unsupported architecture $machine" }
}
$rel = "windows-$arch/axiom.exe"
$src = Join-Path $Dist ($rel -replace '/', '\')
$sums = Join-Path $Dist 'SHA256SUMS'
if (-not (Test-Path -LiteralPath $src -PathType Leaf)) { Fail "$src not found (is -Dist a distribution built by scripts/dist.py?)" }
if (-not (Test-Path -LiteralPath $sums -PathType Leaf)) { Fail "$sums not found" }

$expected = @(Get-Content -LiteralPath $sums | ForEach-Object {
    $parts = $_ -split '\s+', 2
    if ($parts.Count -eq 2 -and $parts[1] -eq $rel) { $parts[0].ToLowerInvariant() }
})
if ($expected.Count -eq 0) { Fail "$rel is not listed in SHA256SUMS" }
if ($expected.Count -gt 1) { Fail "$rel is listed more than once in SHA256SUMS" }

$existing = Get-Item -LiteralPath $target -Force -ErrorAction SilentlyContinue
if ($null -ne $existing) {
    if (($existing.Attributes -band [IO.FileAttributes]::ReparsePoint) -or $existing.PSIsContainer) {
        Fail "$target exists and is not a regular file: not replaced"
    }
    if (-not (Test-Axiom $target)) { Fail "$target exists and is not Axiom: not replaced" }
}
New-Item -ItemType Directory -Force -Path $Prefix | Out-Null
$tmp = Join-Path $Prefix ('.axiom-install-' + [Guid]::NewGuid().ToString('N') + '.exe')
$actual = ''
$runs = $false
try {
    Copy-Item -LiteralPath $src -Destination $tmp
    # the copy that will be installed is the one verified
    $actual = (Get-FileHash -LiteralPath $tmp -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -eq $expected[0]) {
        $runs = Test-Axiom $tmp
        if ($runs) { Move-Item -LiteralPath $tmp -Destination $target -Force }
    }
} finally {
    if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp -Force }
}
if ($actual -ne $expected[0]) { Fail "checksum mismatch for ${rel}: expected $($expected[0]), got $actual" }
if (-not $runs) { Fail 'the verified binary does not run on this machine' }
$version = 'unknown version'
$versionFile = Join-Path $Dist 'VERSION'
if (Test-Path -LiteralPath $versionFile) { $version = (Get-Content -LiteralPath $versionFile -TotalCount 1) }
Write-Output "installed $target ($version)"

$entries = @(Get-UserPathEntries)
if ($entries | Where-Object { $_.TrimEnd('\') -eq $Prefix }) {
    # already on the user PATH
} elseif ($AddToPath) {
    Set-UserPathEntries (@($entries) + $Prefix)
    Write-Output "added $Prefix to the user PATH (open a new terminal to use 'axiom')"
} else {
    Write-Output "note: $Prefix is not on the user PATH; rerun with -AddToPath or add it yourself"
}
