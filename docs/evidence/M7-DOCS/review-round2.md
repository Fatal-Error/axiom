# M7-DOCS review, round 2 — APPROVED

Reviewer `reviewer-docs-2` (fresh context, compiled `review-go` 1.0.0, sha256 `3ad68478d126e30f18027c8b9d0ff34a9775cc3b49a8903fcd3c13dc0a1b2898`), STANDARD. Range `3fe4cf6..54c80f5`. Summary of the report by the coordinator; findings also in `findings-round2.json`.

- **K1-K6 resolved.** The rewrite (D018) is consistent: the SHAs in tracker and journal exist and are ancestors of the head, 68 artifacts at their recorded commits, no username or home path in files or messages of the range.
- **AC01 met. AC02 met**, apart from the record of this review. No weakened rule in the protocol.

Follow-ups, all P3, not blocking (approved content is not changed for them, D007):

- **L1** `tests/test_guides.py`: 15 of 21 mutations caught. In SKILLS-GUIDE `fill()` replaces whatever follows `--head`, `--claim`, `--fingerprint`, `--integrated`, `--expect-revision`; `bash` fences are not read; `REFERENCES` applies inside `sh` blocks too; a deleted or misplaced line of OPERATING-GUIDE passes. The docstring and the evidence of AXI-037 claim slightly more than this. Fix: replace only exact placeholders, refuse other shell fences, `REFERENCES` for inline code only.
- **L2** SKILLS-GUIDE section 7: from `main` the first line exits 4; add `git switch -c work/app-001` and the merge, or link OPERATING-GUIDE section 4.
- **L3** SKILLS-GUIDE sections 2 and 3: `git add ... .claude ...` exits 128 without the `claude` adapter.
- **L4** README: the `--micro` line belongs in its own block; OPERATING-GUIDE section 4 step 5 does not commit the journal; the command forms of AGENTS, protocol and CLI-CONTRACTS are outside the guide test.

Run by the reviewer, all exit 0: gofmt, go vet (three systems), `go test -race ./...`, `verify.py`, `test_guides.py` twice, `test_dist.py`, `test_init_gate.py`, `validate`, `doctor`. Not checked: native Windows and macOS, PowerShell commands, download of the release, `axiom verify` of this repository, every synopsis of CLI-CONTRACTS.
