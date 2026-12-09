. "$PSScriptRoot\..\tools\winval.ps1"
Save-Json "$E\AXI-024\clone.json" (New-Clone 'axiom-18243be' $C024)
$r = Invoke-NativeRunner "V024-RUN-$NativeArch" $NativeArch
Save-Text "$E\AXI-024\runner-$NativeArch-output.txt" ($r.Out + $r.Err)
$res = "$P\native\windows-$NativeArch\results"
if ($r.Exit -ne 3 -and (Test-Path -LiteralPath $res)) {   # exit 3: nessun risultato nuovo da analizzare
    Copy-Item -Recurse -LiteralPath $res -Destination "$E\AXI-024\results-windows-$NativeArch"
    Save-Json "$E\AXI-024\key-tests.json" @(Test-KeyTests $res)
    Save-Text "$E\AXI-024\crash-markers.txt" @(Find-CrashMarkers $res)
    Save-Json "$E\AXI-024\skips.json" @(Get-SkipReport $res)
    Save-Json "$E\AXI-024\empty-logs.json" @(Find-EmptyLogs $res)
}
"runner exit=$($r.Exit)"
