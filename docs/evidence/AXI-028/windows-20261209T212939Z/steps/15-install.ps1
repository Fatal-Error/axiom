. "$PSScriptRoot\..\tools\winval.ps1"
$X = "$E\cli"; New-Item -ItemType Directory -Force -Path $X | Out-Null
$i = Invoke-Logged 'W028-INSTALL' $PS51 @('-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', (Join-Path $D 'install.ps1'), '-Prefix', $IsoPrefix) $W -Console
$v = Invoke-Axiom 'W028-VERSION' @('version')
Save-Json "$X\install.json" ([ordered]@{ Exit = $i.Exit; Out = $i.Out; Err = $i.Err; Installed = (Get-FileSha (Join-Path $IsoPrefix 'axiom.exe')); Dist = (Get-DistHash)
    VersionExit = $v.Exit; VersionOut = $v.Out })
