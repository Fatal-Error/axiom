# AXI-026 — Native Micro mode in the Go CLI

Code: commit `a1ecf39` (branch `axiom/m6-micro`, base `d234e47`). Toolchain `go1.27.4 linux/amd64` (`.build/toolchain`), `GOTOOLCHAIN=local GOFLAGS=-mod=readonly`. Linux; native Windows validation is in the single AXI-028 package.

## Implementation (reuse, no redesign)

- `internal/domain/micro.go`: `Fingerprint` (sha256 of the bytes of `request.md` + sorted JSON of `{policy, milestones, tasks}` with serialization identical to `json.dumps(sort_keys=True, ensure_ascii=False)` of the Lite tracker), `LoadIn`, `CheckMicroDir` (symlinked `.axiom` rejected), `MicroState`. `validate.go`: `ValidateIn`/`ValidateMicro`, `baseline.fingerprint_mismatch`. `ExecutionPolicy.InitialTask`/`ReleaseTask` become `*string` (Lite's `null` round-trips); optional `Evidence.SHA256`.
- `internal/store`: `Scope` and `WriteIn`/`UpdateIn` (same lock, CAS and validation before and after; in Micro the event is appended to `events.jsonl` with atomic `Replace` substitution before `tasks.json`; non-regular files rejected, never written through symlinks).
- `internal/lifecycle`: variadic scope on all transitions (Macro unchanged); `micro.go` with `NewMicro` (port of `micro_new`), `Approve`, Micro claim on a local branch or registered worktree, local evidence with SHA-256, gate check.
- `cmd/axiom`: global `--micro`, `new`, `approve`; `validate` shows the fingerprint even when writes are refused; `status` with `micro` and `claim_id`; `claim` returns `claim_id`.
- Templates (`AGENTS.md`, protocol; `CLAUDE.md` refers to `AGENTS.md`) only with `axiom --micro`; template version 0.2.0, so `axiom init --apply` updates the managed, non-customized instructions of existing projects. README and `docs/CLI-CONTRACTS.md` updated.

## AXI-026-AC01 — parity and concurrency: PASS

| Guarantee (AXI-025-AC01/AC02) | Test |
|---|---|
| draft not executable; `approve` with CAS, fingerprint ≥12 characters of the shown plan, gate per milestone; events; Macro intact | `TestMicroLifecycleAndMacroUntouched` |
| plan or request modified → writes refused, new fingerprint visible, new `approve` | `TestMicroPlanChangeNeedsNewApproval` |
| `new` refused with active work or live claims, stale CAS, agents of the previous work rejected | `TestMicroResetGuardsAndStaleAgents` |
| malformed state only with `--cancel`; monotonic revision after loss of `tasks.json`; malformed event without a safe boundary → refusal without deleting; non-regular file never truncated | `TestMicroBrokenOrLostStateIsRecoverable` |
| `events.jsonl`/`.gitignore`/`.axiom` symlinks never traversed | `TestMicroSymlinksAreNeverWrittenThrough` |
| evidence confined to `.axiom/evidence/`, SHA-256 at review and done | `TestMicroEvidencePaths`, `TestMicroLifecycleAndMacroUntouched` |
| Macro evidence rules unchanged | `TestMacroEvidenceRulesUnchanged` |
| gate depending on all micro-tasks; gate head must contain every integrated micro-task | `TestMicroGateValidatesTheWholeWork` |
| claim on registered worktree / local branch; Macro still rejects `--worktree` | `TestMicroClaimsInRegisteredWorktrees` |
| **distinct concurrent processes**: 4 processes contend for the same micro-task (a single winner), 6 micro-tasks of the same request claimed and then submitted in parallel by separate processes with retries on exit 3; no lost writes (revision = initial + 12, 6 claim and 6 submit events) | `TestMicroConcurrentAgentProcesses` (5 repeated runs: PASS) |
| plan approved by Lite (non-ASCII text, quotes, tabs, HTML) valid in Go with the same fingerprint | `TestLiteApprovedMicroPlanIsValidInGo` |

Commands and results (at commit `a1ecf39`):

- `go vet ./...` → exit 0; `GOOS=windows go vet ./...` → exit 0.
- `go test -race -count=1 ./...` → exit 0 (all 9 packages ok).
- `go test -count=1 -run ConcurrentAgent ./cmd/axiom` repeated 5 times → 5/5 ok.
- `python3 scripts/verify.py` → `2/2 PASS`.

## AXI-026-AC02 — Go CLI-only instructions, cycle without Python: PASS

- `TestInstalledInstructionsUseOnlyTheGoCLI`: the generated `AGENTS.md`, `CLAUDE.md`, protocol and DoD do not mention `tasks.py` or Python and describe `axiom --micro new|approve`, `--fingerprint`, `--worktree`. `TestAutonomySectionMatchesProtocol` stays green (Autonomy identical to the repository protocol; the exception for Micro agents is only in the Micro section). `CLAUDE.md` (Claude Code) and `AGENTS.md` (Codex) carry the same rules.
- `micro-cycle-no-python.sh` (in this folder), run with `env -i HOME=$HOME PATH=<dir with only axiom, git and POSIX utilities>` (the script checks that `python3` is not in the PATH): `axiom init` on a new project, `new`, plan, `validate` (fingerprint), `approve`, two agents in two worktrees that claim and submit from their own folder with `--root` pointing to the main checkout, review, merge, `done`, DEEP gate. Result:

```
new Micro work (previous: none)
fingerprint 42d72977928f
approve
micro state: completed
macro valid: true
events: 13
git status: 0 changes
```

## Limitations

- The E2E acceptance test with the distributed binary, existing projects and native Windows is AXI-028.
- The interruption tests at every Lite filesystem mutation (crash injection into the Python process) are not ported as such: the write order is the same (events before `tasks.json`, `tasks.json` last in `new`) and is covered by the lost or malformed state tests.
- `.axiom/tasks.json` has no `.bak` backup (local work without history, as in Lite).
- The Axiom repository keeps governing itself with the Lite tracker until the cutover (out of scope).

## Round 2 (DEEP review round 1: CHANGES_REQUESTED, rev 153)

- **P1 fixed:** in Micro, `submit` without `--head` used the HEAD of the checkout being written from (the main one, with `--root`), not the agent's work in the worktree. It now uses the tip of the claim's branch (`refs/heads/<branch>`); in Macro it stays `HEAD`. Installed protocol and `docs/CLI-CONTRACTS.md` updated. Regression in `TestMicroClaimsInRegisteredWorktrees`: commit in the worktree, main HEAD moved, submit without `--head` → `head_sha` = branch tip. Verified that the test fails without the fix.
- P3: follow-ups in `docs/evidence/M6-MICRO/followups.md`, not fixed.
- `go vet ./...` exit 0; `go test -race -count=1 ./...` exit 0 (all packages).
