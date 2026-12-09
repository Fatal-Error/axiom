# Progress

Bootstrap prepared; 23 TODO, no task claimed. `tasks.json` authoritative. Next AXI-001. No Go implementation yet.

### 2026-11-29 M0-AUDIT — AXI-001 + AXI-002 integrati su main
Tasks: AXI-001 DONE, AXI-002 DONE (STANDARD, block M0-AUDIT)
Branch: axiom/m0-audit 7f9b391..c5ff825; integrated c5ff825
Checks: scripts/verify.py → 2/2 PASS (tracker + selftest); go build/vet OK (locale toolchain Go 1.27.4, Linux x86_64 solo)
Review: nietzsche-subagent (fresh context) block cumulativa APPROVED; primo round CHANGES_REQUESTED corretto
Decisions/compat: D006 toolchain Go locale; D004 licenza aperta (proprietario); matrice parità in docs/COMPATIBILITY-MATRIX.md
Uncommitted state: none
Next: AXI-003 gate DEEP (M0)

### 2026-11-29 M0-GATE — AXI-003 DONE (M0 completa)
Tasks: AXI-003 DONE (DEEP, block M0-GATE)
Branch: axiom/m0-gate 3203beb..c0152a4; integrated c0152a4
Checks: scripts/verify.py → 2/2 PASS; go build/vet OK (locale toolchain Go 1.27.4, Linux x86_64 solo)
Review: erdos-subagent (fresh context) review DEEP APPROVED; primo round CHANGES_REQUESTED corretto (legacy_done, section(), ready ranking, gitignore, submit state)
Decisions/compat: D006 toolchain Go locale; matrice parità completa (12 comandi + 9 transizioni + legacy_done/section/ready/cmd_status); R1–R17 in docs/evidence/AXI-001/regression-list.md
Uncommitted state: none
Next: AXI-004 (M1, non autorizzata in questa sessione)

### 2026-11-29 M1-CORE — AXI-004 DONE, AXI-005/006 in review (M1 parziale)
Tasks: AXI-004 DONE (STANDARD, block M1-CORE); AXI-005/AXI-006 APPROVED ma non DONE (AC02 FAIL Windows nativo mancante; dipendenza AXI-005 non DONE)
Branch: axiom/m1-core d0329b0..b071689; integrated b071689 (fast-forward su main)
Checks: verify.py 2/2 PASS; go build/vet OK; go test -race -count=2 ./... PASS (domain 25 + store 7 tests); python3 scripts/tasks.py validate OK rev 57; Go validate envelope valid=true
Review: ohm-subagent (block, AXI-004+006) APPROVED; bohr-subagent (deep, AXI-005) AC01 APPROVED / AC02 OPEN — P3 nits in docs/evidence/M1-CORE/followups.md
Decisions/compat: D007 direttiva chiusura review; R7/R17 (strict schema, legacy DONE), R9/R12/R16 (ready FAST, mentions, section edge), R13 (recovery+backup), R1/R15 Windows NON VERIFICATI nativo
Uncommitted state: none (administrative commits su main)
Next: AXI-007 bloccato — dipendenza AXI-006 non DONE; gate M1 (AXI-009) bloccato fino a prova Windows nativa di AXI-005

### 2026-11-29 M1-CORE — pacchetto validazione Windows AXI-005 AC02 preparato (in attesa di evidenza)
Tasks: AXI-005/AXI-006 in REVIEW; AC02 OPEN (prova Windows nativa mancante). Nessuna modifica al codice approvato.
Branch: main e4b033e (pulito)
Checks: binario test Go cross-compilato da commit sorgente d0329b0 (tree 3a6e2213) — GOOS=windows/amd64, SHA-256 cea9d293...; manifest + script PowerShell + README in .build/windows-validation/; archivio ZIP axiom-ac02-windows-validation.zip (SHA-256 8d13c06f...)
Review: nessuno — codice già approvato non ri-revisionato (D007)
Decisions/compat: D007 mantenuta; nessuna PASS dichiarata prima dell'esecuzione reale su Windows
Uncommitted state: docs/PROGRESS.md + docs/HANDOFF.md modificati (note di sessione)
Next: product owner esegue il pacchetto sulla macchina Windows; report restituito → coordinator verifica e registra AC02, poi AXI-006 done, AXI-007/008, gate AXI-009

### 2026-12-08 M3-MICRO — AXI-025 DONE (Modalità Micro in Axiom Lite)
Tasks: AXI-025 DONE (DEEP, block M3-MICRO); registrato nel backlog (9a1ff1f, D009) prima dello sviluppo
Branch: axiom/m3-micro 9a1ff1f..9aacb57; integrated 9aacb57 (fast-forward su main)
Checks: test_tasks.py 13/13 (3 Macro + 10 Micro, incluso dogfooding su clone Axiom); verify.py 2/2; go test invariato; procedura di aggiornamento progetti verificata
Review: deepcheck-subagent (fresh context) DEEP CHANGES_REQUESTED (F1 gate non vincolato) → corretto → APPROVED a 9aacb57; follow-up P3 in docs/evidence/M3-MICRO/followups.md
Decisions/compat: D009; tracker governato dalla versione stabile al base_sha (git show 9a1ff1f:scripts/tasks.py | python3 -); plugin project-review-gate disattivato localmente (.claude/settings.local.json, non versionato)
Uncommitted state: none
Next: dogfooding reale — prossima funzionalità con `tasks.py --micro`; restano ready AXI-007 (M1) e AXI-024 (M3)

### 2026-12-08 Micro FM1/FM2 — prima lavorazione Micro reale (fuori backlog Macro)
Micro: MT-001 FM2 (d4939a4), MT-002 FM1 (3e021df) DONE integrati su main; gate MT-003 DEEP APPROVED e DONE a e1fff86 (micro completed 3/3); AXI-025 non riaperto
Checks: test_tasks.py 15/15; verify.py 2/2; review STANDARD MICRO-FM fresh-context APPROVED a 3e021df
Tracciabilità: docs/evidence/M3-MICRO/followups.md (FM1/FM2 P3→P2 risolti; nuovi P3 FM5/FM6)

### 2026-12-08 Micro FM4/FM5 — events.jsonl atomico (fuori backlog Macro)
Micro: MT-001 FM4+FM5 (20ebc36) DONE; gate MT-002 DEEP APPROVED e DONE a 4afbfec (micro completed 2/2); AXI-025 non riaperto
Checks: test_tasks.py 18/18; verify.py 2/2; 3 nuovi test falliscono su 669b257; review STANDARD MICRO-EV fresh-context APPROVED a 20ebc36
Tracciabilità: docs/evidence/M3-MICRO/followups.md (FM4/FM5 P3→P2 risolti; nuovi P3 FM9–FM11); fsync/power-loss esclusi (product owner)

### 2026-12-08 Micro autonomia operativa (fuori backlog Macro, D010)
Micro: MT-001 motore (3d89ed4), MT-002 istruzioni/template (beda4ce) DONE; gate MT-003 DEEP; piano 31c41e6429ac approvato dal product owner
Checks: test_tasks.py 24/24 (6 nuovi); verify.py 2/2; collaudo progetto generato ex novo; clone pulito; review STANDARD MICRO-AUTONOMY fresh-context APPROVED a beda4ce
Tracciabilità: docs/evidence/M3-MICRO/followups.md (FM16–FM18 P3); autorizzazione solo in `authorized_milestones`; scritture Macro ora con `--expect-revision` e `--claim`
Gate: MT-003 DEEP `reviewer-deep-gate-1` CHANGES_REQUESTED a 6752ae6 (P2: AXI-007 interrotto, cicli improduttivi) → corretto in 334b50e → APPROVED e DONE a 334b50e; micro completed 3/3; follow-up FM16–FM23 (P3). AXI-007/008/009 fuori perimetro autonomo fino a decisione del proprietario (HANDOFF).

### 2026-12-08 M1-LIFECYCLE — AXI-007, AXI-008 DONE
Branch: axiom/m1-lifecycle (2f6daeb..); AXI-007 recuperato dal tentativo sospeso, AXI-008 nuovo; integrati su main (fast-forward)
Checks: gofmt, go vet, go test -race ./... exit 0; verify.py 2/2; smoke CLI su clone temporaneo
Review: DEEP fresh-context round 1 CHANGES_REQUESTED (F1–F3 P2) → corretti → round 2 APPROVED (P2-A non bloccante, P3 in followups)
Next: AXI-009 gate M1

### 2026-12-08 M1-GATE — AXI-009 DONE (M1 completata)
Branch: axiom/m1-gate; integrato cf82bfb (fast-forward)
Checks: go test -race, vet, gofmt; verify.py 2/2; tests/parity.py (37 passi, nessuna deviazione inattesa); tests/migration_trial.py (15 controlli PASS)
Review: DEEP fresh-context APPROVED (P2 non bloccante G1, P3 G2–G9 in docs/evidence/M1-GATE/followups.md)
Next: M2 AXI-010

### 2026-12-08 M2-INIT — AXI-010, AXI-011 DONE
Branch: axiom/m2-init; integrato 728893a (fast-forward)
Checks: go test -race, vet, gofmt; verify.py 2/2
Review: DEEP fresh-context; AXI-011 round 1 CHANGES_REQUESTED (P2-1) → round 2 APPROVED; P3 in docs/evidence/M2-INIT/followups.md
Next: AXI-012 (smoke Windows/macOS del proprietario)

### 2026-12-09 M3-COMPAT — AXI-024 DONE (Windows nativo; macOS BLOCKED)
Branch: axiom/m3-compat; integrato 296ca7b (fast-forward)
Evidenza: axiom-windows-evidence-20261209T141652Z.zip (SHA-256 7663a65a…), verbatim in docs/evidence/AXI-024/windows-20261209/; runner PARTIAL 67/0/1 (unico skip POSIX) accettato dal proprietario; store 8/8, stress 20/20, nessun crash
Review: DEEP round 1 CHANGES_REQUESTED (P1 log ignorati da .gitignore) → round 2 APPROVED; follow-up docs/evidence/M3-COMPAT/followups.md

### 2026-12-09 M2-DIST — AXI-012 corretto, BLOCKED sulla smoke nativa
Branch: axiom/m2-dist (73a5de1 codice+evidenza); prima esecuzione Windows FAIL (PS 5.1: $PSScriptRoot vuoto nel default di param()); correzione nel corpo dello script, test di regressione (statico su tutti i .ps1, installer da altra directory)
Checks: tests/test_dist.py 7/7; verify.py 2/2; go vet/test
Review: STANDARD fresh-context APPROVED (P3 in dist-evidence.md)
Next: esecuzione del proprietario di axiom-windows-validation-20261209-axi012.zip; macOS BLOCKED

### 2026-12-09 M2 — AXI-012 DONE, gate AXI-013 DONE (M2 4/4)
- AXI-012: evidenza Windows `axiom-windows-evidence-20261209T150703Z.zip` (SHA-256 5db662c8…), 18/18 obbligatori PASS; copia con dati personali oscurati in docs/evidence/AXI-012/windows-20261209T150703Z/. Review STANDARD APPROVED. Integrato 63cda47. macOS BLOCKED.
- AXI-013: `tests/test_init_gate.py` (init end-to-end con il CLI installato: diff prima/dopo, idempotenza, input mancante headless, rollback e ripristino). Review DEEP APPROVED (P3 in docs/evidence/M2-GATE/followups.md). Integrato 88eceb5.

### 2026-12-09 M3-IMPORT — AXI-014 BLOCKED (D007)
- Branch `axiom/m3-import` (non integrato, head 1bd08e2): `axiom import` (`plan` | `memento-v2`), ID `PREFISSO-NNN[SUFFISSO]`, trial su Gatling (49 task conservati) e Memento (rifiuto esplicito).
- Review DEEP: round 1 CHANGES_REQUESTED (2 P2 bloccanti) → corretti; round 2 CHANGES_REQUESTED con un nuovo P2 bloccante introdotto dalla correzione (N1, CLI `--expect-revision` in dry-run) → BLOCKED per regola D007. Dettagli: docs/evidence/M3-IMPORT/followups.md.
- Next: decisione del proprietario sul round 3.

### 2026-12-09 M3-IMPORT — AXI-014 DONE
- Round 3 autorizzato dal proprietario: N1 (`--expect-revision` in dry-run) corretto con test CLI. La corsa tra `init --apply` e `import --apply` è stata riprodotta e corretta con la creazione esclusiva (hard link).
- Review DEEP round 3 APPROVED; P3 in docs/evidence/M3-IMPORT/followups.md. Integrato ccb5bde.

### 2026-12-09 M3-VERIFY — AXI-015 e AXI-016 BLOCKED (D007)
- Branch `axiom/m3-verify`, non integrato:
  - AXI-015 `axiom verify`: head 6750756;
  - AXI-016 `axiom doctor` e `axiom handoff`: head 037b776.
- AXI-015:
  - round 1 CHANGES_REQUESTED (F1: Ctrl-C/SIGTERM lasciava vivo l'albero del comando) → corretto;
  - round 2 CHANGES_REQUESTED con un nuovo P2 bloccante introdotto dalla correzione (N1: un'interruzione tra due comandi può risultare PASS con exit 0) → BLOCKED per D007.
- AXI-016: round 1 CHANGES_REQUESTED (F1 HEAD staccato, F2 exit di handoff) → corretto e reinviato; bloccato come dipendente provvisorio.
- Dettagli e correzione pronta: docs/evidence/M3-VERIFY/followups.md (sul branch anche le evidenze AXI-015 e AXI-016).
- Next: decisione del proprietario sul round 3 di AXI-015.

### 2026-12-09 M3-VERIFY — AXI-015 e AXI-016 DONE
- Round 3 autorizzato dal proprietario: N1 (un'interruzione con comandi non avviati non è mai PASS/exit 0) ed E1 (esiti non registrati dichiarati, riesecuzioni distinte). Scope congelato.
- Review di blocco APPROVED (block-reviewer-m3-verify-5). Integrato f53a8ac (fast-forward).
- Riesecuzione su main f53a8ac (2026-12-09T16:59:51Z, worktree pulito): gofmt, `go vet` linux/windows/darwin, `go test -race` (9 pacchetti), verify.py 2/2, test_dist, test_init_gate, import_trial: tutti exit 0.
- Follow-up: docs/evidence/M3-VERIFY/followups.md.
- Next: AXI-017 (gate MVP su Gatling).

### 2026-12-09 M3-GATE — AXI-017 BLOCKED (gate umani)
- Gate su Gatling (copia, mai Gatling stesso) eseguito su Linux a 01b5d82: adozione e migrazione senza reset, GAT-001 riconciliato, fixture E2E con review e merge verificato. Tutto PASS.
- Validazioni Windows residue (AXI-014..017) raccolte in un solo pacchetto, con review indipendente APPROVED al round 2. In attesa dell'esecuzione del proprietario e della sua approvazione al cutover.
- Rischio cutover: CRLF su Windows (Gatling senza `.gitattributes`).
- Next: zip di evidenza Windows → review DEEP AXI-017 → approvazione al cutover.

## 2026-12-09 — M6
- AXI-027 DONE: sostituzione atomica robusta su Windows.
- AXI-026 DONE: modalità Micro nativa nella CLI Go, istruzioni installate solo Go, concorrenza multi-processo provata.
- AXI-028 DONE: collaudo finale.
  - Linux PASS.
  - Windows nativo PARTIAL 138/0/1, accettato dal proprietario: unico SKIP, il test POSIX.
  - Review DEEP APPROVED.
  - M6 chiusa.
- Distribuzione definitiva 0.2.0 per Linux e Windows, con la guida `docs/GUIDA-OPERATIVA.md`.
- Sviluppo per uso interno concluso.
