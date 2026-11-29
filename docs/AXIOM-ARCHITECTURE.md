# Axiom — Architettura tecnica v0.1

Go stabile da verificare e fissare in AXI-002. Cobra per CLI, Bubble Tea/Huh/Lip Gloss per TUI dopo MVP; dipendenze minime, versioni bloccate. Nessuna scelta di licenza senza proprietario. Un eseguibile con template incorporati; installer separati.

## Moduli proposti
`cmd/axiom`, `internal/domain` (stati, DAG, policy), `internal/store` (JSON, lock, CAS, atomic replace), `internal/git` (argv, SHA, branch), `internal/cli` (output/exit codes), `internal/project` (detection, config, manifest, template), `internal/importer`, `internal/verify`, `internal/tui`, `templates`, `schemas`, `tests/fixtures`. Core privo di I/O implicito e UI; dipendenze verso interfacce. Nessun servizio residente.

## Contratti di persistenza
Repository Git, `tasks.json` autorevole, singolo checkout di coordinamento. Worktree secondari non sono writer; lock in git-common-dir non basta a unificare copie del JSON. Lock kernel Windows/POSIX, CAS obbligatorio per mutazioni automatizzate, fencing del claim, lettura dopo lock, validazione prima e dopo, scrittura temp nello stesso filesystem, flush e sostituzione atomica, recovery documentata. Non promettere garanzie su filesystem di rete non testati. Baseline requisiti SHA-256; normalizzazione line endings dichiarata (bootstrap usa byte esatti e .gitattributes). Schema e migrazioni versionati; conservare storico. Nessun reset silenzioso.

## Git e review
Validare branch reale, commit base/head, ancestry e branch di integrazione configurato. Evidenze PASS per SHA esatto, artifact relativo confinato, tracciato nel commit e verificabile; nuovi commit invalidano approvazioni e prove pertinenti. Rework transitivo nello stesso blocco; gate DEEP richiede tutte le attività della milestone DONE. Review cumulativa su range esatto; registrare sessione e reviewer distinto. Nessun merge implicito dalla CLI. Test con repo temporanei, niente credenziali reali. Non confondere verifica di metadati con verità della review.

## Init e upgrade
Plan/apply con manifest dei file generati, hash e versione template; distinguere file gestiti, personalizzati e estranei. Validazione path e symlink, backup, rollback o recovery espliciti. Nessun override di AGENTS.md senza consenso. Config locale e segreti fuori Git; niente segreti nei template. Verifiche con argv e timeout, ambiente minimo e autorizzazione dei profili; cancellazione process tree da testare.

## Interfacce
JSON versionato, stdout per dati e stderr per diagnostica, exit code documentati; nessun parsing di testo umano richiesto. TUI usa lo stesso core; nessun prompt in headless. Integrazione orchestratori via processo locale, lock e CAS; non promettere scheduling distribuito.

## Migrazione
Il riferimento Python allegato è materiale di audit, non distribuzione del prodotto. Bootstrap adattato in scripts; note e test in docs/BOOTSTRAP.md. M0 congela matrice parità; M1 Go e migrazione di prova; M3 adozione Gatling su copia. Non modificare Memento live.
