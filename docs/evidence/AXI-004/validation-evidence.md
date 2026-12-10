# AXI-004 — Data model and validation — evidence

Date: 2026-11-29 · Branch: axiom/m1-core · Base: 9e4f2ce (main, M0 complete)

## Commands run and results

| Command | Result |
|---|---|
| `go build ./...` (PATH=.build/toolchain/go/bin:$PATH GOTOOLCHAIN=local GOFLAGS=-mod=readonly) | exit 0 |
| `go vet ./...` | exit 0 |
| `go test ./internal/domain/ -v` | 25/25 PASS (valid, real repo, cycle, duplicates, altered baseline, unknown field, legacy DONE, milestone count, missing anchor, read-only, error shape, nil task, path traversal, symlink escape, determinism, nil mode on active, invalid priority) |
| `go run ./cmd/axiom validate --root .` | exit 0, JSON envelope schema_version=1, valid=true, errors=[] |
| `python3 scripts/tasks.py validate` (Python vs Go parity) | OK — both validators agree on the real tasks.json (rev at submit time; see the tracker for the live value) |

## Criteria coverage

- AC01 (valid/invalid fixtures; cycles, duplicate IDs, altered baseline rejected): tests in `internal/domain/validate_test.go` — DAG cycle, duplicate ID, sha256 mismatch, unknown field, legacy DONE, milestone count, missing anchor, invalid status.
- AC02 (structured errors, no modification on read): `domain.Error{Code, Message}`; test `TestReadDoesNotModifyFile` checks that the tasks.json bytes stay identical after Load+Validate; `TestStructuredErrorShape` checks non-empty code/message.

## R17 (legacy_done)

Explicit rejection: DONE record without execution_mode → error `legacy.record_rejected` instead of bypassing the review/mode checks. No legacy record present today (all tasks carry execution_mode); migration remains manual and documented.

## R7 (strict schema)

Decoding with `DisallowUnknownFields` on tasks.json top-level and for each task; unknown fields → load error. `schema_version` other than 2 → error. Empty slices normalized to non-nil for write stability.

## Limitations and blockers

- Only Linux x86_64 verified (local toolchain); native Windows/macOS untested (AXI-005/009).
- The Go validator is a functional parity of the Python bootstrap, not its replacement: the Python tracker remains the operational source during M1.
- No write command implemented in this task (claim/submit/review/done remain for AXI-007/008); `axiom validate` is the only CLI surface.

## Rework after CHANGES_REQUESTED (carver-subagent, mendel-subagent)

Findings fixed: Load panic on null task (structured error); Ready ignores unknown dependencies (task excluded from the ready list); deterministic validate output (milestone/gate/block/cycle iterated in stable order, sorted keys); error envelope vs CLI contract (errors on stderr, empty stdout on failure); requirements_source path traversal confined to the root (baseline.path_escape); invalid priority → schema.priority_invalid; unknown priority ranked last; R9 guard covered by a dedicated test; status counts only for allowed statuses; Mentions rune-aware; dead exitState removed.

Tests: `go test -race -count=2 ./...` PASS (domain + store). New tests: TestReadySkipsUnknownDependency, TestReadyFastWithBlockNeverProvisional, TestLoadRejectsNullTask, TestValidateRejectsPathTraversal, TestValidateDeterministicOutput.

### Round 2 (mendel-subagent)

Findings fixed: nil execution_mode on a non-DONE task → schema.mode_invalid (+ mode_rationale); invalid priority → schema.priority_invalid (outside the mode block, covers all non-legacy tasks); path confinement via EvalSymlinks root+target + regular file (symlink escape rejected); dedicated message for an empty ID; test for each case (25/25 PASS).
