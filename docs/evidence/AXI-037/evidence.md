# AXI-037 evidence

Code commit: `6cc7d6d` (branch axiom/m7-docs). Linux amd64, Go 1.27.4. Commands run on a clean tree, temporary files in memory (TMPDIR on tmpfs).

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-darwin | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (0s) |
| selftest | exit=0 (12s) |
| race | exit=0 (14s) |
| test_dist | exit=0 (3s) |
| test_guides | exit=0 (17s) |
| test_init_gate | exit=0 (2s) |

race: packages without changes since the previous run come from the Go test cache.

## AC01 — documented commands, new and existing projects

- `tests/test_guides.py`, with the 0.3.0 distribution built for the four targets, archived, unpacked and installed with the lines of the guide. `commands.txt` has every command with its exit code: 163 runs, 3 of them with the exit 5 the guide announces, the others 0.
- `docs/SKILLS-GUIDE.md`: its 52 commands are read from the file and run in order on a Python project, with the outcomes the guide describes (specialization of the project, fallback, refusals, lock, adaptive run, vote of a team of 5, choices of a person, rollback, end of the run); its `git add` lines are run too.
- `docs/OPERATING-GUIDE.md`, `README.md` and the commands inside the text of all three: scenarios run the documented lines literally in a shell, placeholders filled in, and the test fails when a documented line is not, to the letter, one that was run with exit 0.
- Mutations of the guides on copies: 12 (those that round 1 found unnoticed, plus others), all found by the test.
- Errors found and corrected: `import --format memento-v2` was refused when the old state does not name its integration branch or the requirements file is missing; the inline `axiom init --adapters claude` lacked `--apply`; the guides did not commit the journal and the retrospectives.
- Projects: new; existing with its own `AGENTS.md`; made by the released 0.2.2 (tag `v0.2.2`, built here), not customized and customized. Upgraded without changes to `tasks.json` or to customized files; an edited compiled skill is kept.
- NOT_RUN: the PowerShell commands (no Windows), the download from the release page (0.3.0 is not published), `axiom verify` of the go profile of this repository (not approved).

## AC02 — this task under the skills

- Claimed at revision 277 by the CLI built from `c5996a2` (integrated code), SHA-256 of the binary `6d086307880497ee6dc44c1996cb19836c7cf348334f179cdac2b0dfd15b35a4`. The skill lock `e85db1209721` was approved by the owner (D017). Submitted at revision 278 and taken back before any review, because the command log had a local path; claimed again with the same skills.
- Skills recorded by the claim in `tasks.json`:
  - implement: `implement-go` 1.0.0, sha256 `3de2e557f3e093c20291b9d85871c98d60e0de15bd3693b739120d888d85288f`, specialization for stack go (skill lock)
  - review: `review-go` 1.0.0, sha256 `3ad68478d126e30f18027c8b9d0ff34a9775cc3b49a8903fcd3c13dc0a1b2898`, specialization for stack go (skill lock)
- Compiled in `.agents/skills` and `.claude/skills` (`.axiom/skills.manifest.json`); `skills resolve` says `compiled: current`.
- Phases measured in `.axiom/journal.jsonl`: implementation start 16:59:23, implementation start 16:59:41, implementation end 17:04:21, verification start 17:04:21, verification end 17:06:34, review start 17:06:34, review end 17:06:48, verification start 17:07:01, verification end 17:07:10, review start 17:07:11, review end 17:12:23, review start 17:36:02, review end 17:36:02 (184740 tokens), implementation start 17:36:02, implementation end 17:37:49, verification start 17:37:49, verification end 17:38:06 (2026-12-30, UTC). The first start preceded the claim; the first review phase, before the submission was taken back, measured nothing; the empty one after round 1 only declares the tokens of its reviewer. Tokens of the implementation are not known to the agent, so they are not declared.
- Evidence of this submission is typed (`integration-test`, `inspection`). Round 1 of the independent review with the compiled `review-go`: `docs/evidence/M7-DOCS/review-round1.md`, findings in the tracker. The record of the final round completes this criterion.

Limitations: no native Windows or macOS run. The Lite tracker can no longer write this repository's tracker (D017): its tests use a copy without the fields of the Go CLI.
