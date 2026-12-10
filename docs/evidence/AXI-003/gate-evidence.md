# AXI-003 — M0 foundations gate — evidence

Date: 2026-11-29 · Branch: axiom/m0-gate · Base: 3203beb69c1b (main, AXI-001+AXI-002 DONE)

## Commands run and results

| Command | Result |
|---|---|
| `python3 scripts/verify.py` | PASS tracker + selftest (2/2), exit 0 |
| `python3 scripts/tasks.py validate` | OK rev 9: 23 tasks, graph acyclic, requirements sha256 match, policy invariants hold |
| `PATH=.build/toolchain/go/bin:$PATH GOTOOLCHAIN=local GOFLAGS=-mod=readonly go build ./...` | exit 0 |
| `GOTOOLCHAIN=local GOFLAGS=-mod=readonly go vet ./...` | exit 0 |
| `python3 scripts/test_tasks.py -q` (included in verify) | 3 tests OK |

## Contracts and matrix verified

- docs/COMPATIBILITY-MATRIX.md: 12 commands + 9 transitions with references to reference/memento/tasks.py (L251/260/209/282/351/363/382/407/438/448) and scripts/tasks.py — verified by independent review (nietzsche-subagent, APPROVED).
- docs/CLI-CONTRACTS.md: exit codes 0–6, versioned JSON envelope (schema_version/command/revision/data), tasks.json schema v2, local Go 1.27.4 toolchain pinning, license NOT chosen (D004 open).
- go.mod: module axiom, go 1.27.4, zero external dependencies; reproducible build with GOTOOLCHAIN=local + GOFLAGS=-mod=readonly.

## Limitations and blockers

- The transitional Python bootstrap is not a security boundary (docs/BOOTSTRAP.md): Windows lock untested, no native multi-process, no crash durability, no claim fencing, no strict schema, no exact cumulative review range, no strong evidence provenance — all M1 deliverables (AXI-004..008).
- Go build/vet verified on Linux x86_64 only; native Windows/macOS untested.
- License NOT chosen: left to the owner (D004 open). No publication until approved.
- Cumulative independent review of the M0-AUDIT block: APPROVED (nietzsche-subagent); DEEP review of this gate: in progress (this document is the pre-review evidence).
- No critical blocker: the known gaps are all tracked as R1–R15 in docs/evidence/AXI-001/regression-list.md and assigned to M1 (AXI-004..008).

## Resolution of DEEP review findings (carson-subagent, CHANGES_REQUESTED)

| Finding | Severity | Action |
|---|---|---|
| legacy_done() not documented in the audit | P2 | Documented in audit-report §17b + regression list R17 + matrix (legacy_done section) |
| section() IndexError edge case | P3 | Documented in audit-report §17c + regression list R16 |
| axiom binary not gitignored | P3 | removed; `/axiom` added to .gitignore |
| AXI-003 submit state not committed | P3 | administrative commit on the gate branch |
| ready() ranking not documented | P3 | Documented in audit-report §17d |

No critical blocker emerged; R1–R17 remain tracked and assigned to M1 (AXI-004..008).
