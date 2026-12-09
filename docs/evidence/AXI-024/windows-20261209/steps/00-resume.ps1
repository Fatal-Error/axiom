. "$PSScriptRoot\..\tools\winval.ps1"
$ErrorActionPreference = 'Stop'   # una rinomina fallita (file aperto) deve fermare il passo
$stamp = (Get-Date).ToUniversalTime().ToString('yyyyMMddTHHmmssZ')
# 1. riparazione: disinstalla Axiom di questa distribuzione dal prefisso e ripristina il PATH dal backup stabile
$repair = Invoke-V012Cleanup 'V0-REPAIR'
# 2. tracce del tentativo precedente, rinominate (mai cancellate)
if (@(Get-ChildItem -LiteralPath $E -Force | Where-Object { $_.Name -ne 'commands.log' }).Count -gt 0 -or
    (Test-Path -LiteralPath (Join-Path $E 'commands.log'))) { Rename-Item -LiteralPath $E -NewName "evidence-$stamp" }
if (Test-Path -LiteralPath $W) { Rename-Item -LiteralPath $W -NewName "axiom-winval-work-$stamp" }
Get-Item -Path "$P\native\windows-*\results" -ErrorAction SilentlyContinue |
    ForEach-Object { Rename-Item -LiteralPath $_.FullName -NewName "results-$stamp" }
New-Item -ItemType Directory -Force -Path $E | Out-Null
Save-Json "$E\resume.json" $repair
