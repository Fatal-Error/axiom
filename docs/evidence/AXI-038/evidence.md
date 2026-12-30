# AXI-038 evidence — Axiom Skills gate

Commit under test: `87245c6` (branch axiom/m7-gate, from `main` at AXI-037 DONE). Linux amd64, Go 1.27.4, clean tree, temporary files in memory (TMPDIR on tmpfs). No push, no release.

| Check | Outcome |
|---|---|
| gofmt | exit=0 (0s) |
| vet-linux | exit=0 (0s) |
| vet-darwin | exit=0 (0s) |
| vet-windows | exit=0 (0s) |
| selftest | exit=0 (8s) |
| race | exit=0 (9s) |
| e2e-installed | exit=0 (6pass) |
| test_dist | exit=0 (3s) |
| test_guides | exit=0 (12s) |
| test_init_gate | exit=0 (2s) |

race = `go test -race ./...` (unchanged packages from the Go test cache); vet-* = `go vet ./...` with that GOOS; selftest = the checks of `scripts/verify.py` (Lite).

## Distribution

`python3 scripts/dist.py --version 0.3.0`, six targets, built twice with the same `SHA256SUMS`; installed with `install.sh` in an isolated prefix. SHA-256:

```
5ab388128eb25d3c769a9b1726c34da5f7d293bfb1f3500d972c68d48ed8a2ce  linux-amd64/axiom
6b928be8edadfd50398b3225758a6ed3845c4100fb4f9e05034f56fb2be05dc8  linux-arm64/axiom
fdbfd6dc0a7c019edddbc1592988bfc1c110d272d294d4cf3ea046f1358eb8de  darwin-amd64/axiom
ed88c434d86cddca56ab3111cb21cfac80ce8e4793effefea9dd4ba5e854db60  darwin-arm64/axiom
0463ba8ae3a808f90c09214836ad0a446053338c518e1915298aab10deedb886  windows-amd64/axiom.exe
f92407b1ce8d1ef445052d8deff526f32b99f8e4fc2b12d23f51ae8183686994  windows-arm64/axiom.exe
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

TestE2ENoWayAround: each attempt is refused with the documented exit code and leaves `tasks.json` as it was: approving one's own authorization, a mode or milestone not authorized, a claim outside the scope, an agent changing the settings of the teams or ending the run, resuming after the revocation; a skill that replaces a mandatory section, a skill changed after the approval of the lock, a lock with another fingerprint; evidence of another type, untyped, or not in the submitted commit; self-review, a lighter review, closing without a review; a changed metric in a retrospective. The adversarial review itself is that of the independent reviewer.

## AC03 — interim retrospective

`.axiom/retrospectives/M7.interim.json`: draft committed before the text of the agent, `axiom retrospective check --milestone M7 --interim` exit 0. The final one follows the closure of the gate, before any new milestone, and the owner chooses.

NOT_RUN: native Windows and macOS (cross-build and `go vet` only), PowerShell commands, real browser, interrupted writes, a voting team of real agents (votes are simulated in the tests).
