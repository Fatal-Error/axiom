. "$PSScriptRoot\..\tools\winval.ps1"
# Cross-check of the section 1 reference table (read-only).
$exp = [ordered]@{
    'repo\axiom.bundle'                                  = '8faa8f4de69e80079a4cb9b9281a77fdbdd828d71ad2fcda7abdfc6e40d6d07e'
    'dist\axiom-73a5de1bdf13\windows-amd64\axiom.exe'    = 'd9c09b60b91484a62417685498cce72f208718a0e23e913bb0e14ae1110b7039'
    'dist\axiom-73a5de1bdf13\windows-arm64\axiom.exe'    = 'a913092caba2d72e8adc913c29ea0e1465ebb85bd3d5291e8d008d4a2d10a0be'
    'dist\axiom-73a5de1bdf13\SHA256SUMS'                 = '0f459403d059400af626ce6600b196e074d75a7f068633c94b19c1468ce2ef3c'
}
$rows = foreach ($k in $exp.Keys) {
    $h = (Get-FileHash -LiteralPath (Join-Path $P $k) -Algorithm SHA256).Hash.ToLowerInvariant()
    [ordered]@{ File = $k; Expected = $exp[$k]; Actual = $h; Match = ($h -eq $exp[$k]) }
}
$ver = [string](Get-Content -LiteralPath (Join-Path $D 'VERSION') -TotalCount 1)   # [string]: drop provider NoteProperties before ConvertTo-Json
Save-Json "$E\refs-check.json" ([ordered]@{ Files = @($rows); Version = $ver; VersionMatch = ($ver -eq $Version); DistHashFromSums = (Get-DistHash) })
