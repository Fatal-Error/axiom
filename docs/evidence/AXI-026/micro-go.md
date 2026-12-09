# AXI-026 — Modalità Micro nativa nella CLI Go

Codice: commit `a1ecf39` (branch `axiom/m6-micro`, base `d234e47`). Toolchain `go1.27.4 linux/amd64` (`.build/toolchain`), `GOTOOLCHAIN=local GOFLAGS=-mod=readonly`. Linux; la validazione nativa Windows è nel pacchetto unico di AXI-028.

## Implementazione (riuso, nessuna riprogettazione)

- `internal/domain/micro.go`: `Fingerprint` (sha256 dei byte di `request.md` + JSON ordinato di `{policy, milestones, tasks}` con serializzazione identica a `json.dumps(sort_keys=True, ensure_ascii=False)` del tracker Lite), `LoadIn`, `CheckMicroDir` (`.axiom` symlink rifiutata), `MicroState`. `validate.go`: `ValidateIn`/`ValidateMicro`, `baseline.fingerprint_mismatch`. `ExecutionPolicy.InitialTask`/`ReleaseTask` diventano `*string` (il `null` di Lite fa round-trip); `Evidence.SHA256` opzionale.
- `internal/store`: `Scope` e `WriteIn`/`UpdateIn` (stesso lock, CAS e validazione prima e dopo; in Micro l'evento è aggiunto a `events.jsonl` con sostituzione atomica `Replace` prima di `tasks.json`; file non regolari rifiutati, mai scritti attraverso symlink).
- `internal/lifecycle`: scope variadico su tutte le transizioni (Macro invariata); `micro.go` con `NewMicro` (porta di `micro_new`), `Approve`, claim Micro su branch locale o worktree registrato, evidenze locali con SHA-256, controllo del gate.
- `cmd/axiom`: `--micro` globale, `new`, `approve`; `validate` mostra l'impronta anche quando le scritture sono rifiutate; `status` con `micro` e `claim_id`; `claim` restituisce `claim_id`.
- Template (`AGENTS.md`, protocollo; `CLAUDE.md` rimanda ad `AGENTS.md`) solo con `axiom --micro`; versione template 0.2.0, così `axiom init --apply` aggiorna le istruzioni gestite non personalizzate dei progetti esistenti. README e `docs/CLI-CONTRACTS.md` aggiornati.

## AXI-026-AC01 — parità e concorrenza: PASS

| Garanzia (AXI-025-AC01/AC02) | Test |
|---|---|
| bozza non eseguibile; `approve` con CAS, impronta ≥12 caratteri del piano mostrato, gate per milestone; eventi; Macro intatta | `TestMicroLifecycleAndMacroUntouched` |
| piano o richiesta modificati → scritture rifiutate, impronta nuova visibile, nuova `approve` | `TestMicroPlanChangeNeedsNewApproval` |
| `new` rifiutato con lavorazione attiva o claim vivi, CAS obsoleta, agenti della lavorazione precedente respinti | `TestMicroResetGuardsAndStaleAgents` |
| stato malformato solo con `--cancel`; revisione monotona dopo perdita di `tasks.json`; evento malformato senza limite sicuro → rifiuto senza cancellare; file non regolare mai azzerato | `TestMicroBrokenOrLostStateIsRecoverable` |
| symlink `events.jsonl`/`.gitignore`/`.axiom` mai attraversati | `TestMicroSymlinksAreNeverWrittenThrough` |
| evidenze confinate in `.axiom/evidence/`, SHA-256 a review e done | `TestMicroEvidencePaths`, `TestMicroLifecycleAndMacroUntouched` |
| regole evidenze Macro invariate | `TestMacroEvidenceRulesUnchanged` |
| gate dipendente da tutti i micro-task; head del gate deve contenere ogni micro-task integrato | `TestMicroGateValidatesTheWholeWork` |
| claim su worktree registrato / branch locale; Macro rifiuta ancora `--worktree` | `TestMicroClaimsInRegisteredWorktrees` |
| **processi distinti in concorrenza**: 4 processi contendono lo stesso micro-task (un solo vincitore), 6 micro-task della stessa richiesta reclamati e poi inviati in parallelo da processi separati con ritentativi su exit 3; nessuna scrittura persa (revisione = iniziale + 12, 6 eventi claim e 6 submit) | `TestMicroConcurrentAgentProcesses` (5 esecuzioni ripetute: PASS) |
| piano approvato da Lite (testo non ASCII, virgolette, tab, HTML) valido in Go con la stessa impronta | `TestLiteApprovedMicroPlanIsValidInGo` |

Comandi ed esiti (al commit `a1ecf39`):

- `go vet ./...` → exit 0; `GOOS=windows go vet ./...` → exit 0.
- `go test -race -count=1 ./...` → exit 0 (tutti i 9 pacchetti ok).
- `go test -count=1 -run ConcurrentAgent ./cmd/axiom` ripetuto 5 volte → 5/5 ok.
- `python3 scripts/verify.py` → `2/2 PASS`.

## AXI-026-AC02 — istruzioni solo CLI Go, ciclo senza Python: PASS

- `TestInstalledInstructionsUseOnlyTheGoCLI`: `AGENTS.md`, `CLAUDE.md`, protocollo e DoD generati non citano `tasks.py` né Python e descrivono `axiom --micro new|approve`, `--fingerprint`, `--worktree`. `TestAutonomySectionMatchesProtocol` resta verde (Autonomy identica al protocollo del repository; l'eccezione per gli agenti Micro è solo nella sezione Micro). `CLAUDE.md` (Claude Code) e `AGENTS.md` (Codex) portano le stesse regole.
- `micro-cycle-no-python.sh` (in questa cartella), eseguito con `env -i HOME=$HOME PATH=<dir con solo axiom, git e utilità POSIX>` (lo script verifica che `python3` non sia nel PATH): `axiom init` su un progetto nuovo, `new`, piano, `validate` (impronta), `approve`, due agenti in due worktree che reclamano e inviano dalla propria cartella con `--root` verso il checkout principale, review, merge, `done`, gate DEEP. Esito:

```
new Micro work (previous: none)
fingerprint 42d72977928f
approve
micro state: completed
macro valid: true
events: 13
git status: 0 changes
```

## Limitazioni

- Il collaudo E2E con il binario distribuito, i progetti esistenti e Windows nativo è AXI-028.
- I test di interruzione a ogni mutazione del filesystem di Lite (iniezione di crash nel processo Python) non sono portati come tali: l'ordine delle scritture è lo stesso (eventi prima di `tasks.json`, `tasks.json` per ultimo in `new`) ed è coperto dai test di stato perso o malformato.
- `.axiom/tasks.json` non ha backup `.bak` (lavorazione locale senza storia, come in Lite).
- Il repository Axiom continua a governarsi con il tracker Lite fino al cutover (fuori ambito).

## Round 2 (review DEEP round 1: CHANGES_REQUESTED, rev 153)

- **P1 corretto:** in Micro `submit` senza `--head` usava l'HEAD del checkout da cui si scrive (il principale, con `--root`), non il lavoro dell'agente nel worktree. Ora usa la punta del branch del claim (`refs/heads/<branch>`); in Macro resta `HEAD`. Protocollo installato e `docs/CLI-CONTRACTS.md` aggiornati. Regressione in `TestMicroClaimsInRegisteredWorktrees`: commit nel worktree, HEAD del principale spostato, submit senza `--head` → `head_sha` = punta del branch. Verificato che il test fallisce senza la correzione.
- P3: follow-up in `docs/evidence/M6-MICRO/followups.md`, non corretti.
- `go vet ./...` exit 0; `go test -race -count=1 ./...` exit 0 (tutti i pacchetti).
