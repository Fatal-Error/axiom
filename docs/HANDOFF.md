# Handoff — Axiom

Stato corrente: `python3 scripts/tasks.py status` (autorevole). Le sezioni seguono l'ordine cronologico: la più recente è in fondo.

## Stato al 2026-11-29 (storico, superato dal tracker)

- main: b92ab90 (fast-forward da axiom/m1-core; AXI-004 DONE a b071689)
- Tracker: rev 57; M0 3/3, M1 1/6 (AXI-004 DONE)
- Branch: main (integrato). Feature branch axiom/m1-core mantenuto per riferimento.

## Completato in questa sessione

- AXI-004 (Modello dati e validazione) — DONE. Schema strict (DisallowUnknownFields), errori strutturati, baseline SHA-256 confinata al root (symlink escape respinto), legacy DONE rifiutati (R17), DAG/milestone/anchor/gate validati, output deterministico. 25 test domain + parità Python verificata.
- AXI-005 (Persistenza atomica e lock) — codice approvato, AC01 APPROVATO (bohr-subagent deep): lock interprocesso POSIX (flock non-bloccante), CAS sotto lock, save atomico temp+fsync+rename, backup atomico tasks.json.bak, recovery documentata, crash test reale, multiprocesso, worktree/symlink alias refusal, env leak sanitizzato. AC02 OPEN — prova Windows nativa mancante (R1/R15); non DONE per regole tracker.
- AXI-006 (Readiness e brief) — codice approvato (ohm-subagent block): status/ready/brief Go con ranking, provisional same-block solo (FAST mai), JSON envelope stabile, brief task/block, parità Python verificata. Non DONE — dipendenza AXI-005 non DONE.

## Blocchi aperti

- AXI-005 AC02: prova Windows nativa assente in questo ambiente (Linux x86_64 solo). R1/R15 restano aperti. Richiede una macchina Windows per la verifica reale, oppure dichiarazione esplicita del gap al product owner.
- AXI-006: bloccato da AXI-005 (dipendenza).
- AXI-007/008/009: non ready (dipendenze non DONE) — non iniziare finché AXI-005 non chiude.
- Gate M1 (AXI-009): non eseguibile finché AXI-005 non è DONE.

## Decisioni

- D007 (product owner 2026-11-29): classificazione finding P0/P1 obbligatorio, P2 se compromette requisiti/criteri/sicurezza/correttezza/invarianti altrimenti debito documentato, P3 non bloccante = follow-up. Ciclo review concluso a APPROVED con soli finding non bloccanti; nessun refactor di codice approvato.
- D006: toolchain Go locale (1.27.4), zero dipendenze esterne nel bootstrap M0/M1; Cobra/TUI da pinare in fasi successive.
- Licenza D004: aperta (proprietario) — non blocca sviluppo interno, impedisce pubblicazione.

## Follow-up P3

docs/evidence/M1-CORE/followups.md — F1–F8 (nil guards, code mislabel, DEEP fixture test, crash worker exit codes, exported var, sanitizedEnv broadness, Windows syncDir, nativa policy di chiusura review).

## Verifica

- verify.py: 2/2 PASS; go build/vet OK; go test -race -count=2 ./... PASS; python3 scripts/tasks.py validate OK rev 57; Go validate envelope valid=true.
- Windows/macOS nativi NON verificati (cross-compilation solo).

## Prossimo passo

1. Prova Windows nativa di AXI-005 AC02 (macchina Windows o dichiarazione esplicita del gap al product owner).
2. Una volta chiuso AXI-005: done AXI-006, poi AXI-007/008 (M1-LIFECYCLE) e gate AXI-009 con review DEEP indipendente.
3. Non iniziare M2 prima del gate M1.

## 2026-11-29 — Pacchetto validazione Windows AXI-005 AC02 (in attesa di evidenza)

- Pacchetto autonomo in `.build/windows-validation/axiom-ac02-windows-validation.zip` (SHA-256 8d13c06f7951da0eac7a450fac801508281ea471ae7534f33effe34f7914992e):
  - `bin/axiom-store.test.exe` — cross-compilato da d0329b0 (tree 3a6e2213), SHA-256 cea9d2931db1c7804a83441abddd5c5d06ac3ee73713aaa61ea1cd3a0191b74c
  - `run-validation.ps1` — verifica hash, cattura ambiente, esegue i test store in repo temporanei isolati, genera `results/report.json` + `report.md`
  - `manifest.json`, `README.md` (istruzioni semplici; prerequisito: Git for Windows >= 2.28, nessuna installazione runtime)
- Stato: AC02 OPEN — nessuna PASS dichiarata prima dell'esecuzione reale su Windows.
- Prossimo passo: product owner esegue il pacchetto sulla macchina Windows e restituisce report.json/report.md; coordinator verifica le evidenze, registra l'esito di AC02 (submit), chiude AXI-005/AXI-006, poi AXI-007/008 e gate AXI-009.

## 2026-12-08 — AXI-025 Modalità Micro (DONE)

- main: 9aacb57 + commit di chiusura; tracker rev 67; M3 1/6.
- Modalità Micro disponibile: `python3 scripts/tasks.py --micro new|validate|approve|status|…` (regole in docs/DEVELOPMENT-PROTOCOL.md, sezione Micro mode). Stato in `.axiom/` locale e ignorato da Git.
- Regola di self-hosting: un task che modifica il tracker usa la versione al proprio base_sha (`git show <base>:scripts/tasks.py | python3 - --root . <cmd>`).
- Follow-up P3: docs/evidence/M3-MICRO/followups.md (FM1–FM4). Windows/macOS non verificati (AXI-024).
- Prossimo passo: usare `--micro` per una funzionalità reale nel repository Axiom (dogfooding); AXI-007 e AXI-024 ready nel backlog Macro.

## 2026-12-08 — Micro FM1/FM2 (dogfooding reale)

- Lavorazione Micro in `.axiom/` (locale, non versionata): FM2 d4939a4, FM1 3e021df su main; backlog Macro invariato, AXI-025 resta DONE.
- Tracker: stabile 0af1397 per i microtask che lo modificano (D009); il gate usa il tracker integrato.
- Follow-up: docs/evidence/M3-MICRO/followups.md (FM3–FM8 aperti, P3/fuori perimetro). Lavorazione completata 3/3, gate e1fff86. Nessun push.

## 2026-12-08 — Micro FM4/FM5

- MT-001 20ebc36 su main: `events.jsonl` sostituito atomicamente, prima di `tasks.json`, mai attraverso symlink; `new` non lo cancella più. Tracker stabile 669b257 per MT-001 (D009).
- Gate MT-002 4afbfec, lavorazione completata 2/2. Follow-up aperti: docs/evidence/M3-MICRO/followups.md (FM3, FM6–FM15). Nessun push.

## 2026-12-08 — Micro autonomia operativa (D010)

- main: beda4ce (MT-001 3d89ed4, MT-002 beda4ce) + gate MT-003; backlog Macro invariato, tracker rev 67; `ready` mostra AXI-007 e AXI-024 (M0–M3 autorizzate in `authorized_milestones`).
- **Restrizione di perimetro, in attesa del product owner: AXI-007, AXI-008 e AXI-009 esclusi dall'esecuzione autonoma.** AXI-007 ha un tentativo interrotto per stop esplicito del product owner (2026-11-29) sul branch non integrato `axiom/m1-lifecycle` (46d91fb codice, 099563b submit, 8ee4849 sospensione): era in REVIEW nel tracker di quel branch, con review indipendente CHANGES_REQUESTED mai registrata e correzioni pendenti (un test Go fallisce); su main il tracker lo mostra TODO, attempt 0. Decisione del proprietario: riprendere da `axiom/m1-lifecycle` oppure ripartire da main. Mai ripartire da zero senza quella decisione.
- AXI-024 richiede macchine native Windows/macOS del proprietario: acquisibile solo per prepararne la verifica, poi da bloccare con condizione "esecuzione nativa del proprietario".
- Regole: DEVELOPMENT-PROTOCOL sezione Autonomy (identica nel template). Ogni scrittura del tracker: `--expect-revision`; `submit`/`block`/`release`: `--claim` (in `status`); CONFLICT = uscita 3, rileggere e rivalutare. Self-hosting: `git show <base_sha>:scripts/tasks.py | python3 - --root . --expect-revision N [--claim ID] <cmd>`.
- Follow-up: docs/evidence/M3-MICRO/followups.md FM16–FM18 (P3). Nessun push.


## 2026-12-08 — Ripresa AXI-007 autorizzata (product owner)

- Restrizione di perimetro su AXI-007, AXI-008 e AXI-009 **rimossa** dal product owner: tornano nell'esecuzione autonoma (criteri di accettazione e dipendenze invariati; `authorized_milestones` invariato).
- Decisione del proprietario sul tentativo interrotto: riprendere il lavoro di `axiom/m1-lifecycle` se tecnicamente valido. Il branch originale è conservato come `axiom/m1-lifecycle-suspended` (8ee4849) fino a recupero verificato.

## 2026-12-08 — M1-LIFECYCLE DONE (AXI-007, AXI-008)

- AXI-007 recuperato da `axiom/m1-lifecycle-suspended` (codice Go invariato su main dal base, tracker del branch scartato); AXI-008 implementato. Review DEEP fresh-context: round 1 CHANGES_REQUESTED (F1 artefatto sul working tree, F2 evidenze duplicate, F3 worktree non verificato) → corretti → round 2 APPROVED. Integrati su main per fast-forward.
- Branch `axiom/m1-lifecycle-suspended` conservato (recupero verificato; eliminazione solo su decisione del proprietario).
- Follow-up: docs/evidence/M1-LIFECYCLE/followups.md. **P2-A da risolvere entro il cutover AXI-009** (done Go con FAIL+PASS scritti da altri writer); F1/F2 presenti anche nel tracker Python live (`scripts/tasks.py`), da correggere con lavorazione dedicata (D009).
- Prossimo: AXI-009 (gate M1, DEEP). Nessun push.

## 2026-12-08 — Gate M1 DONE (AXI-009)

- main cf82bfb + chiusura; M1 6/6. Review DEEP del gate APPROVED (deep-gate-reviewer-m1-1). `tests/parity.py` e `tests/migration_trial.py` ripetibili (`--ref <commit>`).
- Nessun cutover: `scripts/tasks.py` resta il tracker operativo. Precondizioni del cutover in docs/evidence/AXI-009/gate-evidence.md e follow-up M1-GATE (G1: AXI-005-AC02 FAIL+PASS storico da gestire senza riscrivere la history).
- Prossimo: M2 (AXI-010 ready); AXI-024 richiede macchine native del proprietario. Nessun push.

## 2026-12-08 — M2-INIT DONE (AXI-010, AXI-011); AXI-012 in corso

- `axiom detect` e `axiom init --plan|--apply` su main (728893a). Review DEEP: AXI-010 APPROVED; AXI-011 round 1 CHANGES_REQUESTED (P2-1 render non deterministico) → corretto → round 2 APPROVED. Follow-up I1–I8 in docs/evidence/M2-INIT/followups.md.
- Incidente: il reviewer del round 2 ha eseguito `init --apply` nella radice del repository (solo file nuovi, nessun file esistente modificato); file spostati in scratchpad, stato verificato identico.
- AXI-012 (branch `axiom/m2-dist`): build e installer pronti e testati su Linux; smoke nativa Windows (`install.ps1`) e macOS richiede il proprietario (procedura in docs/evidence/AXI-012/dist-evidence.md). Nessun push.

## 2026-12-08 — AXI-012 e AXI-024 bloccati sulle macchine native del proprietario

- Allineamento del tracker: claim e block di AXI-012 (rev 91–92) e l'handoff precedente erano solo su `axiom/m2-dist`; riportati su main con cherry-pick (solo tasks.json/docs, nessuna riscrittura). Regola: le scritture del tracker di un task bloccato vanno portate su main prima di cambiare branch. Alla ripresa di AXI-012 portare su `axiom/m2-dist` lo stato di main (in caso di conflitto su tasks.json vale quello di main).
- AXI-012: distribuzione `dist/axiom-73882c7f00d2` (ignorata da Git), procedura in docs/evidence/AXI-012/dist-evidence.md.
- AXI-024 (branch `axiom/m3-compat`): causa del crash Windows trovata (OVERLAPPED nullo) e corretta; pacchetti in `.build/native-validation/18243be40a6f/` (ignorata da Git), procedura in docs/evidence/AXI-024/native-validation.md.
- Nessun altro task ready. Nessun push.

## 2026-12-08 — Pacchetto di validazione Windows (AXI-012, AXI-024)

- Pacchetto unico, ignorato da Git: `.build/windows-validation/axiom-windows-validation-20261208.zip`. SHA-256 `1e9629de38678a9d4ada8a967d3d51f1e4904baf44073724c1af586803b3a10b`, scritto anche nel `.zip.sha256` accanto. Contenuto:
  - bundle Git con `main`, `axiom/m2-dist` e `axiom/m3-compat`;
  - distribuzione 73882c7, ricostruita da un checkout pulito, con binari identici all'originale;
  - test nativi a 18243be per windows-amd64 e windows-arm64;
  - documenti di evidenza;
  - `WINDOWS-VALIDATION.md`, prompt per un agente Windows, con gli helper in `tools/winval.ps1`;
  - `SHA256SUMS`.
- L'agente Windows restituisce `axiom-windows-evidence-<UTC>.zip` e il relativo `.sha256`. Dentro ci sono `summary.json` (stati PASS/PARTIAL/FAIL/BLOCKED per ogni controllo e per ogni task), `commands.log`, i risultati del runner e i file `steps/`.
- Alla ripresa:
  - verificare lo SHA-256 dello zip;
  - estrarlo con `python3 -I` in una cartella nuova;
  - registrare l'evidenza nei documenti dei task;
  - fare unblock, poi claim;
  - per AXI-012, portare lo stato di main su `axiom/m2-dist`.
- macOS resta BLOCKED per entrambi i task (nessuna macchina). Nessun task è stato chiuso.
- Helper e prompt hanno avuto 3 round di review indipendente (P0/P1 corretti). Nessuno ha potuto eseguirli: qui non c'è PowerShell.
- Follow-up P3: i binari di test di `tests/native_package.py` non sono riproducibili, perché manca `-trimpath` e la build avviene in una directory temporanea. La provenienza è garantita dalla costruzione e dal `manifest.json`, non da una ricostruzione.

## 2026-12-09 — AXI-024 DONE; AXI-012 corretto e di nuovo BLOCKED

- Evidenza Windows `axiom-windows-evidence-20261209T141652Z.zip` (SHA-256 `7663a65aa72b601b1aadd7081e1128bdc4324c1e66c3c8dd82f16be1c2ed70de`, verificato; lo zip resta non tracciato nella radice, copia verbatim nel repository senza i file con il PATH utente completo).
- AXI-024 DONE a 296ca7b (rev 101): PARTIAL Windows accettato dal proprietario (unico skip POSIX), macOS BLOCKED per sua decisione (ammesso da AC02; la prova macOS resta obbligatoria prima della release). Review DEEP: round 1 CHANGES_REQUESTED (P1 log) → round 2 APPROVED. Follow-up: docs/evidence/M3-COMPAT/followups.md.
- AXI-012 (branch `axiom/m2-dist`, non integrato): FAIL Windows a 73882c7 per `$PSScriptRoot` vuoto nel default di `param()` in PS 5.1; corretto a 7152e91 (risoluzione nel corpo), test di regressione, evidenza a 73a5de1; review STANDARD APPROVED; BLOCKED rev 104.
- Nuovo pacchetto (solo AXI-012, ignorato da Git): `.build/windows-validation/axiom-windows-validation-20261209-axi012.zip`, SHA-256 `90c71c2401af099e5135e358e5bdbb8735a8a30f8e4f0d6faca9c4673ef7fea6`; stesso flusso del precedente (`WINDOWS-VALIDATION.md`, ritorno `axiom-windows-evidence-<UTC>.zip` + `.sha256`). AXI-024 non va ripetuto.
- Alla ripresa: verificare lo zip di evidenza, registrarlo in docs/evidence/AXI-012/, unblock e claim su `axiom/m2-dist` (prima portarvi main; conflitti su tasks.json: vale main), submit (AC02 con macOS BLOCKED se il proprietario lo conferma), review STANDARD cumulativa, integrazione e done; poi AXI-013 (gate M2, DEEP).
- Nessun altro task ready (AXI-013 dipende da AXI-012). Nessun push.

## 2026-12-09 — M2 chiusa; AXI-014 BLOCKED per D007

- main: AXI-012 DONE (63cda47), AXI-013 DONE (88eceb5); tracker rev 119; M2 4/4, M3 2/6.
- Evidenza Windows di AXI-012 verificata, con SHA-256 corrispondente. Copia nel repository oscurata (nome utente e PATH utente); lo zip originale resta non tracciato nella radice. Le copie della prima esecuzione (AXI-012 e AXI-024) contengono ancora il nome utente Windows nella storia locale: P2 da decidere dal proprietario prima di qualsiasi push (docs/evidence/M2-DIST/followups.md).
- **AXI-014 BLOCKED**, branch `axiom/m3-import` non integrato.
  - Il codice è a 1bd08e2; i commit del tracker sono riportati su main con cherry-pick.
  - Il round 2 della review DEEP ha trovato N1: il CLI ignora `--expect-revision` in dry-run, mentre contratto ed evidenza dichiarano il controllo. È stato introdotto dalla correzione del round 1, quindi il blocco è obbligatorio per D007. La correzione è pronta (circa una riga più un test) ed è descritta in docs/evidence/M3-IMPORT/followups.md.
  - Alla ripresa, se il proprietario approva il round 3:
    1. `unblock` AXI-014 e `claim` su `axiom/m3-import`, portando prima main sul branch (in caso di conflitto su `tasks.json` vale main);
    2. correggere N1, N2 e N4;
    3. resubmit e nuova review DEEP fresh-context;
    4. poi AXI-015 → AXI-016 → AXI-017.
- AXI-017 richiederà l'esecuzione Windows del proprietario e la sua approvazione prima del cutover reale su Gatling.
- Follow-up per Gatling (repository da non modificare): il `number()` del Lite di Gatling va in errore su `GAT-009W` tra i task pronti.
- Nessun push.

## 2026-12-09 — AXI-014 DONE; AXI-015 e AXI-016 BLOCKED per D007

- main: AXI-014 DONE (ccb5bde); tracker rev 135; M3 3/6. Nessun task pronto.
- **AXI-015 BLOCKED**, branch `axiom/m3-verify` non integrato (head del codice 037b776).
  - Il round 2 ha trovato N1: con un'interruzione tra due comandi dello stesso profilo, il profilo resta PASS con exit 0 anche se i comandi successivi non sono mai partiti. È stato introdotto dalla correzione di F1 (gestione dei segnali), quindi il blocco è obbligatorio per D007.
  - Correzione pronta, poche righe più un test con un contesto che si annulla alla chiamata N: docs/evidence/M3-VERIFY/followups.md.
- **AXI-016 BLOCKED** come dipendente provvisorio. Le correzioni del round 1 sono a 037b776. Il round 2 (esito arrivato dopo il blocco, da registrare alla ripresa) conferma il codice ma chiede E1: le evidenze di AXI-015 e AXI-016 rimandano a esiti "nel commit di submit" che non esistono; serve una tabella di comandi ed exit code.
- Alla ripresa, se il proprietario approva il round 3:
  1. `unblock` AXI-015 e AXI-016, poi `claim` su `axiom/m3-verify` (portando prima main sul branch: per `tasks.json` vale main);
  2. correggere N1 e N2;
  3. resubmit di entrambi e nuove review;
  4. integrare e poi AXI-017.
- AXI-017 (gate su Gatling) richiede l'esecuzione nativa Windows e l'approvazione del proprietario prima del cutover. In Gatling GAT-001 è BLOCKED e va riconciliato esplicitamente.
- I dati personali nella storia sono inventariati in docs/evidence/PRIVACY-HISTORY.md; la bonifica avverrà prima del primo push, su decisione del proprietario.
- Nessun push.

## 2026-12-09 — AXI-017 BLOCKED sui gate umani obbligatori

- Tracker rev 145: M3 5/6, AXI-017 BLOCKED. Branch `axiom/m3-gate` non integrato.
  - Codice e test del gate: 01b5d82.
  - Evidenza: docs/evidence/AXI-017/gate-evidence.md.
- **Gate su Linux eseguito.** Suite completa a 01b5d82, tutti i comandi con exit 0. I tre test `TestGate*` passano su una copia di Gatling 96c7632:
  - adozione senza reset (`tasks.json` identico byte per byte);
  - migrazione con import (49 task);
  - GAT-001 BLOCKED riconciliato e conservato;
  - fixture end-to-end con review indipendente e merge verificato.

  Il runner nativo Linux dà 125 pass, 0 fail, 0 skip.
- **Pacchetto Windows unico** per AXI-014, AXI-015, AXI-016 e AXI-017: `.build/windows-validation/axiom-windows-validation-20261209-axi017.zip`, SHA-256 `fec5619e72f205e9850d93fb5ad096065f817fb90f4005980544434ac586ecd2`.
  - Non tocca PATH né registro e non richiede privilegi di amministratore.
  - Review indipendente: round 1 CHANGES_REQUESTED (tre problemi della procedura, corretti), round 2 APPROVED.
  - Uso: estrarre lo zip, poi «Leggi WINDOWS-VALIDATION.md ed esegui tutto in autonomia».
- **Rischio per il cutover:** Gatling non ha `.gitattributes`. Con `core.autocrlf=true`, che è il default di Git for Windows, la baseline del tracker non coincide e `validate` fallisce. Decide il proprietario: `.gitattributes` in Gatling oppure `autocrlf=false` nel clone.
- **Alla ripresa:**
  1. verificare lo zip di evidenza (SHA-256, aggregati, privacy) e versionarne una copia senza dati personali;
  2. `unblock` e `claim` di AXI-017, `submit`, review DEEP indipendente;
  3. cutover reale di Gatling solo con l'approvazione del proprietario;
  4. poi `done` e gate M3.
- M4 non è autorizzata: nessun altro task pronto. macOS BLOCKED. Nessun push.

### 2026-12-09 M6 — Micro nativa, robustezza Windows, collaudo finale
- Autorizzazione del proprietario (D011): solo M6 (AXI-026, AXI-027, AXI-028). Non autorizzati: M4, M5, cutover di Gatling, plugin, interfacce interattive, P3 opzionali. Nessun push.
- **AXI-027 DONE:** `store.Replace` ritenta per un tempo limitato su `Access is denied` / sharing violation in tutti i punti di sostituzione.
- **AXI-026 DONE:** `axiom --micro <cmd>`, con `new` e `approve --fingerprint`; impronta compatibile con Lite.
  - Claim Micro su branch locale o worktree registrato, per agenti concorrenti che scrivono con `--root` nel checkout principale; `submit` senza `--head` usa la punta del branch del claim.
  - Template solo CLI Go, versione 0.2.0.
  - Review DEEP: round 1 CHANGES_REQUESTED (P1 corretto), round 2 APPROVED.
- **AXI-028 DONE (rev 165), M6 chiusa 3/3.**
  - AC01: Linux PASS.
  - AC02: pacchetto Windows nativo eseguito dal proprietario.
    - Evidenza `axiom-windows-evidence-20261209T212939Z.zip`, SHA-256 `b93527af…c725`.
    - Copia oscurata in `docs/evidence/AXI-028/windows-20261209T212939Z/`.
    - Esito 138/0/1 **PARTIAL**, preservato. Il proprietario lo ha accettato perché dipende solo dallo SKIP POSIX (precedente AXI-024).
    - Deviazione documentata: esecuzione da una share SMB.
  - Review DEEP round 2 APPROVED a `61c4b26`; 3 P3 in `docs/evidence/M6-GATE/followups.md`.
- **Distribuzione definitiva 0.2.0** (Linux e Windows, amd64 e arm64), costruita da `6b1bbfa`. Non versionata: si trova in `.build/release/`.
  - Archivi:
    - `axiom-0.2.0.tar.gz`, SHA-256 `cf575e2d027db235e700d9fec9829c63417a6cce780200a4410584f0c8c1c49f`;
    - `axiom-0.2.0.zip`, SHA-256 `1d326964f9ae54df463401a8662235b3286a7508cef49f45a5deb4ed2f1cd6bf`.
  - La build è riproducibile.
  - Verifiche con il binario installato: E2E (progetto nuovo e copia di Gatling) PASS, suite completa OK e smoke dei comandi della guida OK.
  - Guida: `docs/GUIDA-OPERATIVA.md`, inclusa negli archivi.
- **Sviluppo della versione per uso interno concluso** (decisione del proprietario, 2026-12-09). Nessun lavoro nuovo autorizzato.
  - Restano fuori: M4, M5, il cutover di Gatling (AXI-017 BLOCKED), macOS, i P3 e la bonifica della storia prima di qualsiasi push.
- AXI-017 resta BLOCKED (sul suo branch, non integrato). macOS BLOCKED.
- **Pulizia del 2026-12-10** (decisione del proprietario).
  - Cancellati:
    - i pacchetti di validazione Windows (`.build/windows-validation/`) e nativi (`.build/native-validation/`);
    - le copie duplicate degli zip di evidenza e dei checksum.
  - I percorsi `.build/windows-validation/...` citati nelle evidenze sono quindi solo storici; gli hash registrati restano validi come riferimento.
  - Gli originali non oscurati delle quattro evidenze Windows (141652Z, 150703Z, 173513Z, 212939Z) sono conservati fuori da Git, in un unico archivio `axiom-windows-evidence-originals-20261209.tar` con `SHA256SUMS` interno e `.sha256`, nella cartella Documenti del proprietario.
  - Restano `.build/release/` (distribuzione 0.2.0), `.build/dist/` e `.build/toolchain/`.
