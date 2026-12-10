# M2-GATE — follow-ups from the DEEP review (deep-gate-reviewer-m2-1, head c6a0f2a, APPROVED)

No blocking P0, P1 or P2. The following P3s do not block closure (D007); the approved code and test were not modified.

- G2-1: in `tests/test_init_gate.py:144` the "rollback exercised" assertion always passes, because the journal lists the planned steps before writing (init.go:429-434). Today the rollback is nonetheless proven by `assert_only_added` (mutation M1 caught). A reordering of the steps (M3), however, would hollow out the test. Fix: verify that the proposal was written and then removed, or record the completed steps in the journal.
- G2-2: in `tests/test_init_gate.py:65-66` a prompt would not hang with `stdin=DEVNULL` (immediate EOF), so the docstring is inaccurate. M5 is not caught. Fix: assert empty stderr on success. Today the absence of stdin reads in `cmd/` and `internal/` is verified by inspection.
- G2-3: `tree()` (tests/test_dist.py) does not compare permissions (M4). The "no preexisting file changes" evidence holds for content. The reviewer verified separately that permissions stay unchanged.
- G2-4: the restore in the gate covers only the `create` steps: `update` (backup) is covered by the Go tests (M6). The comparison ignores leftover empty directories (for example `docs/evidence/`).
- G2-5, new: a folder without Git inside an outer repository resolves to the root of the outer one (detect.go:75), which is therefore initialized. This is consistent with the `--root` contract and causes no data loss (additions only). Suggestion: warn when `--root` is not the top level.
- Still open: I4 (plan/apply window, concurrent `--apply`), I6 (recovery after a crash), P2 of M2-DIST (Windows user name in the evidence copies, owner decision before any push). New P3 from the coordinator: `scripts/tasks.py validate` on a foreign `tasks.json` ends with a `KeyError` traceback.
