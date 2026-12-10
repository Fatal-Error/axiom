# AXI-002 — Contracts and Go toolchain evidence

Date: 2026-11-29 · Branch: axiom/m0-audit · Base: cb54b8665e98 (AXI-001 submitted)

## Toolchain

- Go 1.27.4 linux/amd64, downloaded from go.dev, sha256 `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840` (verified via sha256sum -c)
- Local installation in `.build/toolchain/` (gitignored); no global install; GOTOOLCHAIN=local

## Commands run and results

| Command | Result |
|---|---|
| `go build ./...` (GOTOOLCHAIN=local GOFLAGS=-mod=readonly) | exit 0 |
| `go vet ./...` | exit 0 |
| `go build -o /tmp/axiom-m0-check ./cmd/axiom && /tmp/axiom-m0-check` | exit 0, output `axiom 0.0.0-m0` |
| `python3 scripts/verify.py` | PASS tracker + selftest (2/2) |

## Limitations

- Build verified on Linux x86_64 only; native Windows/macOS untested (M1, AXI-005).
- go.mod without external dependencies in the bootstrap: the reproducible build is guaranteed by the stdlib + pinning `go 1.27.4`; the M1 dependencies (Cobra) to be pinned and verified in AXI-004+.
- License NOT chosen: left to the owner (D004 open). No publication.
- CLI contracts documented in docs/CLI-CONTRACTS.md as a bootstrap contract; the complete Go CLI is M1.
