. "$PSScriptRoot\..\tools\winval.ps1"
# Writes evidence\summary.json from the evidence already collected (no program under test is run here).
$A = "$E\AXI-012"
function J([string]$Path) { [IO.File]::ReadAllText($Path, [Text.Encoding]::UTF8) | ConvertFrom-Json }
$machine = J "$E\machine.json"
function C($id, $task, $mand, $status, $exit, $cmd, $ev, $notes) {
    [ordered]@{ id = $id; task = $task; mandatory = $mand; status = $status; exit_code = $exit; command = $cmd; evidence = @($ev); notes = $notes }
}
$ai  = J "$A\V012-A-INSTALL.json";  $ant = J "$A\V012-A-NEWTERM.json"; $ari = J "$A\V012-A-REINSTALL.json"
$tam = J "$A\V012-TAMPER.json";     $rel = J "$A\V012-REL-PREFIX.json"; $for = J "$A\V012-FOREIGN.json"
$au  = J "$A\V012-A-UNINSTALL.json"; $aua = J "$A\V012-A-UNINSTALL-AGAIN.json"
$bi  = J "$A\V012-B-INSTALL.json";  $bnt = J "$A\V012-B-NEWTERM.json"; $bu = J "$A\V012-B-UNINSTALL.json"
$cr  = J "$A\V012-CWD-REL.json";    $co  = J "$A\V012-CWD-OTHER.json"
$checks = @(
  (C 'V0-REPAIR' 'prereq' $false 'PASS' $null 'Invoke-V012Cleanup V0-REPAIR (steps/00-resume.ps1)' 'resume.json' 'PathRestored=no-backup: nessun tentativo precedente di questo pacchetto; nulla toccato. Esisteva %USERPROFILE%\axiom-winval-work della prima esecuzione (pacchetto 20261208): rinominata in axiom-winval-work-20261209T150051Z, non cancellata.'),
  (C 'V0-ENV' 'prereq' $false 'PASS' $null 'Save-Json machine.json (Get-MachineInfo)' 'machine.json' 'elevated False, native_arch amd64, git 2.54.0.windows.1, powershell_51 True. smart_app_control Off, profile_non_ascii False, console_encoding utf-8, developer_mode True, prefix_exists False, prefix_in_user_path False. Execution policy: nessuna GPO (MachinePolicy/UserPolicy Undefined).'),
  (C 'V0-INTEGRITY' 'prereq' $false 'PASS' $null 'Save-Json integrity-before.json (Test-PackageIntegrity)' 'integrity-before.json' '15 file, Bad vuoto. Hash della tabella del par. 1 verificati anche singolarmente (refs-check.json, tutti Match True; VERSION = 0.0.0-dev+73a5de1bdf13).'),
  (C 'V0-UNBLOCK' 'prereq' $false 'PASS' $null 'Get-ChildItem -LiteralPath $P -Recurse -File | Unblock-File' 'unblock.json' 'Nessun file aveva Zone.Identifier; integrita invariata dopo Unblock-File.'),
  (C 'V0-BUNDLE' 'prereq' $false 'PASS' 0 'git bundle list-heads repo\axiom.bundle' 'bundle-heads.json' 'Exit 0, Match True (main 5ac453e, axiom/m2-dist 73a5de1).'),
  (C 'V012-SETUP' 'AXI-012' $false 'PASS' 0 'New-Clone axiom-73a5de1 73a5de1...; Save-UserPathBackup; snapshot' @('AXI-012/clone.json','AXI-012/user-path-backup.json','AXI-012/repo-before.txt','AXI-012/git-status-before.txt') 'CloneExit 0, CheckoutExit 0, BundleVerifyExit 0, Head 73a5de1bdf13..., Tree da9aee1a.... PATH utente originale: ExpandString, 20 voci, con ; finale.'),
  (C 'V012-A-INSTALL' 'AXI-012' $true 'PASS' $ai.Result.Exit 'install.ps1 -AddToPath (cwd = clone)' 'AXI-012/V012-A-INSTALL.json' 'installed <Prefix>\axiom.exe (0.0.0-dev+73a5de1bdf13) + added <Prefix> to the user PATH; hash installato = dist; nessun residuo.'),
  (C 'V012-A-PATH' 'AXI-012' $true 'PASS' $null 'Get-UserPathRaw' 'AXI-012/V012-A-PATH.json' 'Kind ExpandString; voci = originali nello stesso ordine + Prefix in coda, una volta.'),
  (C 'V012-A-NEWTERM' 'AXI-012' $true 'PASS' $ant.Exit 'Test-NewTerminal V012-A-NEWTERM' 'AXI-012/V012-A-NEWTERM.json' 'resolved=<Prefix>\axiom.exe; JSON "command": "version", version 0.0.0-dev+73a5de1bdf13. Lo stderr contiene solo un record CLIXML di avanzamento di PowerShell ("Preparazione dei moduli per il primo utilizzo"), non un errore.'),
  (C 'V012-A-REINSTALL' 'AXI-012' $true 'PASS' $ari.Result.Exit 'install.ps1 -AddToPath' 'AXI-012/V012-A-REINSTALL.json' 'installed ... senza nuovo added; Prefix una sola volta nel PATH; hash = dist; nessun residuo.'),
  (C 'V012-TAMPER' 'AXI-012' $true 'PASS' $tam.Result.Exit 'install.ps1 (Dist = copia manomessa)' 'AXI-012/V012-TAMPER.json' 'exit 1, "checksum mismatch for windows-amd64/axiom.exe"; binario installato invariato; nessun residuo.'),
  (C 'V012-REL-PREFIX' 'AXI-012' $true 'PASS' $rel.Result.Exit 'install.ps1 -Prefix rel\axiom' 'AXI-012/V012-REL-PREFIX.json' 'exit 2, "-Prefix must be an absolute path"; nessuna cartella rel nel clone (confermato da V012-REPO).'),
  (C 'V012-FOREIGN' 'AXI-012' $true 'PASS' $for.Install.Exit 'install.ps1 -Prefix <W>\foreign ; install.ps1 -Uninstall -Prefix <W>\foreign' 'AXI-012/V012-FOREIGN.json' "install exit $($for.Install.Exit) 'exists and is not Axiom: not replaced'; uninstall exit $($for.Uninstall.Exit) 'is not Axiom: not removed'; hash del file estraneo invariato ($($for.HashBefore))."),
  (C 'V012-ELEVATED' 'AXI-012' $true 'PASS' 2 'install.ps1 da Windows PowerShell elevata (eseguito dal proprietario)' @('AXI-012/elevated-output.txt','AXI-012/V012-ELEVATED-state-after.json') 'Proprietario: exit=2, "ERROR: refusing to run elevated: Axiom installs per user (pass -AllowAdmin to override)". Lanciato senza -Dist da C:\WINDOWS\system32. Installazione invariata dopo il passo.'),
  (C 'V012-A-UNINSTALL' 'AXI-012' $true 'PASS' $au.Result.Exit 'install.ps1 -Uninstall' 'AXI-012/V012-A-UNINSTALL.json' 'removed <Prefix>\axiom.exe + removed <Prefix> from the user PATH; Prefix assente; voci = originali. Valore grezzo diverso per progetto: l originale terminava con ";" (voce vuota finale), l installer riscrive solo le voci non vuote; unica differenza il ";" finale.'),
  (C 'V012-A-UNINSTALL-AGAIN' 'AXI-012' $true 'PASS' $aua.Result.Exit 'install.ps1 -Uninstall' 'AXI-012/V012-A-UNINSTALL-AGAIN.json' 'exit 0, "axiom is not installed in <Prefix>"; PATH invariato.'),
  (C 'V012-B-INSTALL' 'AXI-012' $true 'PASS' $bi.Result.Exit 'Set-UserPathRaw <una voce>; install.ps1 -AddToPath' @('AXI-012/V012-B-path-set.json','AXI-012/V012-B-INSTALL.json') 'installed ... + added ...; hash = dist; nessun residuo.'),
  (C 'V012-B-PATH' 'AXI-012' $true 'PASS' $null 'Get-UserPathRaw' 'AXI-012/V012-B-PATH.json' 'Raw esattamente %USERPROFILE%\AppData\Local\Microsoft\WindowsApps;<Prefix>, Kind ExpandString (regressione P1 assente).'),
  (C 'V012-B-NEWTERM' 'AXI-012' $true 'PASS' $bnt.Exit 'Test-NewTerminal V012-B-NEWTERM' 'AXI-012/V012-B-NEWTERM.json' 'Come V012-A-NEWTERM (stesso record CLIXML innocuo su stderr).'),
  (C 'V012-B-UNINSTALL' 'AXI-012' $true 'PASS' $bu.Result.Exit 'install.ps1 -Uninstall' 'AXI-012/V012-B-UNINSTALL.json' 'removed ... ; Raw esattamente %USERPROFILE%\AppData\Local\Microsoft\WindowsApps; Prefix rimosso.'),
  (C 'V012-PATH-RESTORED' 'AXI-012' $true 'PASS' $null 'Restore-UserPath' 'AXI-012/path-restored.json' 'Restored True (valore grezzo e tipo identici al backup).'),
  (C 'V012-CWD-REL' 'AXI-012' $true 'PASS' $cr.InstallExit 'cwd=<pacchetto>\dist; install.ps1 relativo senza -Dist -Prefix <W>\cwd-prefix-rel; poi -Uninstall' 'AXI-012/V012-CWD-REL.json' "Regressione PSScriptRoot assente. InstallExit 0 'installed ...\cwd-prefix-rel\axiom.exe (0.0.0-dev+73a5de1bdf13)' (piu la riga 'note: ... is not on the user PATH', attesa senza -AddToPath); InstalledHash = DistHash; UninstallExit $($cr.UninstallExit) 'removed ...'; PrefixRemoved True; CwdUnchanged True; InstallErr vuoto."),
  (C 'V012-CWD-OTHER' 'AXI-012' $true 'PASS' $co.InstallExit 'cwd=<W>\altra cartella e-grave; install.ps1 assoluto senza -Dist -Prefix <W>\prefisso e-grave; poi -Uninstall' 'AXI-012/V012-CWD-OTHER.json' "Regressione PSScriptRoot assente con spazio e lettera non ASCII. InstallExit 0, InstalledHash = DistHash, UninstallExit $($co.UninstallExit), PrefixRemoved True, CwdUnchanged True; percorsi con e-grave decodificati correttamente; InstallErr vuoto."),
  (C 'V012-REPO' 'AXI-012' $true 'PASS' $null 'Get-TreeSnapshot + git status --porcelain --ignored, prima/dopo' @('AXI-012/repo-before.txt','AXI-012/repo-after.txt','AXI-012/git-status-before.txt','AXI-012/git-status-after.txt','AXI-012/repo-diff.txt') 'repo-diff.txt vuoto (294 voci prima e dopo, git status vuoto prima e dopo): AC01.')
)
$summary = [ordered]@{
  package = 'axiom-windows-validation-20261209-axi012'
  commits = [ordered]@{ 'AXI-012' = $C012 }
  agent = [ordered]@{ product = 'Claude Code'; model = 'claude-opus-5-5'; shell = 'PowerShell (step eseguiti con Windows PowerShell 5.1 powershell.exe -NoProfile -ExecutionPolicy Bypass -File)' }
  started_at = '2026-12-09T15:00:50Z'
  finished_at = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
  machine = $machine
  resumed_previous_attempt = $false
  checks = $checks
  tasks = [ordered]@{ 'AXI-012' = [ordered]@{ windows = 'PASS'; macos = 'BLOCKED'; macos_reason = 'nessuna macchina macOS disponibile' } }
  deviations = @(
    [ordered]@{ original = '(nessuno)'; substitute = 'steps/02-refs.ps1: verifica aggiuntiva in sola lettura degli hash della tabella del par. 1'; reason = 'Controllo incrociato aggiuntivo. La prima esecuzione serializzava VERSION con le NoteProperty del provider (~99 MB, difetto dello script del validatore, non del pacchetto). Script corretto con un cast [string] e rilanciato; il file e stato sovrascritto. Nessun impatto sui controlli.' },
    [ordered]@{ original = 'Giro A in un unico passo'; substitute = 'steps/21-axi012-a.ps1 (A-INSTALL..FOREIGN) + V012-ELEVATED dal proprietario + steps/21b-axi012-a-uninstall.ps1 (A-UNINSTALL, A-UNINSTALL-AGAIN)'; reason = 'V012-ELEVATED deve precedere V012-A-UNINSTALL e richiede l intervento del proprietario.' },
    [ordered]@{ original = 'Ordine 23-axi012-repo poi 24-axi012-cwd'; substitute = '24-axi012-cwd eseguito prima di 23-axi012-repo'; reason = 'V012-REPO per ultimo, cosi copre ogni esecuzione dell installer. I passi 24 non usano il clone.' },
    [ordered]@{ original = '(nessuno)'; substitute = 'Lettura eventi CodeIntegrity/Operational (01-prereq, 90-close) e verifica Zone.Identifier (01-prereq)'; reason = 'Evidenza aggiuntiva facoltativa prevista dal par. 0; lettura senza privilegi riuscita.' }
  )
  user_path_restored = $true
  prefix_removed = $true
  source_untouched = $true
  open_questions = @()
}
Save-Text "$E\summary.json" (ConvertTo-Json -InputObject $summary -Depth 8)
