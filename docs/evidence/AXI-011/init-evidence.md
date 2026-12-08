# AXI-011 — Init sicuro e template — evidenza

Branch `axiom/m2-init`, claim provvisorio (AXI-010 in REVIEW, stesso blocco M2-INIT). Codice: `internal/project/init.go`, `templates/` (file incorporati, versione 0.1.0), comando `axiom init` in `cmd/axiom/main.go`, `store.SyncDir` esportato. Contratto e procedura di backup/recovery: docs/CLI-CONTRACTS.md, sezione "Init".

## Comandi (Linux x86_64, Go 1.27.4 locale, GOTOOLCHAIN=local GOFLAGS=-mod=readonly)

| Comando | Esito |
|---|---|
| `gofmt -l cmd internal templates` | nessun file |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, lifecycle, project, store, templates) |
| `python3 scripts/verify.py` | 2/2 PASS |
| Smoke su repository temporaneo con `AGENTS.md` preesistente: `axiom init --plan --adapters claude`, `--apply`, nuova `--apply` | plan: AGENTS.md keep-foreign con proposta, 10 create; apply: 12 file scritti e backup; seconda apply: niente scritto, nessun backup; `tasks.py validate` e `axiom validate` sul tracker generato: OK |

## AC01 — seconda esecuzione idempotente; personalizzazioni e task intatti

- `TestInitIdempotentAndPreservesCustomizations`: `--plan` non scrive; il tracker generato è valido per il dominio Go; la seconda apply non scrive, non crea backup e lascia l'albero identico; dopo la personalizzazione di `AGENTS.md`, la modifica di `tasks.json` (milestone autorizzata) e di `docs/PROGRESS.md`, la apply li lascia intatti (keep-customized con proposta, keep-project) e la successiva è di nuovo un no-op.
- `TestInitUpdatesUnmodifiedManagedFilesWithBackup`: un file gestito non modificato ma scritto da un template precedente viene aggiornato, con l'originale in `files/` del backup, journal `complete` e `.axiom/backup/.gitignore`.
- `TestInitNeedsExplicitInputForAmbiguities`: branch di integrazione ambiguo, branch non valido e adattatore sconosciuto rifiutati (input); la config scritta diventa autorevole e un'opzione contraddittoria è rifiutata; i template riportano il branch configurato.
- `templates`: `TestAutonomySectionMatchesProtocol` (sezione Autonomy identica a docs/DEVELOPMENT-PROTOCOL.md, D010), `TestRenderReplacesEveryPlaceholder`.

## AC02 — collisioni, symlink, path traversal e fallimento parziale; backup e recovery documentati

- `TestInitCollisionsAndForeignFiles`: `CLAUDE.md` estraneo mantenuto con proposta e non registrato nel manifest; `GEMINI.md` identico al template adottato senza riscrittura; i file creati una sola volta non sono nel manifest.
- `TestInitRefusesSymlinksAndUnsafePaths`: symlink sul file, symlink su una directory madre (`docs`), `.axiom` symlink, `.axiom/proposals` symlink, directory al posto di file e file al posto di directory → conflitto, `--apply` rifiuta, repository e directory esterna identici byte per byte. Traversal: manifest con `../victim.md` e config con `tracker = "../tasks.json"` rifiutati come input; `unsafePath` rifiuta `../x`, assoluti, `a/../../x`, backslash e vuoto.
- `TestInitPartialFailureRollsBack`: scenario con update (backup), proposta, ricreazione e manifest; il fallimento è iniettato prima di **ogni** scrittura a turno; ogni volta il progetto resta identico allo stato iniziale, il journal è `rolled-back` e la apply successiva completa.
- Backup e recovery automatici e manuali documentati in docs/CLI-CONTRACTS.md.

## Round 2 (review DEEP M2-INIT, CHANGES_REQUESTED)

- P2-1 (bloccante): `templates.Render` usava `strings.ReplaceAll` in ordine di mappa; ora `strings.NewReplacer` in una passata. Test: `TestRenderIsDeterministic` (valori simili a placeholder inseriti alla lettera, 50 render identici) e `TestInitIdempotentWithPlaceholderLikeValues` (progetto `P{{integration_branch}}{{project}}`: 10 apply successive senza scritture, albero identico).
- P2-2 (non bloccante, corretto): `data.plan.ambiguities` riporta le ambiguità della discovery; test `TestInitPlanReportsDiscoveryAmbiguities`.
- P3 rimanenti: docs/evidence/M2-INIT/followups.md.

## Limitazioni

- Una sostituzione di una directory con un symlink tra il controllo e la scrittura (attacco locale concorrente) non è esclusa; i percorsi sono ricontrollati subito prima di ogni scrittura e il rename non scrive mai attraverso un symlink finale.
- Un'interruzione del processo durante l'apply lascia il journal `in-progress`: la recovery è manuale (procedura documentata), non automatica.
- La modalità Micro non è nella CLI Go: i template lo dichiarano (Axiom Lite `scripts/tasks.py --micro`).
- Windows/macOS non verificati (AXI-024).
