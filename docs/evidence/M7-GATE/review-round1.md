# M7-GATE review, round 1 — CHANGES_REQUESTED

Reviewer `reviewer-gate-1` (fresh context, compiled `review-go` 1.0.0), DEEP. Range `f3219e2..a244be1`, milestone audited from `329a120`. Summary of the report by the coordinator; findings also in `findings-round1.json`.

- **G1, P2, blocking** (`internal/lifecycle/skills.go`): `LockSkills` refuses only `state_owner` and the owners of unfinished tasks, not `process.agents`. Reproduced: with a run open, the agent adds a project skill without checks, approves the new lock in its own name (exit 0) and claims with it. Same class as F5 and G6 of M7-RUN; it falls between AXI-032 and AXI-035, so no block review saw it.
- **G2, P2, not blocking** (`internal/lifecycle/micro.go`): the agent of a Macro run approves a Micro plan. Older than M7.
- **G3, P3** self-review with a case or space variant of the name (as in 0.2.2). **G4, P3** an empty assertion of `e2e/skills_test.go`. **G5, P3** repeated keys in `--findings`. **G6, P3** `touches` of the interim proposals. **G7, P3** HANDOFF.

AC01 met: distribution rebuilt with the same hashes, six e2e tests, 16 product mutants (9 killed by e2e, the other 7 by the unit tests). AC02: the part on AXI-037 confirmed; the adversarial part found G1. AC03 met for the interim part: numbers recounted from the cited files. Audit: AXI-029..AXI-037 DONE with an approved review of their head, 70 SHAs and artifacts resolve, no new dependency, nothing personal since `329a120`, no push or release.

Attacks refused: authorizations approved by their agent, reused or changed fingerprints, claims outside the run or after expiry, false evidence (paths, symlinks, types, uncommitted), stale claims, 12 concurrent claims and 8 concurrent votes, replayed and foreign votes, agents acting as persons, new plans while a retrospective is due, 10 of 11 falsifications of the plan (the other only narrows who may choose), journal tampering, 27 of 30 hostile skills (the others keep the mandatory sections first and intact), symlinks, Micro plans changed after approval.

Run by the reviewer, exit 0: gofmt, go vet (three systems), `go test -race -count=1 ./...`, `verify.py`, `test_guides.py`, `test_dist.py`, `test_init_gate.py`, e2e. Not checked: native Windows and macOS, PowerShell, interrupted writes, a real voting team, shallow clones, whether declared tokens and approvals are true.
