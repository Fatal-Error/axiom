# Axiom 0.2.0 — Guida operativa (uso interno)

Axiom tiene regole, backlog, stato dei task ed evidenze dentro il repository. Gli agenti (Claude Code, Codex) lavorano seguendo `AGENTS.md` e la CLI `axiom`. Serve solo Git: niente Go, niente Python, niente rete.

Due modalità:
- **Macro** governa il backlog del progetto: `tasks.json` versionato, milestone, gate.
- **Micro** gestisce una singola richiesta (un'issue o una tua richiesta): piano in `.axiom/`, non versionato.

## 1. Installazione

La distribuzione `axiom-0.2.0` contiene:
- i binari `linux-{amd64,arm64}/axiom` e `windows-{amd64,arm64}/axiom.exe`;
- `SHA256SUMS`, `VERSION`, `install.sh`, `install.ps1`;
- questa guida.

È disponibile come `.tar.gz` (Linux) e `.zip` (Windows), con lo stesso contenuto. Prima di estrarre, verifica l'archivio con il suo `.sha256`.

**Linux** (per utente, senza root):
```sh
tar -xzf axiom-0.2.0.tar.gz
sh axiom-0.2.0/install.sh            # installa in ${XDG_BIN_HOME:-$HOME/.local/bin}; --prefix DIR per cambiarlo
axiom version                        # se "command not found": aggiungi il prefisso al PATH
```

**Windows** (PowerShell utente, non elevata):
```powershell
Expand-Archive axiom-0.2.0.zip -DestinationPath .
powershell -ExecutionPolicy Bypass -File .\axiom-0.2.0\install.ps1 -AddToPath   # %LOCALAPPDATA%\Programs\Axiom
# apri un nuovo terminale
axiom version
```

L'installer offre tre garanzie:
- verifica l'hash del binario contro `SHA256SUMS` prima di scrivere;
- prima di sostituire il binario, ne prova l'esecuzione;
- non sovrascrive mai un file che non sia Axiom.

Disinstallazione: `sh install.sh --uninstall` oppure `install.ps1 -Uninstall` (toglie anche la voce dal PATH utente).

## 2. Inizializzare un nuovo progetto

```sh
mkdir app && cd app && git init -b main
echo app > README.md && git add README.md && git commit -m init        # serve almeno un commit
axiom init --plan  --integration-branch main --adapters claude         # anteprima, non scrive nulla
axiom init --apply --integration-branch main --adapters claude
axiom validate && axiom doctor
git add AGENTS.md CLAUDE.md .axiom docs tasks.json && git commit -m "adopt axiom"
```

`--adapters` accetta `claude`, `copilot` e `gemini`. Codex legge `AGENTS.md` direttamente.

I file generati sono di due tipi:
- **gestiti da Axiom:** `AGENTS.md`, `CLAUDE.md`, `docs/DEVELOPMENT-PROTOCOL.md`, `docs/DEFINITION-OF-DONE.md`, `.axiom/config.toml`;
- **creati una sola volta, poi del progetto:** `tasks.json`, `docs/TASKS.md`, `DECISIONS.md`, `PROGRESS.md`, `HANDOFF.md`.

Controlli del progetto (build e test):
```sh
axiom verify --approve      # approvi tu i comandi dei profili rilevati (approvazione locale, non versionata)
axiom verify                # PASS/FAIL/TIMEOUT/ERROR per comando; NOT_RUN se non approvato
```

I comandi si personalizzano con le tabelle `[[verify]]` in `.axiom/config.toml`; vedi `docs/CLI-CONTRACTS.md`, sezione "Verify".

## 3. Adottare Axiom in un progetto esistente

Parti da un working tree pulito e usa lo stesso comando, sempre prima con `--plan`:
```sh
git status --short
axiom init --plan --integration-branch main --adapters claude
```

Controlla le azioni proposte:
- `create`: il file verrà creato.
- `keep-foreign` / `keep-customized`: un tuo file esistente (per esempio `AGENTS.md` o `CLAUDE.md`) **non viene toccato**. La versione di Axiom va in `.axiom/proposals/<file>` e la unisci a mano. Senza le regole Micro in `AGENTS.md` gli agenti non conoscono la modalità Micro.
- `conflict`: c'è un symlink o una directory al posto di un file. In questo caso non viene scritto nulla.

Poi applica e verifica:
```sh
axiom init --apply --integration-branch main --adapters claude
axiom validate && axiom doctor
```

Committa con staging esplicito i file creati e quelli uniti. Il codice applicativo non viene mai toccato. Ogni `--apply` che scrive fa un backup in `.axiom/backup/<UTC>/`; un errore di scrittura annulla tutto.

**Progetti Axiom Lite** (con `scripts/tasks.py`):
- `tasks.json` resta com'è, perché il formato è compatibile;
- da qui in poi si usa `axiom` al posto di `python3 scripts/tasks.py`;
- puoi rimuovere `scripts/tasks.py`;
- unisci in `AGENTS.md` la proposta `.axiom/proposals/AGENTS.md`, che usa solo la CLI.

**Stato Memento/Lite da migrare in un progetto senza `tasks.json`:**
```sh
axiom import --format memento-v2 --from /percorso/vecchio/tasks.json             # dry-run
axiom import --format memento-v2 --from /percorso/vecchio/tasks.json --apply
```

## 4. Uso Macro (backlog del progetto)

**Definire il lavoro** (tu, o un agente su tua richiesta):

1. In `docs/TASKS.md` aggiungi una sezione per ogni task, con un'ancora:
   ```markdown
   <a id="app-001"></a>
   ### APP-001 — Titolo
   Requisiti e criteri.
   ```
2. Scrivi un piano `plan.json`:
   ```json
   {"format": "axiom-plan", "version": 1, "requirements_sha256": "<sha256 di docs/TASKS.md>",
    "milestones": [{"id": "M1", "gate": "APP-002"}],
    "tasks": [{"id": "APP-001", "milestone": "M1", "title": "...", "priority": "P1", "dependencies": [],
               "specification": "docs/TASKS.md#app-001", "deliverable": "...",
               "acceptance_criteria": [{"id": "APP-001-AC01", "description": "..."}],
               "execution_mode": "STANDARD", "mode_rationale": "...", "review_block": "M1-A"},
              {"id": "APP-002", "milestone": "M1", "...": "gate DEEP che dipende da APP-001"}]}
   ```
   - `execution_mode` vale `FAST`, `STANDARD` o `DEEP`; il gate di milestone è `DEEP`.
   - `requirements_sha256` è l'output di `sha256sum docs/TASKS.md` (su Windows `Get-FileHash`).
3. Importa il piano, prima in dry-run:
   ```sh
   axiom import --format plan --from plan.json
   axiom import --format plan --from plan.json --apply --expect-revision N    # N = "revision" di axiom status
   ```
4. **Autorizza** la milestone: aggiungi `"M1"` a `authorized_milestones` in `tasks.json`. È una decisione tua: annotala in `docs/DECISIONS.md`.
5. Esegui `axiom validate` e committa `docs/TASKS.md` e `tasks.json`.

**Ciclo di un task.** Lo esegue l'agente; è qui per riferimento:
```sh
axiom status | ready | brief APP-001
git switch -c work/app-001
axiom claim APP-001 --owner agent --branch work/app-001 --expect-revision N        # restituisce claim_id
# ... lavoro, commit, evidenza in docs/evidence/ committata ...
axiom submit APP-001 --claim C --head <sha> --evidence APP-001-AC01:docs/evidence/APP-001.md:PASS --expect-revision N
axiom review APP-001 --reviewer reviewer-1 --result APPROVED --summary "..." --head <sha> --expect-revision N   # revisore ≠ owner; gate: --type deep
git switch main && git merge --ff-only work/app-001
axiom done APP-001 --integrated <sha di main> --expect-revision N
git add tasks.json && git commit -m "tracker: APP-001 done"
```

Altri comandi:
- `block` / `unblock`, `release`, `reopen`;
- `doctor`: diagnostica di deriva e prerequisiti;
- `handoff`: riassunto per la ripresa, in sola lettura.

Regole del tracker:
- ogni scrittura richiede `--expect-revision`;
- `submit`, `block` e `release` richiedono anche `--claim`;
- exit 3 (CONFLICT): rileggi `status` e riprova;
- exit 5: manca un'evidenza, una review o una dipendenza.

## 5. Uso Micro (una singola richiesta)

Ogni progetto ha una sola lavorazione Micro, in `.axiom/`. È ignorata da Git e non tocca il backlog Macro.

```sh
axiom --micro new                     # bozza; se ne esiste una conclusa: axiom --micro new --expect-revision N
# l'agente scrive la richiesta in .axiom/request.md e i micro-task (con un gate DEEP finale che dipende da tutti) in .axiom/tasks.json
axiom --micro validate                # stampa data.micro.fingerprint (F)
# tu leggi il piano e approvi l'impronta F: senza approvazione nulla è eseguibile
axiom --micro approve --by <tu> --summary "piano ok" --fingerprint F --expect-revision N
axiom --micro status                  # riprende dopo una sessione chiusa
```

- **Approvazione.** Autorizza tutti i micro-task. Se modifichi piano o richiesta dopo l'approvazione, ogni scrittura viene rifiutata fino a una nuova `approve`.
- **Esecuzione.** Si usano gli stessi comandi del Macro, preceduti da `--micro`.
- **Agenti in parallelo.** I micro-task indipendenti possono procedere insieme, ogni agente nel proprio worktree:
  ```sh
  git worktree add -b micro/mt-001 ../wt-mt-001 main
  axiom --micro claim MT-001 --owner agent-1 --worktree ../wt-mt-001 --root <checkout principale> --expect-revision N
  ```
  Lock, CAS e claim esclusivi garantiscono un solo vincitore per task e nessuna scrittura persa.
- **Submit ed evidenze.** `submit` senza `--head` usa la punta del branch del claim. Le evidenze non committate sono ammesse solo sotto `.axiom/evidence/` del checkout principale e sono verificate per SHA-256.
- **Chiusura.** Il `done` del gate richiede che tutti i micro-task integrati siano nell'head validato.
- **Nuova richiesta.** `axiom --micro new --expect-revision N`; se c'è lavoro aperto, aggiungi `--cancel "motivo"`.

## 6. Uso con Claude Code e Codex

Claude Code legge `CLAUDE.md`, che importa `AGENTS.md`; Codex legge `AGENTS.md`. L'autorizzazione è nel tracker, quindi l'agente non la richiede tra un task e l'altro né dopo un'interruzione.

Prompt tipici:
- **Macro.** «Leggi AGENTS.md e il protocollo. Lavora i task ready delle milestone autorizzate come dice la sezione Autonomy: implementa, registra le evidenze, fai fare la review indipendente quando richiesta, integra, chiudi e prosegui finché non resta nulla di ready.»
- **Micro.** «Modalità Micro per questa richiesta: <testo o chiave dell'issue>. Prepara il piano in .axiom/ e mostrami l'impronta da approvare.» Poi: «Approvo il piano con impronta F. Procedi.»

**Review indipendente.**
- *Claude Code* avvia da sé un sub-agente con contesto pulito.
- *Codex*: se non può avviare un revisore separato, blocca il task. Apri allora una nuova sessione (Codex o Claude Code) con il prompt «Review indipendente di <ID>: `axiom brief <ID>`, verifica a `<head>`, registra l'esito con `axiom review`». Il revisore deve avere un nome diverso dall'owner.

**Più agenti in Micro.** Apri una sessione per worktree, ciascuna su un micro-task diverso. Una sola fa da coordinatore e chiude il gate.

**Cambio di agente o di sessione.** Si riparte da `axiom status`, `axiom brief` e `docs/HANDOFF.md`.

## 7. Aggiornare installazioni e progetti esistenti

Non esiste un comando di aggiornamento automatico (M5 non realizzata). Si aggiorna a mano.

1. **Binario.** Estrai la nuova distribuzione e rilancia `install.sh` o `install.ps1` con lo stesso prefisso. L'installer sostituisce in sicurezza solo un binario che si dichiara Axiom. Controlla con `axiom version`. Un binario così vecchio da non avere `version` non viene riconosciuto: rimuovilo a mano.
2. **Progetti.** In ogni progetto esegui `axiom init --plan`:
   - `update` aggiorna i file gestiti che non hai modificato, con backup;
   - `keep-customized` lascia i file personalizzati e mette la nuova versione in `.axiom/proposals/`;
   - `tasks.json`, `TASKS.md` e gli altri file del progetto non vengono mai riscritti.

   Poi esegui `axiom init --apply && axiom validate` e committa i file cambiati.
3. **Progetti Lite.** Vedi §3.
4. **Approvazioni `verify`.** Se cambiano i comandi di un profilo, l'approvazione decade: rilancia `axiom verify --approve`.

## 8. Limitazioni residue

Sono note e documentate, ma non verranno lavorate.

**Piattaforme**
- **macOS** non è validato nativamente (nessuna macchina disponibile) e non è incluso nella distribuzione.
- **Windows** è validato nativamente al commit `bb7cec5`, con codice identico a questa versione. L'esito è PARTIAL, accettato: l'unico SKIP è il test POSIX `TestDetectReadsNoContentAndRunsNoCode`.
  - Il binario 0.2.0 differisce da quello validato solo per la stringa di versione.
  - Il binario non è firmato: Smart App Control può bloccarlo.
  - I test con symlink richiedono la Modalità sviluppatore.
- **Robustezza su Windows**
  - Se un antivirus tiene aperto un file appena creato, `init` può segnalare un errore anche se il file è stato scritto; il journal resta veritiero.
  - Alla prima creazione del file di lock, un secondo processo concorrente può ricevere exit 1 invece di 3.
  - Ogni errore di lock è riportato come "another writer holds the lock".

**Funzioni**
- Non disponibili: interfaccia interattiva (M4), aggiornamento automatico e release pubblicate (M5), plugin.
- Axiom non avvia né orchestra gli agenti: li guidano le istruzioni nel repository.
- Non è un sandbox di sicurezza: un agente con accesso al filesystem può ignorare le regole.
- **Autorizzazione Macro:** si fa modificando a mano `authorized_milestones`; non c'è un comando dedicato.

**Micro**
- Un agente in un worktree deve usare `--root <checkout principale>`, altrimenti vede "nessuna lavorazione Micro".
- `--worktree` del claim registra il percorso così come è stato scritto.
- Il messaggio per `--expect-revision` mancante suggerisce `axiom status` invece di `axiom --micro status`.

**`verify`**
- L'approvazione lega i comandi, non il codice che eseguono.
- Su Windows i `.cmd`/`.bat` passano da `cmd.exe`.
- I processi orfani possono sfuggire alla terminazione.

**Altro**
- **Gatling:** il cutover (AXI-017, M3) non è eseguito ed è fuori da questo rilascio.
- **Repository Axiom:** la storia Git contiene dati personali e va bonificata prima di qualsiasi push (`docs/evidence/PRIVACY-HISTORY.md`).

Riferimenti: `docs/CLI-CONTRACTS.md` (contratti completi ed exit code) e `docs/DEVELOPMENT-PROTOCOL.md` generato nel progetto.
