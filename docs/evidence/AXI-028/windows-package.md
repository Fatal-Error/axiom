# AXI-028-AC02 — Pacchetto unico di validazione nativa Windows

Pacchetto `axiom-windows-validation-20261209-axi028.zip` (non versionato, in `.build/windows-validation/`):

| Oggetto | Valore |
|---|---|
| Zip | SHA-256 `591dbdb1b4e3c3b83ef289edf46e5f03719d7e263a54151590d96900232a07d4`, 39 file |
| `SHA256SUMS` del pacchetto | `c54d2e6b4c74fb5ce181d6763ecb77ce679ce114a0fd26298c5b8ad35074a9e2` (38 voci: ogni file tranne sé stesso, compreso `dist/axiom-bb7cec5cff97/SHA256SUMS`; verificato con `sha256sum -c`) |
| Commit sotto test | `bb7cec5cff9790b120c5dfe936dabea4e7bb3df8`, tree `6218982a0b739d95fa8ff424a615c704ab2d2105` |
| `repo/axiom.bundle` | `main` `33a3b4b`, `axiom/m6-gate` `bb7cec5` |
| `repo/gatling.bundle` | stesso file del pacchetto AXI-017 (SHA-256 `347dab90…86d4`), `main` `96c7632` |
| Distribuzione | `dist/axiom-bb7cec5cff97`: `windows-amd64/axiom.exe` `2c2af359…42ed6`, `windows-arm64/axiom.exe` `097e7410…9842`, identici alla build della distribuzione collaudata su Linux (build riproducibile) |
| Binari di test | `native/windows-{amd64,arm64}`: 10 binari ciascuno (compreso `axiom-e2e.test.exe`), hash nei `manifest.json` |
| Istruzioni | `WINDOWS-VALIDATION.md` + `tools/winval.ps1` (helper del pacchetto AXI-017, riferimenti aggiornati) |

Scenari, gli stessi di AC01:
- installazione dalla distribuzione in un prefisso isolato e `version`;
- suite completa dei binari di test nativi, compresi i test Micro (AXI-026) e di sostituzione atomica (AXI-027);
- collaudo E2E con il binario installato: progetto nuovo e copia di Gatling, Macro e Micro, micro-task concorrenti da processi distinti;
- riesecuzioni mirate: `TestInitPartialFailureRollsBack` ×20, che falliva in modo intermittente prima di AXI-027, ed E2E ×3;
- controllo che checkout e sorgente Gatling restino intatti;
- disinstallazione.

Aggregati per AXI-026, AXI-027 e AXI-028; macOS dichiarato BLOCKED.

**Esito Windows: NOT_RUN.** Richiede l'esecuzione sulla macchina Windows del proprietario. Nessun risultato Windows è dichiarato qui. Le evidenze riportate dal proprietario saranno acquisite e verificate, come per AXI-017.

Round 2 (review DEEP round 1 APPROVED con un P2 non bloccante): il `SHA256SUMS` del pacchetto ometteva `dist/axiom-bb7cec5cff97/SHA256SUMS` (un file corrotto in transito avrebbe dato FAIL invece di BLOCKED). Rigenerato escludendo solo `./SHA256SUMS` e rifatto lo zip; il resto del pacchetto è invariato. Lo zip del round 1 è conservato come `axiom-windows-validation-20261209-axi028-r1.zip`: non va usato.
