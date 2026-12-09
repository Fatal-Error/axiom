. "$PSScriptRoot\..\tools\winval.ps1"
Save-Json "$E\clone-axiom.json" (New-Clone $AxiomBundle $AxiomClone $C)
Save-Json "$E\clone-gatling.json" (New-GatlingClone $GatlingSrc)
Save-Text "$E\axiom-clone-before.txt" @(Get-TreeSnapshot $AxiomClone)
Save-Text "$E\gatling-src-before.txt" @(Get-TreeSnapshot $GatlingSrc)
