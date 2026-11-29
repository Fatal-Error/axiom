# AXI-005 — Persistenza atomica e lock — evidenza

Data: 2026-11-29 · Branch: axiom/m1-core · Base: 0bdf289 (AXI-004)

## Comandi eseguiti e esito

| Comando | Esito |
|---|---|
| `go build ./...` + `go vet ./...` (GOTOOLCHAIN=local GOFLAGS=-mod=readonly) | exit 0 |
| `go test -race ./...` | PASS domain + store (race detector attivo, Linux x86_64) |
| `go test -count=2 ./...` | PASS |
| `GOOS=windows go build ./...` / `GOOS=darwin go build ./...` | exit 0 (cross-compilation solo; nessun run nativo) |

## Test di concorrenza e recovery (internal/store/lock_test.go)

- Multiprocesso reale: 6 worker child process, lock non-bloccante — 1 successo + 5 lock-contention, file finale valid JSON, nessun .tmp residuo, backup valido. Mutua esclusione dimostrata; i writer serializzano.
- CAS: stale expect-revision respinto ("revision is 2, expected 1").
- Primary checkout: worktree rifiuta AcquireLock ("primary checkout" required).
- Symlink alias: lock via path symlinkato funziona; secondo writer sullo stesso common dir rifiutato.
- Backup/recovery: tasks.json.bak creato prima del replace; file principale corrotto → Load fallisce con errore chiaro, backup intatto; ripristino da backup → valida.

## R13 (recovery documentata)

Prima di ogni replace atomico, il file corrente è copiato in `tasks.json.bak`. Se il processo muore tra temp-write e rename, tasks.json resta invariato (rename atomico); se il processo muore durante la scrittura del backup, lo save abortisce senza toccare tasks.json. Ripristino manuale: `cp tasks.json.bak tasks.json` (documentato in docs/evidence/AXI-005/persistence-evidence.md e da riportare in HANDOFF).

## R1/R15 (lock Windows) — NON VERIFICATO nativo

Lock POSIX testato (flock, non-bloccante). Lock Windows: kernel32 `LockFileEx`/`UnlockFileEx` via stdlib `syscall.NewLazyDLL` (zero dipendenze esterne; handle Win32 raw da `os.File.Fd()`, flags FAIL_IMMEDIATELY|EXCLUSIVE_LOCK=3) ma **non eseguito su Windows nativo** — cross-compilation solo. Rimanere esplicitamente aperti; AXI-009 deve riportare la prova Windows reale o dichiarare il gap.

### Rev 32 (round 3, sartre/lorentz-subagent)

Findings corretti: gitOut sanitizza l'ambiente del child (GIT_* rimossi) — worktree refusal non aggirabile via GIT_DIR leak (test dedicato); syncDir platform-split (unix fsync dir, windows no-op documentato — os.File.Sync su directory handle fallisce su Windows); backup scritto atomicamente (temp+fsync+rename); crash hook package-level var (TestCrashAfterTempWrite) invece di env var; doc R1/R15 aggiornato a kernel32.

Test: `go test -race -count=2 ./...` PASS; GOOS=windows go build OK (cross-compilation solo — AC02 resta aperta).

## Limitazioni e blocker

- Linux x86_64 solo per i test runtime; Windows/macOS nativi non verificati (R1/R15).
- Nessun comando di scrittura Go ancora esposto in CLI: la store è coperta da test unitari/integrazione; l'uso operativo resta al bootstrap Python fino a cutover (AXI-009).

## Rework post CHANGES_REQUESTED (sartre-subagent — superseded by Rev 32; storico)

Findings corretti: Windows lock riscritto via kernel32 LockFileEx/UnlockFileEx (handle raw Win32, flags FAIL_IMMEDIATELY|EXCLUSIVE_LOCK=3; msvcrt.Locking rimosso — costanti errate e fd sbagliato); test crash mid-save reale (AXIOM_TEST_CRASH_AFTER_TEMP_WRITE → exit 3, tasks.json invariato, backup intatto); fsync directory post-rename e post-backup; chmod verificato; backup con mode originale + fsync; Release error propagato in Write; gitOut cattura stderr; multi-process test asserisce revision finale == 1 + successi.

Test: `go test -race -count=2 ./...` PASS; GOOS=windows go build OK (cross-compilation solo). AC02 resta NOT_RUN/FAIL: nessuna prova Windows nativa disponibile in questo ambiente — R1/R15 restano aperte, non trasformate in PASS.

### Rev 26 (secondo round sartre-subagent — superseded by Rev 32; storico)

Findings corretti: unlockFileEx chiamata con 5 argomenti (HANDLE, dwReserved, nLow, nHigh, lpOverlapped); seed byte ripristinato per file lock vuoto; syncDir propaga errori di Sync/Close (fsync dir post-backup e post-rename verificati); backup mode enforced via chmod post-write; crash hook documentato come test-only (AXIOM_TEST_CRASH_AFTER_TEMP_WRITE, mai settarsi fuori dai test; lascia tmp orfane ignorate da Load). Test: `go test -race -count=2 ./...` PASS; GOOS=windows go build OK (cross-compilation solo — AC02 resta aperta).

### Note di revisione (raman-subagent, round 4)

sanitizedEnv strips all `GIT_*` variables (broader than repo-discovery overrides): security trade-off — an operator relying on GIT_CONFIG_GLOBAL/GIT_CONFIG_PARAMETERS would see lock acquisition fail with "cannot resolve git directories". Defensible and documented; keep as-is.
