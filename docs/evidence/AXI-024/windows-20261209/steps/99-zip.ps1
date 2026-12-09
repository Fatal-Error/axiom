. "$PSScriptRoot\..\tools\winval.ps1"
$null = Get-Content -LiteralPath "$E\summary.json" -Raw | ConvertFrom-Json   # summary.json deve essere JSON valido
Complete-Evidence | Format-List      # ..\axiom-windows-evidence-<UTC>.zip e .zip.sha256 accanto al pacchetto
