# M7-DOCS review, round 1 — CHANGES_REQUESTED

Reviewer `reviewer-docs-1` (fresh context, compiled `review-go` 1.0.0, sha256 `3ad68478d126e30f18027c8b9d0ff34a9775cc3b49a8903fcd3c13dc0a1b2898`), STANDARD. Range `3fe4cf6..3e846e4`. Summary of the report by the coordinator; findings also in `findings-round1.json`.

- **K1, P2, blocking.** `tests/test_guides.py` reads only the `sh` blocks of SKILLS-GUIDE: the inline `axiom init --adapters claude` is wrong (exit 2, `--plan` or `--apply` missing). For OPERATING-GUIDE and README it only checks that names and flags are a subset of those used: a missing mandatory flag, a wrong value, a wrong evidence format and the `dist.py` lines are not noticed (8 of 12 mutations passed). The four-target build is not recorded.
- **K2, P2, blocking.** The files at head are clean, but commit `09dc87b` holds a home path with the username, and a fast-forward would put it in `main`. Rewriting local commits needs the owner. (Rewritten afterwards with the consent of the owner, D018: the SHAs of the range above are the new ones, the reviewer saw the head as `84e1c2c`.)
- **K3, P2, not blocking.** The guides do not say to commit `.axiom/journal.jsonl` and `.axiom/retrospectives/`: in a clone the retrospective is missing (reproduced).
- **K4, P3.** The upgrade note must mention the journal. **K5, P3.** Leftovers of the old governance in HANDOFF, CLI-CONTRACTS, AGENTS. **K6, P3.** `N` for `--micro` commands.

AC01 not met because of K1; upgrade and customizations confirmed. AC02 confirmed apart from the record of the review. No weakened rule found in the protocol.

Run by the reviewer, all exit 0: gofmt, go vet (three systems), `go test -race ./...`, `verify.py`, `test_guides.py`, `test_dist.py`, `test_init_gate.py`, four-target build. Also refusals of skills and runs, Micro with a worktree, 0.2.2 and 0.3.0 on the same tracker. Not checked: native Windows and macOS, PowerShell commands, download of the release.
