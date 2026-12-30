# AXI-038 evidence — Axiom Skills gate

Commit under test: `08c16c1` (branch axiom/m7-gate, from `main` at AXI-037 DONE). Linux amd64, Go 1.27.4, clean tree, temporary files in memory (TMPDIR on tmpfs). No push, no release.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (1s) |
| vet-darwin | exit=0 (1s) |
| selftest | exit=0 (10s) |
| race | exit=0 (19s) |
| e2e-installed | exit=0 (6pass,0skip) |
| test_dist | exit=0 (3s) |
| test_guides | exit=0 (12s) |
| test_init_gate | exit=0 (1s) |

race = `go test -race ./...` (unchanged packages from the Go test cache); vet-* = `go vet ./...` with that GOOS; selftest = the checks of `scripts/verify.py` (Lite).

## Distribution

`python3 scripts/dist.py --version 0.3.0`, six targets, built twice with the same `SHA256SUMS`; installed with `install.sh` in an isolated prefix. SHA-256:

```
b59ff8edb4bb375294946a0d481f3bddf7af55e1ce54f705f6c2451daadd3053  linux-amd64/axiom
1ad04f7b56f2bfe77b27d32a9ac56beda048133b078ba5d2fa996fe3e44adb33  linux-arm64/axiom
94c1ce63543b71bb66dccf84956690ddfe805b8bc42140665e3aab26383776c3  darwin-amd64/axiom
11efac085cba3fd781c6b378bd923d0bbbba11c7b0fbee4cdcbbecbc3f39b00b  darwin-arm64/axiom
81d1a1c9e6bbf2dc6e07fa674e692cdddc460641208bfbb5fd1316c4841705e0  windows-amd64/axiom.exe
c7de02fa820d41dd36c984a0411f2a284d7116bddf7a87b707ad1757ffd383a0  windows-arm64/axiom.exe
```

## AC01 — end to end

`AXIOM_E2E_BIN=<installed axiom> AXIOM_E2E_OLD_BIN=<0.2.2 built from its tag> AXIOM_E2E_EXISTING=<Gatling, only cloned> go test -count=1 -v ./e2e`: exit 0, six tests, none skipped. Each command is a separate process of the installed binary.

| Scenario | Test |
|---|---|
| New project: init, Macro milestone, automatic retrospective, Micro with concurrent agents | TestE2ENewProject |
| Existing project (clone of Gatling, 49 tasks) | TestE2EExistingProjects |
| Go: lock, `implement-go` and `review-go`, typed evidence, retrospective, Micro with a lock | TestE2ESkillsByStack/go |
| Stack without specialization (Rust): generic skills with declared fallback; refused when a specialization is required | TestE2ESkillsByStack/without-specialization |
| Micro without `axiom init`, with a lock; writes no project file | TestE2EMicroWithoutInit |
| Made by 0.2.2 with a closed milestone and a customized file: upgrade, then skills and retrospective | TestE2EFrom022 |

Regression found and corrected here: the end-to-end test of M6 started a Micro plan right after a gate, which a due retrospective now holds. The product was right and the test out of date; it is skipped without an installed binary, so no block had run it.

## AC02 — skills in the work of AXI-037, and ways around the rules

Checked by a script that fails on any difference:

- Skills recorded in the tracker equal the approved lock and the compiled files (`.agents`, `.claude`) at the approved head: implement `implement-go` 1.0.0 `3de2e557f3e0`, review `review-go` 1.0.0 `3ad68478d126`.
- Journal (revision): claim 277, submit 278, block 279, unblock 280, claim 281, submit 282, review 283, submit 284, review 285, done 286.
- Review: `reviewer-docs-2` APPROVED of `54c80f5`, the submitted head, integrated in `f46fc8f` on `main`; the claim is of `coordinator`.
- Changed between the approved head and the integrated commit, records only: `.axiom/journal.jsonl`, `docs/evidence/M7-DOCS/findings-round2.json`, `docs/evidence/M7-DOCS/review-round2.md`, `tasks.json`.
- Evidence at the submitted head: AXI-037-AC01 PASS integration-test, AXI-037-AC02 PASS inspection.
- Measures: 21 marks for implementation, review, verification; tokens declared for the two reviewers: 355950.

TestE2ENoWayAround: each attempt is refused with the documented exit code and leaves `tasks.json` as it was: approving one's own authorization, a mode or milestone not authorized, a claim outside the scope, an agent changing the settings of the teams or ending the run, resuming after the revocation; a skill that replaces a mandatory section, a skill changed after the approval of the lock, a lock with another fingerprint, or approved by the agent of the run; evidence of another type, untyped, or not in the submitted commit; self-review, a lighter review, closing without a review; a changed metric in a retrospective. The adversarial review itself is that of the independent reviewer.

Round 1 (`docs/evidence/M7-GATE/review-round1.md`): G1, an agent could approve the skill lock. The name of a person decides in six commands: `run authorize`, `run stop --end`, `retrospective choose` and `retrospective config` refused agents already; `skills lock` (G1) and `--micro approve` (G2) did not, and now do. Names are compared without case and spacing also for the lock and the reviewer (G3); the scope of a run is tested with an authorized milestone (G4); `--findings` refuses repeated keys (G5). TestAnAgentApprovesNoLockAndNoPlan, TestOwnerCannotReviewUnderAVariantOfTheName, TestE2ENoWayAround (it fails with the binary of round 1). Eight mutations of these rules, all killed. The fingerprint of the skill lock does not change: the lock approved by the owner (D017) holds.

## AC03 — interim retrospective

`.axiom/retrospectives/M7.interim.json`: draft committed before the text of the agent, `axiom retrospective check --milestone M7 --interim` exit 0. The final one follows the closure of the gate, before any new milestone, and the owner chooses.

NOT_RUN: native Windows and macOS (cross-build and `go vet` only), PowerShell commands, real browser, interrupted writes, a voting team of real agents (votes are simulated in the tests).
