# M2-DIST — follow-up della review STANDARD finale (standard-reviewer-axi012-2, head e85970b, APPROVED)

Range 0d04853..e85970b. Nessun P0/P1.

- **P2 (non bloccante, decisione del proprietario):** la copia della prima esecuzione Windows (`docs/evidence/AXI-012/windows-20261209/`, aggiunta a 73a5de1) contiene il nome utente Windows nei percorsi. Lo stesso vale per `docs/evidence/AXI-024/windows-20261209/`, già su main. La copia della seconda esecuzione è oscurata. Il nome è già nella storia locale (mai pubblicata). Oscurarlo nell'albero di lavoro è possibile con un commit dedicato; toglierlo dalla storia richiede una riscrittura, quindi l'approvazione del proprietario, prima di qualsiasi push.
- P3: `install.ps1` (righe 49 e 83) scarta le voci vuote del PATH utente quando lo riscrive. Dopo installazione e disinstallazione può cadere un `;` finale: le voci restano identiche, il valore grezzo no.
- P3: se il prefisso era l'unica voce del PATH utente, la disinstallazione lascia il valore `Path` vuoto (REG_EXPAND_SZ) invece di rimuoverlo. Innocuo.
- P3: nel pacchetto di validazione, `steps/91-summary.ps1` scrive gli stati come letterali. I pacchetti futuri dovrebbero calcolarli dai file di evidenza. Il reviewer ha ricontrollato i 18 controlli sui file grezzi.
- P3 ancora aperti dalle review precedenti, elencati in `docs/evidence/AXI-012/dist-evidence.md`:
  - la trap EXIT non viene eseguita da dash su SIGINT;
  - le voci `%VAR%` equivalenti al prefisso non sono riconosciute;
  - non c'è un test Go di `axiom version`;
  - `test_dist.py` non è in `verify.py`;
  - il controllo statico analizza anche `docs/evidence/**/*.ps1`;
  - `-Dist` relativo esplicito non è mai stato provato nativamente.
