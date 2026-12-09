. "$PSScriptRoot\..\tools\winval.ps1"
Save-Json "$E\AXI-012\V012-CWD-REL.json" (Test-OtherCwd 'V012-CWD-REL' "$P\dist" 'axiom-73a5de1bdf13\install.ps1' "$W\cwd-prefix-rel")
Save-Json "$E\AXI-012\V012-CWD-OTHER.json" (Test-OtherCwd 'V012-CWD-OTHER' $OtherCwd (Join-Path $D 'install.ps1') $OtherPrefix)
