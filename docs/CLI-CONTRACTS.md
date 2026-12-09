# Axiom — Contratti CLI e schema (AXI-002)

Stato: contratto di bootstrap M0. La CLI Go completa è M1; questo documento fissa i contratti che la implementeranno. Non una specifica finale: eventuali cambiamenti richiedono revisione esplicita.

## Exit codes (stabili, machine-readable)

| Code | Significato |
|---|---|
| 0 | successo |
| 1 | errore generico di runtime (I/O, parsing, stato invalido) |
| 2 | input non valido (argomenti, flags, JSON malformato) |
| 3 | stato non consentito (transizione illegale, task non ready, CAS mismatch) |
| 4 | Git/integrazione fallita (branch errato, SHA non ancestrale, repo non valido) |
| 5 | review/gate non soddisfatti (evidenza mancante, review pending, gate incompleto) |
| 6 | toolchain/ambiente mancante o non autorizzato |

Tracker Lite (`scripts/tasks.py`, D010): errori 1, argomenti 2 (argparse), conflitti 3 — lock occupato, revisione o claim non più correnti — con `CONFLICT` su stderr; nessuna ripetizione automatica.

Le code 1–6 sono stabili per automazione; testo umano su stderr, dati JSON su stdout. Nessuna code di successo diversa da 0.

## Output JSON (envelope versionato)

```json
{
  "schema_version": 1,
  "command": "status",
  "revision": 0,
  "data": { }
}
```

- `schema_version`: incrementato su breaking change del payload; i consumer devono ignorare campi sconosciuti.
- `command`: nome del comando che ha prodotto l'output (es. `status`, `ready`, `brief`).
- `revision`: revision di tasks.json al momento della lettura/scrittura (CAS base).
- `data`: payload specifico per comando; forma documentata per comando in M1 (AXI-006).
- Errori: stdout vuoto o envelope con `error` field? No — errori vanno su stderr come testo + exit code; stdout resta JSON solo per successo. Non promettere parsing di testo umano.

## Schema di tasks.json (bootstrap → Go)

- `schema_version: 2` (bootstrap Python). Go M1 mantiene il formato di lettura compatibile; migrazione versionata separata dallo stato live (AXI-004).
- Campi task: `id, milestone, title, priority, dependencies[], specification, deliverable, acceptance_criteria[{id, description}], execution_mode, mode_rationale, review_block, status, attempt, evidence[{acceptance_id, artifact, result, head_sha, sha256?}] (`sha256` solo per le evidenze Micro non committate), owner, claim_id, branch, worktree, base_sha, head_sha, integrated_sha, claimed_at, updated_at, review, blocker`.
- `revision`: intero, incrementato una volta per scrittura; CAS via `--expect-revision`.
- Invarianti (validate): vedi `docs/COMPATIBILITY-MATRIX.md` §Invarianti.

## Toolchain Go (pinning)

- Go 1.27.4 (stable, verificato il 2026-11-29 da go.dev; sha256 linux/amd64: `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840`).
- Toolchain locale in `.build/toolchain/` (gitignored); nessun install globale. `GOTOOLCHAIN=local` per evitare download impliciti.
- `go.mod`: `module axiom`, `go 1.27.4`, zero dipendenze esterne nel bootstrap M0 (stdlib only). Dipendenze minime e versionate bloccate in M1 (Cobra per CLI; TUI dopo MVP).
- Build riproducibile: `go build ./...` + `go vet ./...` con `GOFLAGS=-mod=readonly GOTOOLCHAIN=local`; niente network al build time se il modulo è stdlib-only.

## Licenza

Non scelta: resta al proprietario (D004 aperto in DECISIONS.md). Nessuna licenza applicata nel bootstrap; non pubblicare finché non approvata.

## Payload JSON per comando (AXI-006)

Envelope comune: `{schema_version: 1, command: string, revision: int, data: object}`. Su successo stdout = envelope; su errore stdout resta vuoto e stderr porta testo + exit code (vedi Exit codes).

### `validate` — `data` (success)
```json
{"valid": true, "errors": []}
```
Su fallimento: stdout resta vuoto, errori su stderr come testo `ERROR [code] message`, exit 1.

### `status` — `data`
```json
{"revision": 0, "counts": {"TODO": 0, "IN_PROGRESS": 0, "REVIEW": 0, "BLOCKED": 0, "DONE": 0},
 "milestones": [{"id": "M1", "done": 0, "total": 6}],
 "active": [{"id": "AXI-001", "status": "REVIEW", "execution_mode": "STANDARD", "review_block": "M1-CORE", "owner": "coordinator"}],
 "ready": [{"kind": "ready|provisional", "id": "AXI-002", "milestone": "M1", "priority": "P0", "execution_mode": "STANDARD", "review_block": "M1-CORE", "title": "..."}]}
```
`counts` copre solo gli status consentiti; `ready` è limitato a 5 voci (kind ready/provisional, ranking P0→P1→P2, milestone, numero). `blocker` in active entries è presente solo se non vuoto (omitempty); `mode_rationale` in brief task è omitempty.

### `ready` — `data`
```json
{"items": [{"kind": "ready|provisional", "id": "AXI-002", "milestone": "M1", "priority": "P0", "execution_mode": "STANDARD", "review_block": "M1-CORE", "title": "..."}]}
```
`provisional` solo same-block REVIEW deps (FAST mai provisional); dipendenze sconosciute escludono la task.

### `brief` — `data` (task)
```json
{"kind": "task", "id": "AXI-004", "milestone": "M1", "priority": "P0", "title": "...", "status": "REVIEW",
 "execution_mode": "STANDARD", "review_block": "M1-CORE", "mode_rationale": "...", // omitempty: assente se assente
 "dependencies": [{"id": "AXI-003", "status": "DONE"}],
 "spec": "### AXI-004 — ...", "mentions": [{"label": "decision|compat", "line": "..."}]}
```
### `brief` — `data` (review block)
```json
{"kind": "block", "id": "M1-CORE", "range": "<base_sha>..<head_sha>",
 "members": [{"id": "AXI-004", "title": "...", "status": "REVIEW", "execution_mode": "STANDARD", "head_sha": "...", "owner": "coordinator",
              "acceptance_criteria": [{"id": "AXI-004-AC01", "description": "..."}],
              "evidence": [{"acceptance_id": "AXI-004-AC01", "artifact": "...", "result": "PASS", "head_sha": "..."}]}]}
```
Chiave sconosciuta → exit 2 (input non valido). Spec estratta dall'anchor `<a id="axi-NNN"></a>`; file requisiti confinati al root (symlink escape respinto).

## Comandi di transizione Go (AXI-007, AXI-008)

`claim <id> --owner O [--branch B]` (Macro; per Micro vedi sotto. `--worktree` rifiutato con exit 2: i worktree secondari non scrivono e un worktree registrato non sarebbe verificabile), `block <id> --claim C --reason R --unblock U [--owner O] [--continue-with T]`, `unblock <id> --reason R`, `release <id> --claim C --reason R`, `reopen <id> --reason R`. Ogni scrittura richiede `--expect-revision N` (D010). Successo: envelope con `data: {id, status}`. Exit: 2 argomenti mancanti o task sconosciuto; 3 transizione illegale, task non ready, CAS non corrente, lock occupato, claim obsoleto o mancante, dipendenti non azzerabili; 4 branch diverso da quello corrente, HEAD staccato, worktree secondario, repository non risolvibile. Git è solo letto (`rev-parse HEAD`, `branch --show-current`, `rev-parse --git-dir/--git-common-dir`). Il bootstrap Python resta il tracker operativo fino al cutover (AXI-009).

`submit <id> --claim C [--head SHA] --evidence AC_ID:ARTIFACT:PASS|FAIL|NOT_RUN ...`, `review <id>... --reviewer R --result APPROVED|CHANGES_REQUESTED --summary S [--type block|deep] [--head SHA]`, `done <id>... [--integrated SHA] [--summary S]`, sempre con `--expect-revision N`. Successo: `data: {items: [{id, status}], ...}` (`submit`: `head_sha`, `reviews_cleared`; `review`: `result`, `reviews_cleared`). Exit 5: evidenza mancante o non committata all'head, owner come reviewer, head revisionato diverso da quello inviato, tipo di review non ammesso, review assente o non APPROVED per l'head, PASS mancante, dipendenze non DONE, gate con milestone incompleta. Exit 4: head non discendente dal base del claim, branch diverso da quello di integrazione, SHA integrato non sul branch o senza l'head. Exit 2: evidenza malformata o duplicata per lo stesso criterio, criterio sconosciuto, artefatto assoluto o fuori dal repository, oppure all'head non file regolare (symlink, directory, submodule). L'artefatto è verificato nell'albero committato all'head (`git ls-tree`), mai nel working tree, sia a `submit` sia a `done`.

## Modalità Micro (AXI-026)

`axiom --micro <comando>`: l'opzione precede il comando e seleziona l'unica lavorazione Micro in `.axiom/` (`request.md`, `tasks.json` con lo schema del backlog, `events.jsonl`, `evidence/`) al posto di `tasks.json`; ammessa con `validate`, `status`, `ready`, `brief`, `claim`, `submit`, `review`, `done`, `block`, `unblock`, `release`, `reopen`, `new`, `approve` (altrimenti exit 2; `new` e `approve` senza `--micro`: exit 2). Stesso lock (`<git-common-dir>/axiom-tasks.lock`), stessa CAS, stesso fencing e stessi codici di uscita del Macro; ogni scrittura aggiunge un evento (`{at, revision, command, message}`) a `events.jsonl`, sostituito in modo atomico prima di `tasks.json`. Formati compatibili con il tracker Lite (AXI-025): stessa impronta, stessi file.

- `new [--cancel REASON] [--expect-revision N]`: sotto lock. Senza lavorazione: nessuna CAS. Con lavorazione leggibile: `--expect-revision` obbligatorio (exit 2 se assente, 3 se non corrente); rifiutato (exit 3) se attiva senza `--cancel` o con claim vivi (IN_PROGRESS, REVIEW, BLOCKED); `tasks.json` malformato solo con `--cancel`; file non regolare o illeggibile mai azzerato, nemmeno con `--cancel` (exit 3). Revision = max(revisione più alta in `tasks.json` ed `events.jsonl` + 1, ora Unix). Successo: `data: {message}`.
- `validate`: anche con errori stampa l'envelope con `data.valid`, `data.errors` e `data.micro: {state, fingerprint, approved}` (exit 1 se non valido). `status`: `data.micro: {state, revision}`; in Macro `data.micro` segnala una lavorazione Micro presente (anche illeggibile) senza mai far fallire lo status Macro. `status` riporta `claim_id` dei task attivi; `claim` restituisce `data: {id, status, claim_id, branch, worktree, base_sha}`.
- `approve --by U --summary S --fingerprint F --expect-revision N`: richiede micro-task e, per milestone, un gate che dipenda (anche transitivamente) da ogni altro micro-task (exit 5); `F` (almeno 12 caratteri) deve essere un prefisso dell'impronta corrente (exit 2). Imposta `authorized_milestones` a tutte le milestone e `requirements_sha256` all'impronta: sha256 dei byte di `request.md` seguiti dal JSON ordinato di `{policy, milestones, tasks}` (campi di piano). Una bozza non è eseguibile; un piano o una richiesta modificati dopo l'approvazione rifiutano ogni scrittura (`baseline.fingerprint_mismatch`) fino a una nuova `approve`.
- `submit` in Micro senza `--head` usa la punta del branch del claim (`refs/heads/<branch>`), non l'HEAD del checkout da cui si scrive; in Macro `--head` vale `HEAD` come prima.
- `claim` in Micro accetta `--branch B` (branch locale esistente, base = la sua punta) e `--worktree DIR` (registrato in `git worktree list` su quel branch); exit 4 altrimenti. Senza opzioni si comporta come in Macro. In Macro `--worktree` resta rifiutato.
- Evidenze: un artefatto sotto `.axiom/evidence/` può non essere committato se è un file regolare realmente dentro quella cartella (nessun symlink in uscita, exit 2 altrimenti); il suo SHA-256 è registrato in `evidence[].sha256` a `submit` e verificato alla review APPROVED e a `done` (exit 5 se cambiato). Altri artefatti come in Macro. `done` del gate: ogni micro-task integrato deve essere antenato dell'head validato (exit 5).

## Discovery, config e manifest (AXI-010)

`axiom detect [--root DIR] [--project NAME]`: sola lettura, exit 0, oppure 4 fuori da un repository Git. `data`: `discovery` (`root`, `current_branch` vuoto se HEAD staccato, `integration_branch` vuoto se ambiguo, `integration_candidates`, `stacks[{kind, path, markers}]`, `monorepo`, `documents`, `adapters`, `initialized`, `ambiguities[]`), `proposed_config`, `open_fields` (campi lasciati vuoti per ambiguità: nessuna supposizione). `revision` è 0 (nessun tracker letto). Il rilevamento elenca solo nomi di file (symlink non seguiti; cartelle nascoste, `node_modules`, `vendor`, `target`, `dist`, `build`, `venv`, `__pycache__` e repository annidati esclusi; profondità massima 4), non apre file del progetto e usa Git solo in lettura (`rev-parse --show-toplevel`, `branch --show-current`, `for-each-ref`).

Stack: `go` (go.mod), `rust` (Cargo.toml), `node` (package.json), `php` (composer.json), `python` (pyproject.toml, setup.py, setup.cfg, requirements.txt, Pipfile), `compose` (compose.yaml/yml, docker-compose.yaml/yml), `generic` (solo in config). Branch di integrazione: l'unico tra main, master, trunk; più candidati o nessuno sono ambiguità; un repository senza commit usa il branch corrente.

`.axiom/config.toml` (schema 1, versionato, mai segreti): `schema_version`, `project`, `integration_branch`, `tracker`, `adapters` (claude, copilot, gemini), tabelle `[[stacks]]` con `kind` e `path` (relativo pulito o `.`). Sottoinsieme TOML: commenti, interi, stringhe base con escape `\"`, `\\`, `\uXXXX`, array di stringhe; chiavi sconosciute o duplicate rifiutate; schema sconosciuto rifiutato (nessuna migrazione silenziosa).

`.axiom/manifest.json` (schema 1): `{schema_version, template_version, files[{path, sha256}]}`, decodifica stretta, percorsi relativi puliti, unici e ordinati, SHA-256 esadecimale minuscolo. Distingue file gestiti (hash invariato), personalizzati (hash diverso) ed estranei (non elencati); `.axiom/.gitignore` della modalità Micro esclude solo i file Micro, quindi config e manifest sono versionabili.

## Init (AXI-011)

`axiom init [--root DIR] (--plan | --apply) [--project N] [--integration-branch B] [--adapters claude,copilot,gemini]`. Sempre headless, nessun prompt. `--plan` non scrive nulla; `--apply` scrive. `data.plan`: `root`, `config`, `template_version`, `actions[{path, action, reason, proposal}]`, `conflicts[]`, `ambiguities[]` (quelle della discovery, da verificare nella config proposta: per esempio più stack in una directory, repository annidati), `manifest_changed`; con `--apply` anche `data.result` (`written[]`, `backup_dir`). Exit: 0; 2 input mancante o contraddittorio (branch di integrazione ambiguo senza `--integration-branch`, valori non validi, opzioni diverse da una `.axiom/config.toml` esistente, config o manifest illeggibili o non validi); 3 conflitti (niente viene scritto); 4 fuori da Git; 1 errore di scrittura (con rollback).

I valori dei template sono inseriti alla lettera in una sola passata (un nome contenente `{{...}}` non viene espanso). Input: una `.axiom/config.toml` esistente è autorevole (le opzioni devono coincidere: per cambiare si modifica il file); altrimenti discovery più opzioni. Gli adattatori sono generati solo se selezionati con `--adapters`.

File generati: `AGENTS.md`, adattatori selezionati (`CLAUDE.md`, `GEMINI.md`, `.github/copilot-instructions.md`), `docs/DEVELOPMENT-PROTOCOL.md`, `docs/DEFINITION-OF-DONE.md` e `.axiom/config.toml` sono **gestiti**; `docs/TASKS.md`, `docs/DECISIONS.md`, `docs/PROGRESS.md`, `docs/HANDOFF.md`, `docs/evidence/README.md` e `tasks.json` sono **creati una sola volta** e poi appartengono al progetto (mai riscritti, non registrati nel manifest). Azioni: `create` (mancante), `update` (gestito, non modificato dal progetto, template cambiato: originale salvato in backup), `unchanged`, `adopt` (file estraneo identico al template: registrato, non riscritto), `keep-customized` (gestito ma modificato dal progetto) e `keep-foreign` (file non generato da Axiom, compreso `AGENTS.md` preesistente): mantenuti, con il contenuto proposto in `.axiom/proposals/<path>` per un merge manuale; `keep-project` (file del progetto già presente); `conflict` (symlink nel percorso o sul file, directory al posto di file o viceversa, percorso che esce dal repository): `--apply` rifiuta tutto prima di scrivere. Mai scritto attraverso un symlink, mai fuori dalla radice; il codice applicativo non è toccato.

Backup e recovery: ogni `--apply` che scrive crea `.axiom/backup/<UTC>/` (ignorata da Git tramite `.axiom/backup/.gitignore`) con `journal.json` (passi in ordine, stato `in-progress` → `complete`) e `files/<path>`, copia di ogni file sostituito prima della sostituzione. Ogni file è scritto in modo atomico (file temporaneo nella stessa directory, fsync, rename, fsync della directory); il manifest è scritto per ultimo. Se un passo fallisce, i file sostituiti sono ripristinati dalla copia, quelli creati rimossi (con le directory vuote create) e il journal passa a `rolled-back`; la successiva `--apply` riparte da capo. Recovery manuale (journal `in-progress` dopo un'interruzione del processo, oppure `rollback-failed`): per ogni voce del journal, `update` → ricopiare `files/<path>` su `<path>`; `create` → rimuovere `<path>`; poi `axiom init --plan` per verificare. Una seconda esecuzione senza modifiche non scrive nulla e non crea backup.

## Distribuzione e installer (AXI-012)

`axiom version` → `data`: `version` (impostata in build, `dev` altrimenti), `go`, `os`, `arch`; exit 0, 2 con argomenti.

Build: `python3 scripts/dist.py [--out DIR] [--version V] [--targets os/arch,...]` (Windows `py -3`). Target: linux, darwin e windows su amd64 e arm64; `CGO_ENABLED=0`, `-trimpath`, `-buildvcs=false`, toolchain locale con `GOTOOLCHAIN=local` e `-mod=readonly` (nessun download). Versione di default `0.0.0-dev+<sha12>[.dirty]`. Rifiuta una `--out` non vuota (mai sovrascrive né cancella build precedenti). Output autosufficiente e offline: `<os>-<arch>/axiom[.exe]`, `SHA256SUMS` (`<sha256>  <os>-<arch>/axiom[.exe]`), `VERSION`, `install.sh`, `install.ps1`. Stessa versione, stesso sorgente, stessa toolchain e stesso ambiente Go (`GOAMD64`, `GOARM64`, `GOEXPERIMENT`, ...) danno binari identici. `VERSION` e `SHA256SUMS` hanno sempre fine riga LF; `install.sh` è LF anche in un checkout Windows (`.gitattributes`), e legge `SHA256SUMS` anche con CRLF.

Installer (per utente, nessun privilegio, nessuna rete):

- Linux/macOS: `sh install.sh [--dist DIR] [--prefix DIR] [--allow-root]`, `sh install.sh --uninstall [--prefix DIR]`. Prefisso di default `${XDG_BIN_HOME:-$HOME/.local/bin}`; deve essere assoluto. Non modifica profili shell né PATH (avvisa se il prefisso non è nel PATH).
- Windows: `powershell -ExecutionPolicy Bypass -File install.ps1 [-Dist DIR] [-Prefix DIR] [-AddToPath] [-AllowAdmin]`, `-Uninstall [-Prefix DIR]`. Prefisso di default `%LOCALAPPDATA%\Programs\Axiom`. Distribuzione di default (`--dist`/`-Dist` assenti): la directory dello script, qualunque sia la directory corrente; un percorso relativo esplicito è risolto rispetto alla directory corrente. Il PATH utente (mai quello di macchina) cambia solo con `-AddToPath`, letto e scritto grezzo in `HKCU\Environment` come REG_EXPAND_SZ; la disinstallazione rimuove quella voce e la directory se vuota.

Garanzie comuni: binario verificato contro `SHA256SUMS` (voce mancante, duplicata o hash diverso → rifiuto prima di qualsiasi scrittura); root/amministratore rifiutato salvo override esplicito (exit 2); scrittura in un file temporaneo nel prefisso, prova di esecuzione (`axiom version`), poi rename; un file esistente al posto del binario viene sostituito o rimosso solo se è un file regolare che si dichiara Axiom (symlink, directory o altro strumento omonimo → rifiuto, exit 1). La directory corrente non viene mai letta né scritta (`cd /` all'avvio di install.sh), nessun repository è toccato. L'hash è calcolato sulla copia temporanea che verrà installata (nessuna finestra tra verifica e copia). Nota: il controllo "è Axiom" esegue il file già presente nel prefisso dell'utente (da `/` o `%SystemRoot%`); un binario Axiom precedente al comando `version` non è riconosciuto e va rimosso a mano. `install.ps1 -Uninstall` rimuove la directory del prefisso se rimasta vuota; `install.sh` no (il prefisso di default è condiviso).

## Import (AXI-014)

`axiom import [--root DIR] --format plan|memento-v2 --from FILE [--apply] [--expect-revision N] [--integration-branch B]`. Sempre headless. Senza `--apply` è un dry-run e non scrive nulla. `data.import` contiene:
- `format` e `operation` (`add-tasks` | `migrate-state`);
- `source` e `source_sha256`;
- `tasks` e `milestones` (gli ID importati);
- `preserved` (solo migrazione: numero di evidenze, review, `previous_attempts`, blocker, claim e DONE);
- `collisions`, `errors` (codici di validazione);
- `revision` (quella dopo l'import, o che avrebbe);
- `current_revision`, la revisione attuale di `tasks.json` (0 se assente): è la base CAS, ed è anche il `revision` dell'envelope;
- `applied`;
- solo per `plan`: `in_authorized_milestones` (i nuovi task che finiscono in milestone già autorizzate, quindi eseguibili dal loop autonomo appena le dipendenze lo permettono) e `baseline_resync` (`before` e `after` quando il piano sposta la baseline dei requisiti).

Il report è stampato anche quando l'import è rifiutato dopo l'analisi della sorgente, come per `init` con conflitti. Un rifiuto in lettura o in decodifica stampa solo la diagnostica, che va comunque su stderr. Exit:
- 0;
- 2: input non valido o non conservabile (formato, valori che lo schema perderebbe, record legacy, stato risultante non valido, branch mancante o contraddittorio);
- 3: collisione o revisione non corrente (niente viene scritto);
- 4: Git;
- 1: errore di scrittura.

Le due operazioni sono separate e non si combinano:

- **`plan`, nuovi task.** È un piano JSON versionato: `{"format": "axiom-plan", "version": 1, "requirements_sha256", "milestones": [{"id", "gate"?}], "tasks": [definizioni]}`.
  - Le definizioni hanno i campi `id`, `milestone`, `title`, `priority`, `dependencies`, `specification`, `deliverable`, `acceptance_criteria`, `execution_mode`, `mode_rationale` e `review_block`. Nessun campo di stato: uno `status`, `evidence` o simile è un errore, perché lo stato si migra con `memento-v2`.
  - I task sono aggiunti come TODO al `tasks.json` esistente, sotto lock e CAS (`--apply` richiede `--expect-revision`). I conteggi delle milestone sono aggiornati e la versione precedente è salvata in `tasks.json.bak`.
  - Un ID già presente, una milestone già esistente o un gate già definito sono collisioni (exit 3): non si sovrascrive mai.
  - Ogni task deve appartenere a una milestone già presente o dichiarata dal piano. Una milestone chiusa (gate DONE) è rifiutata: il nuovo lavoro va in una milestone nuova.
  - `--expect-revision` è controllato ogni volta che è presente, anche in dry-run: non numerico → exit 2; non corrente → exit 3. `--apply` lo richiede. Con `memento-v2` non si applica (exit 2).
  - `requirements_sha256` è l'impronta del file dei requisiti per cui il piano è scritto. Deve coincidere con il file attuale e diventa la nuova baseline. È l'unico caso in cui un `tasks.json` con baseline non aggiornata è accettato prima della scrittura; lo stato scritto è sempre valido per intero (ancore, dipendenze, gate).
- **`memento-v2`, migrazione dello stato.** Il tracker sorgente ha `schema_version` 2 (Memento o Axiom Lite) e viene scritto così com'è (revisione compresa) in un progetto **senza** `tasks.json` (se esiste: exit 3).
  - `--integration-branch` completa `execution_policy.integration_branch` solo se la sorgente non ce l'ha, e non la sostituisce mai.
  - Ogni valore deve sopravvivere: ID, dipendenze, evidenze, review, `previous_attempts` (storia), blocker e claim. In caso contrario l'import è rifiutato con l'elenco dei percorsi interessati (per esempio un campo che lo schema Axiom non ha).
  - Le uniche equivalenze ammesse sono assente = `null` = lista o oggetto vuoti.
- **Concorrenza:** la migrazione crea `tasks.json` in modo esclusivo (hard link atomico: mai sostituito). Lo stesso vale per ogni file `create` di `axiom init --apply`, che quindi non sostituisce un file comparso dopo il piano (fallisce e annulla le proprie scritture). Di due `init`/`import` concorrenti ne riesce uno solo, e chi riporta successo possiede il file. Servono filesystem con hard link (POSIX, NTFS); altrove la creazione è rifiutata con errore, senza sostituire nulla.
- **Per entrambe:** sorgente in UTF-8 valido, senza surrogati UTF-16 spaiati negli escape (il decoder li altererebbe) e senza dati dopo l'oggetto JSON.
  - I record legacy (DONE senza `execution_mode`) e uno stato non valido nel progetto di destinazione (baseline, ancore) sono rifiutati con i codici di validazione.

ID dei task: `PREFISSO-NNN[SUFFISSO]` (`AXI-001`, `GAT-009W`, `MEM-113`), come nel tracker Lite.

## Verify (AXI-015)

`axiom verify [--root DIR] [--profile KIND@PATH]... [--approve]`.

**Profili.** Ogni `[[stacks]]` di `.axiom/config.toml` è un profilo con id `kind@path`. I comandi predefiniti sono:

| Profilo | Comandi |
|---|---|
| go | `go vet ./...`, `go test ./...` |
| rust | `cargo test` |
| node | `npm test` |
| php | `composer validate --strict`, `vendor/bin/phpunit` |
| python | `python3 -m pytest` (Windows: `py -3 -m pytest`) |
| compose | `docker compose config --quiet` |
| generic | nessuno |

I comandi personalizzati si dichiarano con tabelle `[[verify]]` (`stack`, `path`, `name` in `[a-z0-9][a-z0-9_-]*`, `argv` come array di stringhe, `timeout_seconds` opzionale 1..86400, predefinito 600). Un profilo con comandi `[[verify]]` esegue solo quelli. Una voce deve corrispondere a uno stack dichiarato; chiavi sconosciute o valori non validi danno exit 2.

**Esecuzione.**
- I comandi sono eseguiti come argv, senza shell, uno dopo l'altro, nella directory del profilo. La directory deve esistere e non uscire dal repository tramite symlink, altrimenti il comando è `ERROR`.
- Lo stdin è chiuso.
- L'ambiente è minimo: passano solo PATH, HOME/USERPROFILE, TMP/TEMP/TMPDIR, LANG/LC_ALL e le variabili di sistema di Windows. Token e segreti dell'ambiente non passano.
- Allo scadere del timeout viene terminato l'intero albero di processi: gruppo di processi su POSIX, `taskkill /T` su Windows.
- Su SIGINT o SIGTERM ad axiom (Ctrl-C), axiom termina l'albero del comando in corso prima di uscire, perché su POSIX il comando è in un gruppo di processi proprio e il Ctrl-C del terminale non lo raggiunge. Il comando interrotto risulta `ERROR` ("interrupted"). I comandi successivi dello stesso profilo non partono e vengono contati in `summary.not_started`; il profilo diventa `FAIL` con il motivo "interrupted: N of M commands not started". I profili restanti risultano `NOT_RUN`. Un'esecuzione interrotta non dà mai exit 0.
- Limiti:
  - un SIGKILL ad axiom non può essere gestito;
  - un discendente che esce dal gruppo (`setsid`) sfugge alla terminazione;
  - su Windows i nipoti già orfani sfuggono a `taskkill /T`;
  - su POSIX i processi lasciati in background da un comando che termina normalmente non vengono uccisi: dopo 5 s di pipe aperte il comando risulta `ERROR`.
- "Senza shell" non vale per i file batch di Windows: `npm` corrisponde a `npm.cmd` e `vendor/bin/phpunit` a un `.bat`, eseguiti tramite cmd.exe, che interpreta `&`, `|` e `%VAR%` negli argomenti. Gli argv predefiniti sono costanti; quelli personalizzati vanno controllati prima di approvarli.
- Il log completo di ogni comando è in `<git-common-dir>/axiom/verify/<timestamp>/`. Il report riporta le ultime 20 righe (`tail`).

**Approvazione.**
- Nessun comando viene eseguito senza l'approvazione esplicita della definizione esatta del profilo: `--approve` registra l'impronta SHA-256 di kind, path e comandi in `<git-common-dir>/axiom/verify-approvals.json`.
- Il file è locale, fuori dall'albero e non versionato. Un repository clonato o importato quindi non porta approvazioni.
- Qualsiasi modifica ai comandi invalida l'approvazione.
- `--approve` non esegue nulla e stampa i profili approvati, cioè solo quelli con comandi.
- `--profile` ripetuto esegue il profilo una sola volta.
- **Portata:** l'approvazione lega gli argv, non il codice che eseguono. Script di `package.json`, `vendor/bin/phpunit`, script locali e i test stessi possono cambiare con un pull senza una nuova approvazione, come avviene per qualsiasi esecuzione di test.
- **Confine di fiducia:** le approvazioni valgono quanto la directory Git che le contiene. Un albero copiato o estratto da un archivio insieme ai propri metadati Git (non un `git clone`) può portare approvazioni precompilate. Un albero del genere può già eseguire codice con i normali comandi git tramite `.git/config`: va trattato come non fidato e inizializzato con un clone.
- Un agente non approva profili di repository non fidati senza il proprietario.

**Report.** `data.verify` contiene:
- `profiles[{id, kind, path, builtin, commands, fingerprint, approved, status, reason, results[{name, argv, timeout_seconds, status, exit_code, duration_ms, log, tail, reason}]}]`;
- `summary` (comandi per stato, più `not_run_profiles`);
- `log_dir`.

Stati dei comandi: `PASS` (exit 0), `FAIL` (exit diverso da 0, riportato), `TIMEOUT` (`exit_code` null; anche un comando che termina esattamente alla scadenza), `ERROR` (programma assente, directory non sicura, interruzione, terminazione per segnale, output lasciato aperto da processi in background; `reason` lo descrive). Un profilo non approvato o senza comandi è `NOT_RUN` e non avvia nulla. `NOT_RUN` non è mai `PASS`.

**Exit:**
- 0: tutto `PASS`;
- 1: almeno un `FAIL`, `TIMEOUT` o `ERROR`, oppure comandi non avviati per un'interruzione (`not_started`);
- 3: nessun fallimento ma almeno un profilo `NOT_RUN`, oppure niente eseguito;
- 2: config, file di approvazioni o profilo selezionato non validi;
- 4: fuori da Git.

## Doctor e handoff (AXI-016)

Entrambi i comandi leggono soltanto. Non scrivono file, non toccano HANDOFF.md, PROGRESS.md o DECISIONS.md e non aggiornano l'indice Git (`--no-optional-locks`).

**`axiom doctor [--root DIR]`.** `data.doctor` contiene `root`, `checks[{id, level, message}]` e `counts`. I livelli sono `ok`, `warn` (deriva o prerequisito mancante: si può proseguire) e `fail` (stato non valido o inutilizzabile).

| Controllo | ok | warn | fail |
|---|---|---|---|
| `env.git` | versione di Git | | |
| `git.head` | branch corrente | HEAD staccato | |
| `config` | config valida | config assente | config illeggibile o non valida |
| `manifest`, `manifest.file` | file generati invariati | file generato mancante o personalizzato | manifest non valido |
| `tracker` | `tasks.json` valido | `tasks.json` assente | `tasks.json` non valido |
| `tracker.baseline` | | | deriva dei requisiti (SHA-256 diverso) |
| `config.integration_branch` | | | config e tracker discordano |
| `git.integration_branch` | il branch esiste | | il branch non esiste |
| `claim.branch` | | task IN_PROGRESS o REVIEW su un branch che non esiste localmente | |
| `evidence`, `evidence.artifact` | artefatti presenti | | artefatto non presente come file nel commit registrato |
| `verify.profile` | profilo approvato | profilo senza comandi, non approvato o modificato dopo l'approvazione | |
| `env.program` | | programma di un comando non trovato | |

Exit: 0 senza `fail`; 1 con almeno un `fail`; 4 fuori da Git. Gli avvisi vanno anche su stderr.

**`axiom handoff [--root DIR] [--markdown]`.** Calcola il punto di ripresa dallo stato reale, cioè tracker e Git, a ogni richiesta. Non viene salvato da nessuna parte, quindi non può divergere dallo stato.

`data.handoff` contiene:
- `project`, `revision`, `branch`, `head`, `integration_branch`;
- `dirty` (al più 20 righe di `git status --porcelain`) e `dirty_count`;
- `unmerged_branches` (non integrati nel branch di integrazione);
- `status` (come `axiom status`);
- `claims[{id, status, owner, branch, claim_id}]`;
- `blocked[{id, reason, unblock_condition, continue_with, since}]`;
- `problems` (i controlli `warn` e `fail` di doctor).

`--markdown` stampa lo stesso contenuto in breve. Exit: 0; 1 se `tasks.json` manca o non è leggibile (JSON o schema), perché senza stato non c'è punto di ripresa; 4 fuori da Git. Un `tasks.json` che si legge ma non supera la validazione (per esempio deriva dei requisiti) produce comunque l'handoff con exit 0, e gli errori compaiono in `problems` con livello `fail`: è proprio lo stato da cui riprendere.
