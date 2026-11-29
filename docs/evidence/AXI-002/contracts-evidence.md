# AXI-002 — Evidenza contratti e toolchain Go

Data: 2026-11-29 · Branch: axiom/m0-audit · Base: cb54b8665e98 (AXI-001 submitted)

## Toolchain

- Go 1.27.4 linux/amd64, scaricato da go.dev, sha256 `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840` (verificato via sha256sum -c)
- Installazione locale in `.build/toolchain/` (gitignored); nessun install globale; GOTOOLCHAIN=local

## Comandi eseguiti e esito

| Comando | Esito |
|---|---|
| `go build ./...` (GOTOOLCHAIN=local GOFLAGS=-mod=readonly) | exit 0 |
| `go vet ./...` | exit 0 |
| `go build -o /tmp/axiom-m0-check ./cmd/axiom && /tmp/axiom-m0-check` | exit 0, output `axiom 0.0.0-m0` |
| `python3 scripts/verify.py` | PASS tracker + selftest (2/2) |

## Limitazioni

- Build verificata su Linux x86_64 solo; Windows/macOS nativi non testati (M1, AXI-005).
- go.mod senza dipendenze esterne nel bootstrap: la build riproducibile è garantita dalla stdlib + pinning `go 1.27.4`; le dipendenze M1 (Cobra) da pinare e verificare in AXI-004+.
- Licenza NON scelta: resta al proprietario (D004 aperto). Nessuna pubblicazione.
- Contratti CLI documentati in docs/CLI-CONTRACTS.md come contratto di bootstrap; la CLI Go completa è M1.
