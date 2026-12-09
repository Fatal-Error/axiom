# AXI-027 — Robustezza Windows delle sostituzioni atomiche

## Osservazione (evidenza AXI-017, 2026-12-09T17:32Z)

Nella suite nativa Windows (Windows 11, NTFS, `%TEMP%`), `TestInitPartialFailureRollsBack` è fallito una volta:

```
rename …\005\.axiom\.axiom-tmp-3958862438 …\005\.axiom\manifest.json: Access is denied.
```

Il file è `docs/evidence/AXI-017/windows-20261209T173513Z/evidence/native/results/axiom-internal-project.test.exe.log`. Le 5 riesecuzioni isolate sono tutte PASS. `init` ha annullato il lavoro dal proprio journal, come previsto.

## Analisi

- **Su Windows, `os.Rename` usa `MoveFileEx(MOVEFILE_REPLACE_EXISTING)`.** La chiamata fallisce con `ERROR_ACCESS_DENIED` (5) o `ERROR_SHARING_VIOLATION` (32) se un altro processo tiene aperta la destinazione senza `FILE_SHARE_DELETE`. Antivirus, indicizzatore e backup aprono così i file appena scritti, per brevi istanti. Su POSIX `rename` sostituisce anche un file aperto, quindi il caso non esiste.
- **Il percorso di `manifest.json`** è usato da un solo test, in una directory temporanea propria. Un handle lasciato aperto da Axiom renderebbe il fallimento deterministico, e le 5 riesecuzioni isolate lo escludono. Resta un handle esterno e transitorio.
- **Il codice non tollerava questa condizione in nessun punto di sostituzione:**
  - backup e salvataggio di `tasks.json` (`internal/store/save.go`): ogni scrittura del tracker;
  - file gestiti da `init`, compresi rollback e recupero (`internal/project/init.go`);
  - approvazioni di `verify` (`internal/verify/verify.go`).

  Su Windows qualsiasi comando che scrive poteva quindi fallire in modo intermittente. Lo stato restava comunque integro: la sostituzione è atomica, il CAS impedisce le scritture perse, `init` ha il rollback.

**Esito:** difetto di robustezza confermato nel codice. La condizione è riprodotta in modo deterministico dal test Windows qui sotto. La conferma che questa sia proprio la causa osservata su Windows arriverà dal pacchetto nativo di AXI-028, che esegue il controllo di riproduzione.

## Correzione

`store.Replace(tmp, path)` (`internal/store/replace.go`) sostituisce `os.Rename` nei quattro punti indicati sopra:
- Su Windows, `ERROR_ACCESS_DENIED` e `ERROR_SHARING_VIOLATION` vengono ritentati con backoff (da 1 ms a 100 ms) per al massimo `ReplaceTimeout` (2 s). Qualsiasi altro errore viene restituito subito.
- Su POSIX `Replace` equivale a `os.Rename`.

Garanzie invariate:
- la rinomina è tutto o niente: un nuovo tentativo non lascia mai la destinazione parziale o assente;
- se il timeout scade, la destinazione resta com'era e il file temporaneo resta al chiamante, che lo rimuove (`defer os.Remove`);
- la creazione esclusiva (`PublishNew`, hard link) e i journal di rollback di `init` non cambiano;
- il lock e il CAS del tracker restano attorno all'intera scrittura.

## Test

| Test | Piattaforma | Cosa prova |
|---|---|---|
| `TestReplaceSwapsContentAndFailsFastOnPermanentErrors` | tutte | La sostituzione riesce. Un errore permanente (sorgente mancante) non viene ritentato e lascia la destinazione intatta. |
| `TestReplaceWaitsOutATransientHandleOnTheTarget` | Windows | Un handle sulla destinazione senza `FILE_SHARE_DELETE` riproduce la condizione: il controllo verifica che `os.Rename` fallisca con l'errore transitorio. Rilasciato l'handle dopo 300 ms, `Replace` riesce. |
| `TestReplaceGivesUpWithTargetIntact` | Windows | Se l'handle non viene mai rilasciato, `Replace` si arrende entro il timeout, con destinazione e file temporaneo intatti. |

## Esecuzioni Linux (2026-12-09, Go 1.27.4)

| Comando | Exit |
|---|---|
| `gofmt -l internal cmd` | 0 (nessun output) |
| `go vet ./...`, `GOOS=windows go vet ./...`, `GOOS=darwin go vet ./...` | 0 |
| `GOOS=windows go test -c ./internal/store` (compilazione dei test Windows) | 0 |
| `go test -race -count=1 ./...` | 0 (9 pacchetti ok) |

I due test Windows non sono eseguibili su Linux. La loro esecuzione nativa è nel pacchetto unico di AXI-028; fino ad allora non è dichiarata.
