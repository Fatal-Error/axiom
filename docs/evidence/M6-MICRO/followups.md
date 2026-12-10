# M6-MICRO — non-blocking follow-ups (DEEP review AXI-026, round 1)

P3 findings from the independent review of `119982e`: not fixed (owner decision: no optional P3s), recorded here.

1. `claimAt`: `task.Worktree` keeps the raw value of `--worktree` (it may be relative to the writer's folder); it is better to record the resolved path.
2. In Micro the message for a missing `--expect-revision` suggests `axiom status` instead of `axiom --micro status`.
3. Micro protocol: state explicitly that agents in worktrees write evidence to `.axiom/evidence/` of the main checkout; `--micro` without `--root` inside a worktree reports "no Micro work" (safe but misleading).
4. `Fingerprint` is computed from the Go structure: a Lite `tasks.json` lacking a key would give a fingerprint different from Lite (plans created by `new` have all the keys).
5. The Macro `tasks.json` now accepts `evidence[].sha256` (ignored by Macro, documented in the contracts).
6. Comparison of worktree and evidence paths on Windows based on `EvalSymlinks` (case, 8.3 names): native verification in AXI-028.

## DEEP review round 2 (APPROVED, head `0914b0b`)

7. An agent claiming from its own worktree with only `--root` (without `--worktree`/`--branch`) records the branch of the main checkout; its work is not accepted without a `--head` descending from the base. Possible future warning when the current folder is another worktree.
8. Intended difference from Lite: in Micro `submit` without `--head` uses the tip of the claim's branch (Lite: `HEAD`); documented in the contracts.
9. The header of `micro-cycle-no-python.sh` could list the required POSIX tools (`wc`, ...).
