# M3-COMPAT — follow-up (AXI-024, review DEEP 2026-12-09)

AXI-024 DONE: Windows nativo a 18243be (runner PARTIAL accettato dal proprietario, unico skip POSIX), macOS BLOCKED per decisione del proprietario. La prova macOS nativa resta obbligatoria prima della release multipiattaforma.

- P2 non bloccante: `native-validation.md` cita le evidenze AXI-012 della stessa esecuzione come "registrate sul branch di AXI-012"; la registrazione avviene con la ripresa di AXI-012 (docs/evidence/AXI-012/).
- P3: sezione "Esito atteso" di `native-validation.md` superata ("con Modalità sviluppatore tutto PASS"): su Windows l'esito massimo è PARTIAL per `TestDetectReadsNoContentAndRunsNoCode`.
- P3: `tools/winval.ps1` e `manifest.json` del pacchetto di validazione non sono nello zip né nel repository; i log grezzi committati permettono comunque la riverifica.
- P3: variante Windows di `TestDetectReadsNoContentAndRunsNoCode` ("nessun hook eseguito").
- P3: `symlinkOrSkip` in `TestSubmitRejectsInvalidEvidenceAndHeads` precede la tabella dei casi.
- P3 (già noti): etichetta "another writer holds the lock" per ogni errore di `LockFileEx`; corsa alla prima creazione del file di lock.
