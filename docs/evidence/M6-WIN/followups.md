# M6-WIN — follow-up della review DEEP di AXI-027 (APPROVED, deep-reviewer-axi027)

Nessun rilievo bloccante. Per decisione D011 i P3 non si correggono.

- **P2, debito non bloccante (preesistente, non peggiorato).** `internal/store/save.go`, `PublishNew`: su Windows, se uno scanner tiene aperto il nuovo file senza `FILE_SHARE_DELETE`, `os.Link` riesce ma il successivo `os.Remove(tmp)` fallisce. `PublishNew` segnala quindi un errore anche se il file è stato pubblicato.
  - In `init` il file creato resta, mentre il journal riporta "rolled-back".
  - In `store.Create` viene segnalato un errore, ma `tasks.json` esiste già: il comando successivo risponde ErrExists e nessun dato va perso.
  - Correzione possibile: ignorare l'errore di `Remove` dopo un link riuscito, perché i chiamanti hanno già `defer os.Remove`.
- **P3.** `internal/store/replace.go`: la crescita di `delay` non è limitata. Con `ReplaceTimeout` oltre ~3,8 s il ciclo gira senza attese; con il valore predefinito di 2 s il problema non si presenta.
- **P3.** L'evidenza di AXI-027 cita il log di AXI-017, che si trova sul branch `axiom/m3-gate` (commit c218fd6).
- **P3.** Il retry allunga fino a 2 s l'intervallo tra il piano di `init` e la sostituzione. Il rollback di `os.Remove` sui file creati non viene ritentato: se fallisce, l'esito è comunque registrato in modo veritiero come "rollback-failed". Lo stesso limite su Windows vale per `scripts/tasks.py` (`os.replace`), lo strumento temporaneo, che resta fuori scope.
