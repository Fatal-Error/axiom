# AXI-005 AC02 — Windows native validation FAIL (2026-11-29)

Data: 2026-11-29 · Branch: main e4b033e · Pacchetto: .build/windows-validation/axiom-ac02-windows-validation.zip

## Esito della validazione nativa Windows (pacchetto AC02)

Il binario Windows cross-compilato (GOOS=windows/amd64, da commit d0329b0, tree 3a6e2213) si avvia correttamente e l'enumerazione dei test tramite `-test.list=.` funziona. Tuttavia:

- TestMultiProcessLockContention FALLISCE: nessuno dei sei worker riesce ad acquisire il lock (exit code 2 = lock error per tutti i worker).
- TestCASRejectsStaleRevision provoca un crash nativo con Exception 0xc0000005 (STATUS_ACCESS_VIOLATION, lettura a 0x10) nel percorso cgocall → syscalln → Proc.Call → internal/store.lockFile (internal/store/lock_windows.go:41).
- I cinque test successivi non vengono eseguiti.

Stack trace rilevante:

```text
runtime.cgocall
syscall.syscalln
syscall.SyscallN
syscall.(*Proc).Call
axiom/internal/store.lockFile
    internal/store/lock_windows.go:41
axiom/internal/store.AcquireLock
    internal/store/lock.go:74
axiom/internal/store.Write
    internal/store/save.go:22
axiom/internal/store.TestCASRejectsStaleRevision
    internal/store/lock_test.go:191
```

## Ipotesi diagnostiche (documentate, non confermate)

Analisi statica del codice (senza riproduzione nativa disponibile in questo ambiente — Linux x86_64, nessun Wine):

- L'invocazione manuale `syscall.NewLazyDLL("kernel32.dll")` + `Proc.Call(h.Fd(), flags, 0, 1, 0, 0)` passa un literal `0` per il puntatore OVERLAPPED: nessuna struttura tipizzata, nessun lifetime garantito, layout non documentato. È una chiamata nativa fragile e non idiomatica rispetto alle API tipizzate di `golang.org/x/sys/windows` (LockFileEx/UnlockFileEx con *Overlapped).
- L'eccezione (lettura a 0x10) coincide con l'offset del campo Offset in una struttura OVERLAPPED — coerente con LockFileEx dereferenziare lpOverlapped anche quando passato come NULL.
- La firma ufficiale (da x/sys, generata dalle header Windows): `LockFileEx(HANDLE hFile, DWORD dwFlags, DWORD dwReserved, DWORD nNumberOfBytesToLockLow, DWORD nNumberOfBytesToLockHigh, LPOVERLAPPED lpOverlapped)` e `UnlockFileEx(HANDLE hFile, DWORD dwReserved, DWORD nNumberOfBytesToUnlockLow, DWORD nNumberOfBytesToUnlockHigh, LPOVERLAPPED lpOverlapped)`.
- UnlockFileEx: chiamata con 5 argomenti (HANDLE, dwReserved=0, nLow=1, nHigh=0, lpOverlapped=0) — ordine e conteggio corretti, stessa fragilità del puntatore OVERLAPPED.
- Non verificato: la causa esatta dell'eccezione nativa non è stata confermabile senza una macchina Windows o Wine; l'ipotesi è documentata come tale.

## Decisione (product owner, 2026-11-29)

La correzione e la validazione nativa Windows sono differite a un agente operante direttamente su una macchina Windows nativa. La componente Windows di AXI-005 AC02 è trasferita al task dedicato AXI-024 (obbligatorio prima della release). Non dichiarare PASS il test Windows fallito; il difetto resta documentato qui e in DECISIONS.md (D008).
