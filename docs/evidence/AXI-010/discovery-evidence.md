# AXI-010 — Discovery repository e configurazione — evidenza

Branch `axiom/m2-init` (base edc6ac0). Codice: `internal/project/detect.go`, `internal/project/config.go`, comando `axiom detect` in `cmd/axiom/main.go`. Contratto: docs/CLI-CONTRACTS.md, sezione "Discovery, config e manifest".

## Comandi (Linux x86_64, Go 1.27.4 locale, GOTOOLCHAIN=local GOFLAGS=-mod=readonly)

| Comando | Esito |
|---|---|
| `gofmt -l cmd internal` | nessun file |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, lifecycle, project, store) |
| `python3 scripts/verify.py` | 2/2 PASS |
| `go run ./cmd/axiom detect` sul repository Axiom | exit 0: stack go@., branch di integrazione main, adattatori claude/copilot/gemini, nessuna ambiguità, `open_fields` vuoto |

## AC01 — Go/Rust/Node/PHP/Python e monorepo misto; ambiguità esplicite

- `TestDetectPolyglotMonorepo`: go e compose alla radice, rust, php, due node, python a profondità 4; esclusi `node_modules`, cartelle nascoste, profondità 5 e un `go.mod` symlink; `monorepo=true`; ambiguità esplicita per node+python nella stessa cartella; adattatori e documenti rilevati; config proposta valida.
- `TestDetectIntegrationBranchAmbiguities`: main e master entrambi presenti → nessuna scelta, ambiguità, `open_fields=[integration_branch]`; nessun branch convenzionale → ambiguità; repository senza commit → branch corrente; HEAD staccato riportato; repository annidato riportato e non ispezionato; directory fuori da Git rifiutata.
- `TestConfigRoundTrip`, `TestConfigParseRejects` (15 casi), `TestConfigValidate`, `TestManifestStrict` (11 casi): config e manifest versionati, rendering deterministico, parser e validazione stretti.

## AC02 — nessuna lettura di segreti né esecuzione di codice del progetto

- Per costruzione: il rilevamento usa solo `filepath.WalkDir` (nomi e tipi) e `os.Lstat`; nessuna apertura di file del progetto. Git solo in lettura tramite `store.GitOut` (variabili `GIT_*` rimosse).
- `TestDetectReadsNoContentAndRunsNoCode`: `package.json`, `setup.py`, `.env` e `config/credentials.json` resi illeggibili (chmod 000) → gli stack sono comunque rilevati per nome e nessun errore. Script `preinstall`/`postinstall`, `setup.py`, `Makefile` e un hook `core.fsmonitor` scrivono un file sentinella se eseguiti; controllo positivo: `git status` fa scattare la trappola; dopo `Detect` la sentinella non esiste.

## Limitazioni

- Test di illeggibilità saltato se eseguito come root (i permessi non vincolano root).
- Il rilevamento non distingue workspace dichiarati (es. `workspaces` in package.json) perché richiederebbe di leggere i file: le cartelle con marker sono riportate singolarmente.
- Windows/macOS non verificati (AXI-024).
