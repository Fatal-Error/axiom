. "$PSScriptRoot\..\tools\winval.ps1"
Save-Json "$E\integrity-after.json" (Test-PackageIntegrity)
