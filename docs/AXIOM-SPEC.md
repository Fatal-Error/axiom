# Axiom — Specifiche funzionali v0.1
Agents change. Rules remain.

Axiom è un prodotto indipendente, offline, per governare lo sviluppo agentico in repository Git. Non è un coding agent, scheduler, server, SaaS o componente obbligatorio di Gatling. Gatling è sospeso fino al gate MVP M3. Nessuna dipendenza da provider IA, framework o runtime esterni nella distribuzione finale. Git è un prerequisito. Il bootstrap Python è transitorio.

## Funzioni
- `axiom init` rileva root, stack (anche multiplo), branch di integrazione e file esistenti; propone piano e chiede solo informazioni mancanti. `--plan` non scrive; `--apply` esplicito. Modalità non interattiva con config esplicita; niente supposizioni per ambiguità.
- Genera `.axiom/config.toml`, manifest versionato, AGENTS.md e adattatori CLAUDE/GEMINI/Copilot se selezionati, tasks.json, protocollo, DoD, decisioni, progress, handoff ed evidence. Non sovrascrive file non gestiti; propone merge o file separato. Non tocca codice applicativo.
- `import` / `export`: piano JSON versionato, adattatore Memento v2, migrazione dello stato separata da import nuovi task; dry-run, collisioni esplicite, preservazione history. Markdown è fonte requisiti, non stato live. Import Markdown arbitrario non è garantito: serve formato dichiarato o conversione verificata.
- Tracker: validate/status/ready/brief/claim/submit/review/done/block/unblock/release/reopen. Dipendenze, milestone, review blocks, revision CAS, claim ID, storia, SHA Git ed evidenze. Nessun DONE per test mancanti. FAST/STANDARD/DEEP. Un coordinator per progetto inizialmente.
- `verify`, `doctor`, `configure`, `upgrade`, `uninstall`: verifiche deterministiche configurabili, diagnosi, aggiornamenti non distruttivi, backup e ripristino. Profili Go/Rust/Node/PHP/Python/generic/Compose. Nessuna esecuzione di comandi da repository non fidato senza autorizzazione.
- CLI headless con JSON e codici di uscita stabili; TUI moderna successiva al MVP. Installer Windows/Linux/macOS, binario Go nativo, nessun Docker obbligatorio.

## Confini
Gli agenti gestiscono Git e implementazione; Axiom verifica e registra stato, non esegue merge/push autonomi nel MVP. L'identità del reviewer è dichiarata e auditabile, non prova crittografica di indipendenza. Nessuna rete, telemetria o API a pagamento di default. Nessun database o dashboard web. Integrazione futura via CLI JSON; nessun doppio writer Gatling/Axiom.

## Accettazione MVP
Installazione in copia Gatling, import dei 49 task senza perdere stato, ciclo claim→submit→review→done con commit ed evidenze, prove native Windows/Linux, avvio agenti indipendente dal prodotto. La prova macOS nativa resta obbligatoria prima della release multipiattaforma. Nessun rilascio o push senza approvazione.
