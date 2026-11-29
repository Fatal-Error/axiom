# Axiom — Contratti CLI e schema (AXI-002)

Stato: contratto di bootstrap M0. La CLI Go completa è M1; questo documento fissa i contratti che la implementeranno. Non una specifica finale: eventuali cambiamenti richiedono revisione esplicita.

## Exit codes (stabili, machine-readable)

| Code | Significato |
|---|---|
| 0 | successo |
| 1 | errore generico di runtime (I/O, parsing, stato invalido) |
| 2 | input non valido (argomenti, flags, JSON malformato) |
| 3 | stato non consentito (transizione illegale, task non ready, CAS mismatch) |
| 4 | Git/integrazione fallita (branch errato, SHA non ancestrale, repo non valido) |
| 5 | review/gate non soddisfatti (evidenza mancante, review pending, gate incompleto) |
| 6 | toolchain/ambiente mancante o non autorizzato |

Le code 1–6 sono stabili per automazione; testo umano su stderr, dati JSON su stdout. Nessuna code di successo diversa da 0.

## Output JSON (envelope versionato)

```json
{
  "schema_version": 1,
  "command": "status",
  "revision": 0,
  "data": { }
}
```

- `schema_version`: incrementato su breaking change del payload; i consumer devono ignorare campi sconosciuti.
- `command`: nome del comando che ha prodotto l'output (es. `status`, `ready`, `brief`).
- `revision`: revision di tasks.json al momento della lettura/scrittura (CAS base).
- `data`: payload specifico per comando; forma documentata per comando in M1 (AXI-006).
- Errori: stdout vuoto o envelope con `error` field? No — errori vanno su stderr come testo + exit code; stdout resta JSON solo per successo. Non promettere parsing di testo umano.

## Schema di tasks.json (bootstrap → Go)

- `schema_version: 2` (bootstrap Python). Go M1 mantiene il formato di lettura compatibile; migrazione versionata separata dallo stato live (AXI-004).
- Campi task: `id, milestone, title, priority, dependencies[], specification, deliverable, acceptance_criteria[{id, description}], execution_mode, mode_rationale, review_block, status, attempt, evidence[{acceptance_id, artifact, result, head_sha}], owner, claim_id, branch, worktree, base_sha, head_sha, integrated_sha, claimed_at, updated_at, review, blocker`.
- `revision`: intero, incrementato una volta per scrittura; CAS via `--expect-revision`.
- Invarianti (validate): vedi `docs/COMPATIBILITY-MATRIX.md` §Invarianti.

## Toolchain Go (pinning)

- Go 1.27.4 (stable, verificato il 2026-11-29 da go.dev; sha256 linux/amd64: `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840`).
- Toolchain locale in `.build/toolchain/` (gitignored); nessun install globale. `GOTOOLCHAIN=local` per evitare download impliciti.
- `go.mod`: `module axiom`, `go 1.27.4`, zero dipendenze esterne nel bootstrap M0 (stdlib only). Dipendenze minime e versionate bloccate in M1 (Cobra per CLI; TUI dopo MVP).
- Build riproducibile: `go build ./...` + `go vet ./...` con `GOFLAGS=-mod=readonly GOTOOLCHAIN=local`; niente network al build time se il modulo è stdlib-only.

## Licenza

Non scelta: resta al proprietario (D004 aperto in DECISIONS.md). Nessuna licenza applicata nel bootstrap; non pubblicare finché non approvata.
