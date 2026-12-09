# M3-VERIFY — follow-up

- **AXI-015 F4 (P3):** `--approve` approva quello che c'è su disco in quel momento. Serve `--approve --fingerprint <fp>`, come per l'approvazione dei piani micro.
- **AXI-015 F2 (P2 non bloccante, debito):** approvazioni legate a un segreto per utente, oppure salvate fuori dal repository. Oggi il confine è documentato: una git dir non creata localmente non è fidata.
- **AXI-015 F8 (P3):** su Windows un Job Object al posto di `taskkill /T`. Su POSIX resta il caso dei discendenti che chiamano `setsid`.
- **AXI-016 (P3):**
  - il controllo delle evidenze accetta come `blob` anche i symlink e rifiuta per errore i percorsi registrati non normalizzati (`d/../x.md`): andrebbe riusata la logica `ls-tree -z` del gate;
  - il controllo del manifest segue i symlink;
  - l'envelope di doctor ha `revision` 0;
  - in un partial clone `cat-file --batch-check` può scaricare oggetti mancanti.

## AXI-015 — round 2 (standard-reviewer-m3-verify-3, 6750756): CHANGES_REQUESTED → BLOCKED per D007

F1 risolto in tutti gli scenari: SIGTERM, SIGINT al gruppo, 34 segnali con ritardi casuali; nessun processo orfano.

**N1 — P2 bloccante, introdotto dalla correzione di F1.**
- In `internal/verify/verify.go` (`Run`), `pr.Status = StatusPass` è impostato prima del ciclo dei comandi.
- Un'interruzione che arriva dopo il controllo di `execute` e prima del controllo successivo del ciclo fa uscire dal ciclo con `break`. I comandi mai avviati vengono scartati senza essere contati da nessuna parte.
- Risultato: profilo `PASS` ed exit 0, anche con 0 risultati se l'interruzione cade tra lo `switch` e il ciclo.
- Riprodotto 2 volte su 400 con SIGTERM reali (17 e 21 comandi eseguiti su 40) e in modo deterministico con un contesto che si annulla alla chiamata N.
- Viola AC01 ("NOT_RUN distinto da PASS") e il contratto.
- **Correzione pronta, non applicata:** dopo il ciclo, se `len(pr.Results) < len(p.Commands)`:
  - profilo non `PASS`, con il motivo "interrupted: N commands not started";
  - comandi non avviati contati in modo che `ExitCode` non sia 0;
  - test di regressione con un contesto che si annulla alla chiamata N, per entrambe le finestre.

**N2 — P3:** `TestInterruptKillsTheTreeAndStopsTheRun` annulla il contesto appena esiste il file del pid. Se il file è ancora vuoto, `Atoi` restituisce 0 e `alive(0)` è vero, quindi il test può fallire in modo intermittente. Va atteso un contenuto non vuoto, come fa già il test CLI.

**Esito:** AXI-015 BLOCKED per la regola D007 ("the fix introduces a new blocking finding"). Il dipendente provvisorio AXI-016 viene bloccato prima, come prevede il protocollo. Il suo round 2 di review era in corso al momento del blocco.

Per sbloccare serve la decisione del proprietario sul round 3 di AXI-015: correzione di N1 e N2, poi nuova review. Dopo si rivaluta AXI-016. Il branch `axiom/m3-verify` non è integrato.
