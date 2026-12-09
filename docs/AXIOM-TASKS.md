# Axiom — Backlog operativo

Fonte immutabile dei requisiti del tracker bootstrap. Lo stato live è solo in tasks.json.

## M0 — Audit e fondazioni

<a id="axi-001"></a>

### AXI-001 — Audit del tracker di riferimento

**Modalità:** STANDARD · **Blocco:** M0-AUDIT

**Dipendenze:** Nessuna

Inventariare comandi, schema, transizioni e invarianti del tracker Memento; identificare lacune e portabilità. Non modificare Memento.

**Criteri di accettazione:**

- AXI-001-AC01: Matrice di parità per tutti i comandi e transizioni con riferimenti al codice.
- AXI-001-AC02: Fixture sintetiche e lista di regressioni prioritizzata, inclusi lock, evidenza obsoleta e review.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-002"></a>

### AXI-002 — Contratti e toolchain Go

**Modalità:** STANDARD · **Blocco:** M0-AUDIT

**Dipendenze:** AXI-001

Definire schema versionato, exit code, JSON output e toolchain stabile verificata; bootstrap modulo Go senza installazioni globali non autorizzate.

**Criteri di accettazione:**

- AXI-002-AC01: Versioni e dipendenze motivate, go.mod e build riproducibile.
- AXI-002-AC02: Contratti CLI e schema documentati; scelta licenza lasciata al proprietario se non approvata.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-003"></a>

### AXI-003 — Gate fondazioni

**Modalità:** DEEP · **Blocco:** M0-GATE

**Dipendenze:** AXI-001, AXI-002

Audit indipendente di M0 e prova bootstrap.

**Criteri di accettazione:**

- AXI-003-AC01: Contratti e matrice verificati; test bootstrap eseguiti.
- AXI-003-AC02: Nessun blocker critico; evidenze e limitazioni registrate.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

## M1 — Tracker Go headless

<a id="axi-004"></a>

### AXI-004 — Modello dati e validazione

**Modalità:** STANDARD · **Blocco:** M1-CORE

**Dipendenze:** AXI-003

Implementare schema, lettura rigorosa, validazione DAG, criteri, milestone, baseline e stati.

**Criteri di accettazione:**

- AXI-004-AC01: Fixture valide e invalide; cicli, ID duplicati e baseline alterata respinti.
- AXI-004-AC02: Errori strutturati e nessuna modifica in lettura.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-005"></a>

### AXI-005 — Persistenza atomica e lock

**Modalità:** DEEP · **Blocco:** M1-CORE

**Dipendenze:** AXI-004

Implementare lock interprocesso nativo Windows/POSIX, CAS, salvataggio atomico, recovery e singolo checkout autorevole.

**Criteri di accettazione:**

- AXI-005-AC01: Test concorrenti multiprocesso e CAS obsoleto; crash non corrompe stato.
- AXI-005-AC02: Lock non aggirabile tramite alias di percorso/worktree; prova Linux (prova Windows nativa differita al task AXI-024, obbligatorio prima della release).

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-006"></a>

### AXI-006 — Readiness e brief

**Modalità:** STANDARD · **Blocco:** M1-CORE

**Dipendenze:** AXI-005

Implementare status, ready, brief e ranking con review blocks e dipendenze.

**Criteri di accettazione:**

- AXI-006-AC01: Parità su fixture FAST/STANDARD/DEEP e dipendenze provvisorie.
- AXI-006-AC02: Output JSON stabile e brief limitato al task.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-007"></a>

### AXI-007 — Claim e transizioni operative

**Modalità:** DEEP · **Blocco:** M1-LIFECYCLE

**Dipendenze:** AXI-006

Implementare claim, block, unblock, release e reopen con history, claim fencing e controlli Git.

**Criteri di accettazione:**

- AXI-007-AC01: Transizioni illegali e claim obsoleti respinti; history preservata.
- AXI-007-AC02: Nessuna mutazione Git implicita; worktree e branch verificati.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-008"></a>

### AXI-008 — Submit, review e done

**Modalità:** DEEP · **Blocco:** M1-LIFECYCLE

**Dipendenze:** AXI-007

Implementare evidenze vincolate a SHA, review indipendente, invalidazione e chiusura integrata.

**Criteri di accettazione:**

- AXI-008-AC01: PASS obsoleto o artefatto non valido non chiude task; review su SHA errato respinta.
- AXI-008-AC02: Rework transitivo, gate completo, dipendenze e integrazione verificati con repo temporanei.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-009"></a>

### AXI-009 — Gate tracker e migrazione interna

**Modalità:** DEEP · **Blocco:** M1-GATE

**Dipendenze:** AXI-004, AXI-005, AXI-006, AXI-007, AXI-008

Confrontare il motore Go con fixture del riferimento; provare import dello stato Axiom senza perdere history.

**Criteri di accettazione:**

- AXI-009-AC01: Parità o deviazioni esplicite; suite Linux realmente eseguita (suite Windows differita al task AXI-024).
- AXI-009-AC02: Migrazione di prova reversibile, bootstrap resta disponibile fino a cutover approvato.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

## M2 — Installer e configurazione

<a id="axi-010"></a>

### AXI-010 — Discovery repository e configurazione

**Modalità:** STANDARD · **Blocco:** M2-INIT

**Dipendenze:** AXI-009

Rilevare root Git, branch, stack, documenti e agenti; definire config e manifest versionati.

**Criteri di accettazione:**

- AXI-010-AC01: Rilevazione Go/Rust/Node/PHP/Python e monorepo misto; ambiguità esplicite.
- AXI-010-AC02: Nessuna lettura di segreti o esecuzione di codice del progetto per detection.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-011"></a>

### AXI-011 — Init sicuro e template

**Modalità:** DEEP · **Blocco:** M2-INIT

**Dipendenze:** AXI-010

Implementare init --plan e --apply, template agenti e documenti, gestione file preesistenti.

**Criteri di accettazione:**

- AXI-011-AC01: Seconda esecuzione idempotente; personalizzazioni e task intatti.
- AXI-011-AC02: Collisioni, symlink, path traversal e failure parziale testati; backup e recovery documentati.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-012"></a>

### AXI-012 — Distribuzione CLI e installer

**Modalità:** STANDARD · **Blocco:** M2-DIST

**Dipendenze:** AXI-011

Produrre binari Windows/Linux/macOS e installer PowerShell/shell espliciti, con checksum e percorso utente.

**Criteri di accettazione:**

- AXI-012-AC01: Installazione e disinstallazione non toccano repository; nessun admin di default.
- AXI-012-AC02: Smoke Windows/Linux; macOS build verificata e smoke nativa registrata o bloccata.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-013"></a>

### AXI-013 — Gate inizializzazione

**Modalità:** DEEP · **Blocco:** M2-GATE

**Dipendenze:** AXI-010, AXI-011, AXI-012

Verificare init su repository nuovi e già popolati.

**Criteri di accettazione:**

- AXI-013-AC01: Diff prima/dopo e test idempotenza/ripristino.
- AXI-013-AC02: CLI installabile e headless; niente perdita di dati.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

## M3 — Import, verifiche e prima adozione Gatling

<a id="axi-014"></a>

### AXI-014 — Import backlog e Memento

**Modalità:** DEEP · **Blocco:** M3-IMPORT

**Dipendenze:** AXI-013

Importare JSON versionato e formato Memento v2; separare piano nuovo e migrazione stato; dry-run.

**Criteri di accettazione:**

- AXI-014-AC01: ID, dipendenze, evidenze e history conservati o errore esplicito.
- AXI-014-AC02: Nessun overwrite automatico; prova con fixture sintetica v2 e backlog Gatling.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-015"></a>

### AXI-015 — Profili di verifica

**Modalità:** STANDARD · **Blocco:** M3-VERIFY

**Dipendenze:** AXI-014

Implementare verify configurabile con profili Go, Rust, Node, PHP, Python, generic e Compose; argv senza shell di default.

**Criteri di accettazione:**

- AXI-015-AC01: Exit code, timeout, output sintetico e log; NOT_RUN distinto da PASS.
- AXI-015-AC02: Test non eseguono comandi importati senza approvazione esplicita del profilo.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-016"></a>

### AXI-016 — Doctor e handoff

**Modalità:** STANDARD · **Blocco:** M3-VERIFY

**Dipendenze:** AXI-015

Verificare configurazione, baseline, ambiente, artefatti e generare status/progress senza duplicare stato.

**Criteri di accettazione:**

- AXI-016-AC01: Doctor segnala drift e prerequisiti; JSON leggibile da agenti.
- AXI-016-AC02: Handoff breve, ripresa da stato reale, nessuna modifica a decisioni umane.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-017"></a>

### AXI-017 — Gate MVP su Gatling

**Modalità:** DEEP · **Blocco:** M3-GATE

**Dipendenze:** AXI-014, AXI-015, AXI-016

Installare in copia di Gatling, importare 49 task, preservare eventuale GAT-001 già avviato tramite riconciliazione esplicita.

**Criteri di accettazione:**

- AXI-017-AC01: Dry-run e integrazione provati su Windows/Linux; nessun reset di stato.
- AXI-017-AC02: Un task reale o fixture end-to-end con review e merge verificato; approvazione proprietario prima del cutover reale.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-024"></a>

### AXI-024 — Compatibilità multipiattaforma nativa (Windows/macOS)

**Modalità:** DEEP · **Blocco:** M3-COMPAT

**Dipendenze:** AXI-005

Correggere e validare nativamente la compatibilità multipiattaforma del tracker Go: locking Windows (LockFileEx/UnlockFileEx), prova nativa Windows e macOS, evidenze registrate per SHA esatto. Obbligatorio prima della release.

**Criteri di accettazione:**

- AXI-024-AC01: Lock Windows corretto e testato nativamente (TestMultiProcessLockContention, TestCASRejectsStaleRevision e suite store completa); nessun crash nativo.
- AXI-024-AC02: Suite nativa macOS eseguita o esplicitamente dichiarata bloccata; evidenze registrate per SHA esatto.

**Verifica:** eseguire i test mirati indicati dai criteri sulle macchine native e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-025"></a>

### AXI-025 — Modalità Micro in Axiom Lite

**Modalità:** DEEP · **Blocco:** M3-MICRO

**Dipendenze:** nessuna

Estendere il tracker Lite (`scripts/tasks.py`) con una modalità Micro per singole richieste (issue tracker o utente), riusando il motore esistente senza duplicarlo (D009). Una sola lavorazione attiva per progetto in `.axiom/` (`request.md`, `tasks.json` con schema Macro, `events.jsonl`, `evidence/`), esclusa da Git per impostazione predefinita, nessuno storico. Interfacce: opzione `--micro`, comandi `new [--cancel]` e `approve`. Piano in bozza non eseguibile finché non approvato; modifiche sostanziali dopo l'approvazione richiedono nuova approvazione; validazione finale tramite gate DEEP della lavorazione. Più agenti tramite claim, lock e CAS esistenti. Nessuna modifica al core Go, nessun plugin, servizio o database; modalità Macro invariata. Durante questo task il tracker che governa la lavorazione è la versione stabile al `base_sha` del claim.

**Criteri di accettazione:**

- AXI-025-AC01: Ciclo di vita Micro: bozza (anche vuota) attiva e non eseguibile; `approve` lega l'impronta di request e piano e richiede un gate; modifica del piano dopo l'approvazione blocca le scritture fino a nuova approvazione; `new` sotto lock, rifiutato su lavorazione attiva senza `--cancel` e con claim vivi, idempotente se interrotto; revision monotona tra lavorazioni, CAS obbligatorio e fencing `--claim` respingono agenti di lavorazioni precedenti. Test specifici e regressione Macro invariata.
- AXI-025-AC02: Evidenze non committate ammesse solo sotto `.axiom/evidence/`, SHA-256 registrato al submit e verificato a review e done; path traversal e symlink verso l'esterno respinti; comportamento Macro delle evidenze invariato.
- AXI-025-AC03: Dogfooding: ciclo Micro completo eseguito con il tracker integrato su un clone temporaneo del repository Axiom senza alterare il backlog Macro; istruzioni agenti (AGENTS.md, protocollo, template `axiom.py`) e procedura di aggiornamento dei progetti già inizializzati documentate.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review DEEP indipendente. Non dichiarare DONE in assenza di evidenza obbligatoria.

## M4 — UX terminale

<a id="axi-018"></a>

### AXI-018 — CLI interattiva e dashboard

**Modalità:** STANDARD · **Blocco:** M4-UX

**Dipendenze:** AXI-017

Implementare Bubble Tea/Huh/Lip Gloss con status, navigazione e wizard init.

**Criteri di accettazione:**

- AXI-018-AC01: Tastiera, resize, cancel e terminal restoration; no-color e output headless.
- AXI-018-AC02: Nessuna logica di stato duplicata nella TUI.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-019"></a>

### AXI-019 — Workflow interattivi

**Modalità:** STANDARD · **Blocco:** M4-UX

**Dipendenze:** AXI-018

Aggiungere brief, filtri, configurazione e conferme per azioni mutative.

**Criteri di accettazione:**

- AXI-019-AC01: Operazioni identiche alla CLI headless; conferme chiare.
- AXI-019-AC02: Snapshot e smoke terminale, accessibilità base.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-020"></a>

### AXI-020 — Gate UX

**Modalità:** DEEP · **Blocco:** M4-GATE

**Dipendenze:** AXI-018, AXI-019

Audit visivo e funzionale su terminali target.

**Criteri di accettazione:**

- AXI-020-AC01: Smoke nativi e snapshot riproducibili.
- AXI-020-AC02: Approvazione estetica esplicita prima di dichiarare gate DONE.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

## M5 — Aggiornamenti e release

<a id="axi-021"></a>

### AXI-021 — Upgrade e uninstall

**Modalità:** DEEP · **Blocco:** M5-UPDATE

**Dipendenze:** AXI-020

Manifest con hash, migrazioni versionate, backup e gestione conflitti; uninstall non distruttivo.

**Criteri di accettazione:**

- AXI-021-AC01: Upgrade preserva stato e customizzazioni; rollback/recovery provati.
- AXI-021-AC02: Nessuna esecuzione remota implicita; checksum verificati.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-022"></a>

### AXI-022 — Contratto orchestratori

**Modalità:** STANDARD · **Blocco:** M5-API

**Dipendenze:** AXI-021

Stabilizzare output JSON, fencing e protocolli per Gatling/Beacon, senza introdurre server.

**Criteri di accettazione:**

- AXI-022-AC01: Contract tests e documentazione per integrazione.
- AXI-022-AC02: Nessuna dipendenza da provider IA o rete.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

<a id="axi-023"></a>

### AXI-023 — Packaging e gate release

**Modalità:** DEEP · **Blocco:** M5-GATE

**Dipendenze:** AXI-021, AXI-022

Audit sicurezza, dipendenze, licenza approvata, packaging multipiattaforma e release locale.

**Criteri di accettazione:**

- AXI-023-AC01: Matrice Windows/Linux/macOS verificata; nessun requisito obbligatorio non eseguito.
- AXI-023-AC02: Release/push solo con autorizzazione esplicita; backup e istruzioni riproducibili.

**Verifica:** eseguire i test mirati indicati dai criteri e `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review secondo protocollo. Non dichiarare DONE in assenza di evidenza obbligatoria.

## M6 — Micro nativa, robustezza Windows e collaudo finale

Milestone autorizzata dal proprietario il 2026-12-09 (D011). È indipendente da M4 e M5, che restano non autorizzate, e dal cutover di Gatling.

<a id="axi-026"></a>

### AXI-026 — Modalità Micro nativa nella CLI Go

**Modalità:** DEEP · **Blocco:** M6-MICRO

**Dipendenze:** nessuna

Portare nella CLI Go la modalità Micro del tracker Lite (AXI-025, D009/D010), preservandone contratti, funzionalità e garanzie e riusando il motore Go esistente: lifecycle, store, lock, CAS, fencing ed evidenze. Una sola lavorazione attiva per progetto in `.axiom/` (`request.md`, `tasks.json` con schema Macro, `events.jsonl`, `evidence/`), esclusa da Git. Interfacce: opzione `--micro`, comandi `new [--cancel]` e `approve` con impronta del piano. Il piano è suddiviso in micro-task con dipendenze, eseguibili in concorrenza da più agenti: claim esclusivi, lock, revisioni CAS, evidenze sotto `.axiom/evidence/` con SHA-256, review indipendenti e gate finale. Le istruzioni installate da `axiom init` usano esclusivamente la CLI Go: nessuna dipendenza da Python e nessuna copia manuale di script. Nessuna riprogettazione dell'architettura; Macro invariata.

**Criteri di accettazione:**

- AXI-026-AC01: Parità con il ciclo di vita Micro di AXI-025-AC01 e AXI-025-AC02 nella CLI Go: bozza non eseguibile; `approve` lega l'impronta di request e piano e richiede un gate DEEP che dipende da ogni altro micro-task; un piano modificato dopo l'approvazione blocca le scritture; `new` è sotto lock, idempotente e rifiutato con lavorazione attiva senza `--cancel` o con claim vivi; revision monotona, CAS e fencing; evidenze confinate in `.axiom/evidence/` con SHA-256 verificato a review e done. Test specifici, compreso un test di più micro-task della stessa richiesta eseguiti in concorrenza da processi distinti; regressione Macro invariata.
- AXI-026-AC02: Le istruzioni installate (template `AGENTS.md`, protocollo, `CLAUDE.md`) e quelle del repository descrivono la modalità Micro solo con la CLI Go, per Claude Code e Codex. Un progetto inizializzato con `axiom init`, senza Python, completa un ciclo Micro.

**Verifica:** test mirati, `go test -race ./...`, `scripts/verify.py`; registrare comando, esito, SHA e limitazioni. Review DEEP indipendente.

<a id="axi-027"></a>

### AXI-027 — Robustezza Windows delle sostituzioni atomiche

**Modalità:** DEEP · **Blocco:** M6-WIN

**Dipendenze:** nessuna

Analizzare il fallimento intermittente `Access is denied` sulla sostituzione atomica dei file su Windows (evidenza AXI-017 del 2026-12-09, `TestInitPartialFailureRollsBack`) e, se il difetto è confermato, correggerlo nel punto condiviso, preservando atomicità, integrità e rollback.

**Criteri di accettazione:**

- AXI-027-AC01: Causa analizzata e documentata. Se confermata: sostituzione resa robusta alle violazioni di condivisione transitorie con tentativi limitati, senza mai lasciare il file di destinazione parziale o assente, con un test che riproduce la condizione. Garanzie di rollback e creazione esclusiva invariate.

**Verifica:** test mirati, `go test -race ./...`, `GOOS=windows go vet ./...`; validazione nativa nel pacchetto unico di AXI-028. Review DEEP indipendente.

<a id="axi-028"></a>

### AXI-028 — Collaudo finale Macro e Micro

**Modalità:** DEEP · **Blocco:** M6-GATE

**Dipendenze:** AXI-026, AXI-027

Collaudo end-to-end con la CLI Go installata dalla distribuzione: Macro e Micro su un progetto nuovo e su uno esistente (copie temporanee, mai i repository reali), esecuzione realmente concorrente di più micro-task della stessa richiesta, assenza di regressioni Macro. Tutte le validazioni native Windows raggruppate in un unico pacchetto finale.

**Criteri di accettazione:**

- AXI-028-AC01: Su Linux, con il binario della distribuzione: Macro e Micro completati su un progetto nuovo e su uno esistente; almeno due micro-task della stessa richiesta eseguiti in concorrenza da processi distinti, con claim esclusivi e nessuna scrittura persa; suite completa senza regressioni.
- AXI-028-AC02: Pacchetto unico di validazione nativa Windows con gli stessi scenari e la suite completa; esito registrato senza dichiarare risultati non eseguiti. macOS dichiarato BLOCKED.

**Verifica:** registrare comando, esito, SHA e limitazioni. Review DEEP indipendente.
