. "$PSScriptRoot\..\tools\winval.ps1"
Save-Json "$E\AXI-024\stress.json" @(Invoke-StoreStress 20)
Save-Text "$E\AXI-024\clean-status.txt" @(& $Git -C "$W\axiom-18243be" status --porcelain --ignored)
Save-Text "$E\AXI-024\clean-head.txt" @(& $Git -C "$W\axiom-18243be" rev-parse HEAD)
