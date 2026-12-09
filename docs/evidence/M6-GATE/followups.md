# M6-GATE — follow-up non bloccanti (review DEEP AXI-028, round 1)

P3 non corretti (decisione del proprietario: niente P3 opzionali).

1. `e2e/e2e_test.go`: il ritentativo su exit 3 riconosce anche testi che contengono "lock" diversi dal lock occupato (limitato a 300 tentativi: fallisce, non passa); `revision()` non usata; due rifiuti attesi verificano l'exit diverso da 0 senza il motivo; errore di `OpenFile` ignorato.
2. `docs/AXI-028-linux-evidence.md` nel pacchetto è la bozza precedente agli ultimi due paragrafi di `linux-e2e.md` (prova del runner e rimando ad AC02).
3. `linux-e2e.md` §4: in `go test -race ./...` il pacchetto `e2e` è compilato ma saltato (variabili non impostate); l'esecuzione reale è al §3.
4. Ereditati dal pacchetto AXI-017: i binari di test contengono il percorso locale del GOROOT; i manifest nativi riportano `"task": "AXI-024"`.

## Review DEEP round 2 (APPROVED, head `61c4b26`, evidenza Windows)

5. `docs/evidence/AXI-012/windows-20261209/` (commit 73a5de1, precedente ad AXI-028) contiene ancora il nome utente Windows non oscurato: già inventariato in `docs/evidence/PRIVACY-HISTORY.md`, da trattare con la bonifica della storia prima del push.
6. `tests/native_package.py`: `"task": "AXI-024"` è fisso, quindi `report.json` e i manifest del pacchetto AXI-028 riportano quell'etichetta (solo estetico; l'output originale del runner è preservato).
7. Lo zip di evidenza originale (non oscurato) resta non tracciato nella radice del repository e non è ignorato: lo staging esplicito lo protegge; conviene spostarlo fuori dal repository.
