# M3-VERIFY — follow-up

- **AXI-015 F4 (P3):** `--approve` approva quello che c'è su disco in quel momento. Serve `--approve --fingerprint <fp>`, come per l'approvazione dei piani micro.
- **AXI-015 F2 (P2 non bloccante, debito):** approvazioni legate a un segreto per utente, oppure salvate fuori dal repository. Oggi il confine è documentato: una git dir non creata localmente non è fidata.
- **AXI-015 F8 (P3):** su Windows un Job Object al posto di `taskkill /T`. Su POSIX resta il caso dei discendenti che chiamano `setsid`.
- **AXI-016 (P3):**
  - il controllo delle evidenze accetta come `blob` anche i symlink e rifiuta per errore i percorsi registrati non normalizzati (`d/../x.md`): andrebbe riusata la logica `ls-tree -z` del gate;
  - il controllo del manifest segue i symlink;
  - l'envelope di doctor ha `revision` 0;
  - in un partial clone `cat-file --batch-check` può scaricare oggetti mancanti.
