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
- **Correzione (round 3, applicata a ebb9719):** dopo il ciclo, se `len(pr.Results) < len(p.Commands)`:
  - profilo non `PASS`, con il motivo "interrupted: N commands not started";
  - comandi non avviati contati in modo che `ExitCode` non sia 0;
  - test di regressione con un contesto che si annulla alla chiamata N, per entrambe le finestre.

**N2 — P3:** `TestInterruptKillsTheTreeAndStopsTheRun` annulla il contesto appena esiste il file del pid. Se il file è ancora vuoto, `Atoi` restituisce 0 e `alive(0)` è vero, quindi il test può fallire in modo intermittente. Va atteso un contenuto non vuoto, come fa già il test CLI.

**Esito:** AXI-015 BLOCKED per la regola D007 ("the fix introduces a new blocking finding"). Il dipendente provvisorio AXI-016 viene bloccato prima, come prevede il protocollo. Il suo round 2 di review era in corso al momento del blocco.

Per sbloccare serve la decisione del proprietario sul round 3 di AXI-015: correzione di N1 e N2, poi nuova review. Dopo si rivaluta AXI-016. Il branch `axiom/m3-verify` non è integrato.

## AXI-016 — round 2 (standard-reviewer-m3-verify-4, 037b776): CHANGES_REQUESTED

L'esito è arrivato dopo il blocco, quindi non è registrato nel tracker: va registrato alla ripresa.

- F1 e F2 sono corretti. Le mutazioni (vecchio `git branch --no-merged`; exit 1 di handoff su un tracker non valido) vengono rilevate dai test.
- Il cumulativo resta in sola lettura e non contiene nuovi difetti nel codice.

**E1 — P2 bloccante, sulla veridicità dell'evidenza.**
- `docs/evidence/AXI-016/doctor-evidence.md` dice che gli esiti dei comandi "sono nel commit di submit". È falso: i commit di submit (3ba9fea, 5ec93b3) contengono solo `tasks.json` e un titolo.
- La stessa frase compare in `docs/evidence/AXI-015/verify-evidence.md`.
- Gli esiti reali delle suite (tutte verdi a ogni head, eseguite dal coordinatore e dai reviewer) non sono registrati nei file di evidenza.
- Correzione da fare alla ripresa, per entrambi i task: sostituire la frase con una tabella di comandi ed exit code all'head inviato, come nell'evidenza di AXI-014.

**P3:**
- nel contratto, "non leggibile (JSON o schema)" va scritto come "struttura/`schema_version`", per non confonderlo con i codici di validazione `schema.*` (che danno exit 0);
- `head_sha` delle evidenze non ha un controllo di formato: `HEAD` scritto a mano viene risolto sull'HEAD corrente.

## Round 3 (block-reviewer-m3-verify-5, 57475b1): APPROVED per AXI-015 e AXI-016

N1 ed E1 sono risolti. N1 è coperto in tutte le finestre e le mutazioni vengono rilevate. La prova con segnali reali (1100 esecuzioni) non ha dato nessuna exit 0 né nessun PASS per esecuzioni incomplete.

Follow-up P3:
- docs/CLI-CONTRACTS.md, sezione Report di verify: `summary` va descritto includendo `not_started`.
- "Un'esecuzione interrotta non dà mai exit 0" è troppo forte. Un segnale che arriva dopo l'ultimo controllo dà exit 0 con un report completo e veritiero. Formulazione corretta: "un'esecuzione con comandi non eseguiti non dà mai exit 0".
- Un'interruzione prima di un profilo dà exit 3, come un profilo non approvato. Per distinguerli va letto il motivo "interrupted before start".
- N2: possibile test intermittente, ancora aperto (non è fallito in 30 ripetizioni).
