# AXI-028 — Collaudo finale Macro e Micro: Linux (AC01) e pacchetto Windows (AC02)

Commit sotto test: `bb7cec5cff9790b120c5dfe936dabea4e7bb3df8` (branch `axiom/m6-gate`, base `dd7d557` con AXI-026 e AXI-027 DONE). Toolchain `go1.27.4`, Linux amd64.

## AC01 — Linux, binario della distribuzione: PASS

1. **Distribuzione:** `python3 scripts/dist.py --out <dir>` → `0.0.0-dev+bb7cec5cff97`, 6 target; `SHA256SUMS` della distribuzione `a7622eb8cd62cbb623d14a9c921431beb015309e02ea4fc90ecb32e7e7aee86b`.
2. **Installazione:** `sh install.sh --dist <dir> --prefix <prefisso isolato>` → exit 0, `installed …/axiom (0.0.0-dev+bb7cec5cff97)`. Hash installato `e1fd2707df0b835669fef50f733ae4f2eb5c82168207aaef953038b92480e323` = `linux-amd64/axiom` della distribuzione. `axiom version` → `go1.27.4 linux amd64`.
3. **Collaudo E2E (`e2e/e2e_test.go`):** usa solo il binario installato, ogni comando in un processo distinto. Comando:
   `AXIOM_E2E_BIN=<prefisso>/axiom AXIOM_E2E_EXISTING=<clone di gatling.bundle a 96c7632> go test -count=1 -v ./e2e`
   Eseguito 3 volte, exit 0 ogni volta: `TestE2ENewProject` PASS, `TestE2EExistingProjects/gatling` PASS. Il progetto esistente è un clone della sorgente e lo è di nuovo dentro il test: lo snapshot della sorgente prima e dopo coincide, mai il repository reale.

   Per ciascun progetto (nuovo: `git init`; esistente: Gatling, tracker Lite con 49 task e GAT-001 BLOCKED):
   - **Adozione:** `init --plan`, `init --apply --adapters claude`, `validate`. Le regole Micro sono in `AGENTS.md` o, se `AGENTS.md` è del progetto, nella proposta `.axiom/proposals/AGENTS.md`.
   - **Macro:** il proprietario autorizza la milestone `E2E` (commit). E2E-001 STANDARD e il gate E2E-002 DEEP: claim su branch, commit, submit con evidenza committata, review dell'owner rifiutata, review indipendente, merge, `done --integrated`. Poi `validate` e `doctor` exit 0.
   - **Micro** (4 micro-task sul nuovo, 3 sull'esistente, più il gate DEEP):
     - `new`; la bozza non è reclamabile; `validate` dà l'impronta; `approve --fingerprint`.
     - Un worktree per agente. Ogni agente reclama il suo micro-task in un **processo distinto e in concorrenza**, mentre 3 processi si contendono MT-001: **un solo vincitore**.
     - Tutti fanno commit nel worktree e **inviano in concorrenza** con evidenza locale SHA-256. Revisione finale = iniziale + 2·n: **nessuna scrittura persa**; n+1 eventi `claim`.
     - Review, merge, `done`, gate claim/submit/review deep/done → `completed`.
     - `tasks.json` Macro byte-identico prima e dopo; nessun file Micro visibile a Git; `validate` exit 0.
4. **Regressioni:**
   - `go vet ./...` exit 0;
   - `GOOS=windows go vet ./...` exit 0;
   - `go test -race -count=1 ./...` exit 0 (10 pacchetti, compresi `e2e`, i test Micro di AXI-026 e la suite Macro);
   - `python3 scripts/verify.py` `2/2 PASS`.
5. **Progetto esistente inizializzato con la CLI precedente:**
   - Inizializzato con la distribuzione `0.0.0-dev+01b5d8293f65`, il cui protocollo dice "Micro mode … not yet available".
   - `axiom init --apply` della nuova distribuzione dà `update` su `AGENTS.md` e `docs/DEVELOPMENT-PROTOCOL.md`, entrambi gestiti e non personalizzati, e lascia invariati gli altri file.
   - Il protocollo contiene `axiom --micro new`, `validate` è OK e `--micro new` parte.
6. **Disinstallazione:** `install.sh --uninstall --prefix …` exit 0, binario rimosso.

Limitazioni: un solo progetto esistente reale (copia di Gatling); il repository Axiom non è usato come progetto esistente perché la sua milestone aperta occuperebbe l'unico blocco di review consentito. macOS: BLOCKED, nessuna macchina disponibile.

Prova generale del runner nativo su Linux (`tests/native_package.py --goos linux`, `run-native.sh` sul checkout pulito di `bb7cec5`, con `AXIOM_E2E_BIN` e `AXIOM_E2E_EXISTING` come nel pacchetto Windows): exit 0, `pass=138 fail=0 skip=0`, `TestE2EExistingProjects/gatling` PASS, checkout pulito dopo l'esecuzione.

AC02 (pacchetto Windows unico): `windows-package.md`.
