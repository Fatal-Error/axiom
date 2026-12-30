# AXI-038 evidence — Axiom Skills gate

Commit under test: `7e01afc` (branch axiom/m7-gate, from `main` at AXI-037 DONE). Linux amd64, Go 1.27.4, clean tree, temporary files in memory (TMPDIR on tmpfs). No push, no release.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-windows | exit=0 (0s) |
| vet-darwin | exit=0 (0s) |
| selftest | exit=0 (11s) |
| race | exit=0 (23s) |
| e2e-installed | exit=0 (6pass,0skip) |
| test_dist | exit=0 (2s) |
| test_guides | exit=0 (15s) |
| test_init_gate | exit=0 (1s) |

race = `go test -race ./...` (unchanged packages from the Go test cache); vet-* = `go vet ./...` with that GOOS; selftest = the checks of `scripts/verify.py` (Lite).

## Distribution

`python3 scripts/dist.py --version 0.3.0`, six targets, built twice with the same `SHA256SUMS`; installed with `install.sh` in an isolated prefix. SHA-256:

```
677fe1827a1c5bd80c1dc5564d726de1596523375e615d4a25e92ea95829ed57  linux-amd64/axiom
6022da6607393cd6eff72201c522e4fa7a3fba518184dabb6f0709b19bd0d814  linux-arm64/axiom
141152e739c5d5eb8ed37cbaf42bef1332c63c1c6bd829e990893ef6410403a7  darwin-amd64/axiom
0ceb74e282d729778ede8679563656c18ee5ff7a8e3be67e5e01e05656cc31b6  darwin-arm64/axiom
a14340fe32df1814e205c19181d4f36a88287649e46278ad7735560510f08255  windows-amd64/axiom.exe
667e39aa277bd87e1d2827d9fd0025f385a03115245013a331d735d1b0fdbfca  windows-arm64/axiom.exe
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

Round 2 (`docs/evidence/M7-GATE/review-round2.md`), after the decision of the owner (D019):

- H1: every decision reserved to a person goes through one function, `person` (`internal/lifecycle/people.go`): `run authorize`, `run stop --end`, `retrospective choose`, `config`, a `rollback` to lighter reviews, `skills lock --apply`, `--micro approve`. The name must be in `authorized_people` of `tasks.json`; agents, the coordinator and the owners of unfinished tasks are refused even if listed. Identities are recorded as `declared`; `validate` refuses any other value.
- H2: the same for a Micro plan, looking at who works in both trackers. Without a Macro backlog, or with one that has no list (before 0.3.0), only who works there is refused.
- H3: a blank name is refused (exit 2). H4: the owners of unfinished tasks are in the table of tests.
- Tests: TestOnlyAuthorizedPeopleDecide (six commands by the agent of the run, the coordinator, a worker, unregistered aliases, a similar name, nobody; missing and empty list; then the authorized person), TestWhoApprovesAMicroPlan, TestWritesKeepTheListOfPeople, TestAnyoneRollsBackToStricterReviews, TestE2ENoWayAround (it fails with the binary of round 2), TestE2EFrom022 (a project of 0.2.2 is refused until it has a list). 24 mutations, all killed.
- Limit: an agent that signs with a listed name, or edits `tasks.json`, is visible only in Git. A verified identity is outside M7: `docs/evidence/M7-GATE/verified-identity.md`. For the Lite tracker see round 3.
- The skills and the workflow did not change. This repository has no `authorized_people` yet: the owner adds it after the integration.

Round 3 (`docs/evidence/M7-GATE/review-round3.md`), after the decisions of the owner (D020):

- I1: on a changed Micro plan `release`, `block` and `unblock` pass (`givesBack`), and nothing else does before the approval. TestWhoWorksOnAMicroPlanCanApproveItAgain: the same person approves and works, from IN_PROGRESS, REVIEW and BLOCKED, with and without a skill lock that changed too.
- I2: Lite refuses to write a backlog with `authorized_people`, and to approve a Micro plan next to a backlog that has it or has `process`, also if the file is damaged or an older commit is checked out: `test_who_decides_is_checked_by_the_go_cli`, `test_governed_trackers_are_not_written`. Its own names are still compared literally.
- I3: for a Micro plan the backlog committed on the work's branch counts when the file is missing, damaged, without a valid list or of an older commit: TestWhoApprovesAMicroPlan. Limit: a branch whose committed backlog has no list has none.
- I4: the three surviving mutations are killed, with six more for the new code. I5: contract. I6: HANDOFF.
- The Lite tests also pass on a copy of this repository whose committed tracker already has the list, a run and a decided retrospective, as it will after the closure; before the correction of their fixtures 27 failed there.

## AC03 — interim retrospective

`.axiom/retrospectives/M7.interim.json`: draft committed before the text of the agent, `axiom retrospective check --milestone M7 --interim` exit 0. The final one follows the closure of the gate, before any new milestone, and the owner chooses.

NOT_RUN: native Windows and macOS (cross-build and `go vet` only), PowerShell commands, real browser, interrupted writes, a voting team of real agents (votes are simulated in the tests).
