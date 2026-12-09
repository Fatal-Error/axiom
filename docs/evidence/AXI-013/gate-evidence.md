# AXI-013 — Gate M2 inizializzazione — evidenza

Branch `axiom/m2-gate`, base 3fcf4c9 (main con AXI-012 DONE, tracker rev 109). Ambiente: Linux x86_64, Go 1.27.4 locale (`GOTOOLCHAIN=local`, `GOFLAGS=-mod=readonly`), Python 3.

## Audit della milestone M2 (gate escluso)

| Task | Modo | Stato | Integrato | Review |
|---|---|---|---|---|
| AXI-010 Discovery repository e configurazione | STANDARD | DONE | 728893a | deep (blocco M2-INIT), deep-reviewer-m2-init-1, head a606101 |
| AXI-011 Init sicuro e template | DEEP | DONE | 728893a | deep, deep-reviewer-m2-init-2, head 02ac9e1. Round 1 CHANGES_REQUESTED (P2-1 render non deterministico), corretto |
| AXI-012 Distribuzione CLI e installer | STANDARD | DONE | 63cda47 | block, standard-reviewer-axi012-2, head e85970b. Windows nativo 18/18 PASS, macOS BLOCKED |

Follow-up aperti, nessuno bloccante:
- docs/evidence/M2-INIT/followups.md: I1–I8;
- docs/evidence/AXI-012/dist-evidence.md: P3 delle review;
- docs/evidence/M2-DIST/followups.md: un P2 sui dati personali nelle copie della prima esecuzione, che spetta al proprietario, più i P3.

## Prova end-to-end con il CLI installato (`tests/test_init_gate.py`)

Il test costruisce la distribuzione per l'host con `scripts/dist.py` e la installa con `install.sh` in una HOME temporanea. Poi esegue il binario **installato**, in modalità headless (stdin chiuso, nessun TERM, timeout di 60 s per comando), su repository Git temporanei. Alla fine lo disinstalla e verifica che il binario sia stato rimosso. Il confronto prima/dopo (`tree()` di `tests/test_dist.py`) copre ogni voce, `.git` compreso, byte per byte.

- `test_new_repository`, su un repository nuovo con spazio e `è` nel percorso:
  - `--plan` non scrive nulla;
  - `--apply` scrive solo file dichiarati in `data.result.written` (più il backup in `.axiom/backup/`), comprende ogni `create` pianificato e lascia identiche tutte le voci preesistenti;
  - una seconda `--apply` ha `written` vuoto e lascia l'albero identico (idempotenza);
  - il `tasks.json` generato è valido sia per `scripts/tasks.py validate` sia per `axiom validate`.
- `test_populated_repository_loses_nothing`, su un repository già popolato: `AGENTS.md`, `CLAUDE.md`, `docs/PROGRESS.md` e `tasks.json` propri, Go più `web/package.json`, una modifica non committata a `main.go`, un file non tracciato.
  - Nessun file preesistente cambia: indice, oggetti e working tree non committato sono intatti.
  - `AGENTS.md` e `CLAUDE.md` restano invariati, con le proposte in `.axiom/proposals/`.
  - `tasks.json` e `docs/PROGRESS.md` del progetto non vengono riscritti.
  - La seconda apply non scrive nulla.
- `test_missing_input_is_refused_headless`: con i branch `main` e `master` e senza `--integration-branch` l'esito è exit 2, stdout vuoto, la diagnostica su stderr indica `--integration-branch` e nulla viene scritto. Con l'opzione esplicita, apply e idempotenza riescono.
- `test_failed_apply_rolls_back_and_restore_from_journal` (ripristino):
  - Il fallimento è reale, non iniettato: `docs/` in sola lettura. La proposta viene scritta prima che `docs/` rifiuti il file successivo. Esito: exit 1, journal `rolled-back` con passi registrati, tutte le voci preesistenti identiche, nessun file non dichiarato fuori da `.axiom/backup/`.
  - Dopo una apply completa, la procedura manuale documentata (docs/CLI-CONTRACTS.md, Init) viene applicata a ogni voce del journal: `create` → rimuovere, `update` → ricopiare da `files/`. Riporta i file del progetto esattamente allo stato iniziale (escluso `.axiom/`).

## Suite eseguita

| Comando | Esito |
|---|---|
| `gofmt -l cmd internal templates` | nessun file |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, lifecycle, project, store, templates) |
| `python3 scripts/verify.py` | 2/2 PASS |
| `python3 tests/test_dist.py` | 7/7 OK |
| `python3 tests/test_init_gate.py -v` | 4/4 OK |
| `python3 tests/parity.py --ref <HEAD>` | exit 0 |

Test unitari Go che coprono gli stessi criteri (AXI-011):
- `TestInitIdempotentAndPreservesCustomizations`;
- `TestInitUpdatesUnmodifiedManagedFilesWithBackup`;
- `TestInitPartialFailureRollsBack`, con fallimento iniettato prima di ogni scrittura;
- `TestInitRefusesSymlinksAndUnsafePaths`;
- `TestInitCollisionsAndForeignFiles`.

## Criteri

- **AXI-013-AC01** (diff prima/dopo e test di idempotenza e ripristino): PASS. Le prove sono `tests/test_init_gate.py` e i test unitari sopra.
- **AXI-013-AC02** (CLI installabile e headless; nessuna perdita di dati): PASS.
  - Installazione e disinstallazione con `install.sh` sono provate su Linux da questo test. Windows è coperto dalla smoke nativa di AXI-012, 18/18 PASS a 73a5de1.
  - Ogni comando gira senza prompt con stdin chiuso. L'input mancante dà exit 2 senza scritture.
  - Nessun file preesistente cambia, né su un repository popolato né dopo un fallimento.

## Limitazioni

- La prova end-to-end di `init` con il CLI installato è eseguita solo su Linux.
  - Su Windows nativo sono stati eseguiti i test unitari di `internal/project` a 18243be (AXI-024): 14 PASS, 1 SKIP ammesso (`TestDetectReadsNoContentAndRunsNoCode`, permessi POSIX). Il codice di `internal/project` e `templates` è invariato da allora; `cmd/axiom/main.go` aggiunge solo `version`.
  - L'installer e `axiom version` sono verificati nativamente su Windows (AXI-012).
  - macOS: nessuna esecuzione nativa (BLOCKED, come in AXI-012 e AXI-024). La prova resta obbligatoria prima della release.
- Il ripristino dopo un'interruzione del processo (journal `in-progress`) resta manuale (I6). Il test esegue la procedura su un journal `complete`, non dopo un crash reale.
- Il test di rollback richiede un utente non root: con root viene saltato (skip esplicito).
- Follow-up P3 nuovo: `scripts/tasks.py validate` su un `tasks.json` estraneo (senza `tasks`) termina con un traceback `KeyError` invece di un errore di validazione. Riguarda solo il tracker Lite; `init` non riscrive quel file (keep-project, I3).
