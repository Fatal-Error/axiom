# AXI-008 — Submit, review and done — evidence

Branch `axiom/m1-lifecycle`, provisional claim (AXI-007 in REVIEW, same M1-LIFECYCLE block). Code: `internal/lifecycle/review.go`, CLI `cmd/axiom/main.go` (`submit`, `review`, `done`), tests `internal/lifecycle/review_test.go`. Parity with `scripts/tasks.py` (do_submit, do_review, do_done, invalidate_dependents), Macro only (Micro excluded, D009).

## Commands run (Linux x86_64, local Go 1.27.4, GOTOOLCHAIN=local GOFLAGS=-mod=readonly)

| Command | Result |
|---|---|
| `gofmt -l cmd internal` | no files |
| `go vet ./...` | exit 0 |
| `go test -race -count=2 ./...` | exit 0 (domain, lifecycle, store) |
| `python3 scripts/verify.py` | 2/2 PASS |
| CLI smoke on a temporary clone of main (binary from d4f7ae0) | see table |

| Smoke case | Exit |
|---|---|
| submit without evidence for AC02 | 5 |
| submit with malformed `--evidence` | 2 |
| valid submit (envelope `head_sha`, `reviews_cleared`) | 0 |
| review by the owner | 5 |
| review on a head different from the submitted one | 5 |
| valid review | 0 |
| done from the feature branch | 4 |
| done with an integrated SHA that does not contain the head | 4 |
| valid done on main after fast-forward | 0 |
| repeated done | 3 |

After the smoke, `python3 scripts/tasks.py validate` on the clone: OK rev 71 (the state written by the Go engine is valid for the bootstrap).

## AC01 — stale PASS or invalid artifact does not close; review on wrong SHA rejected

- `TestSubmitRejectsInvalidEvidenceAndHeads`: artifact not committed at the head (5), absolute, `../`, symlink outside the repository, unknown criterion, disallowed result (2), criterion without evidence (5), head unknown or not descending from the claim's base (4), stale claim (3); state unchanged on every refusal.
- `TestReviewRejectsOwnerWrongHeadAndType`: owner as reviewer, different reviewed head, `self` type for STANDARD (5); disallowed result (2); task not in REVIEW; no review recorded.
- `TestDoneRejectsStaleOrInvalidClosure`: missing review; approval superseded by rework and new submit; FAIL evidence even if approved; integrated SHA without the head; branch different from the integration branch; integrated SHA outside the branch; (round 2) evidence on a path absent at the head. Every refusal leaves REVIEW; then the valid closure succeeds.

## AC02 — transitive rework, complete gate, dependencies and integration with temporary repos

- `TestTransitiveReworkAndDependencies`: chain AXI-001→002→003 in the same block; done of the dependent before the dependency rejected; CHANGES_REQUESTED on AXI-001 clears the reviews of AXI-002 and AXI-003 (transitive) and returns AXI-001 to IN_PROGRESS; approval of a dependent during the rework rejected (`review.stale_approval`); block closure in a single call in dependency order.
- `TestGateRequiresCompleteMilestone`: the DEEP gate refuses `block` reviews; with AXI-003 not finished the gate done is rejected and names the task.
- `TestSubmitReviewDoneFullCycle`: claim→submit→review→done, `integrated_sha` recorded, HEAD unchanged (no Git mutation).
- All tests use temporary Git repositories (`t.TempDir`), no credentials.

## Round 2 (after DEEP review CHANGES_REQUESTED, F1 and F2)

- F1: the artifact is verified in the tree committed at the head (`git ls-tree -z`, only blobs 100644/100755), at submit and at done; the working tree does not count. New cases in `TestSubmitRejectsInvalidEvidenceAndHeads`: committed symlink with a regular file in the working tree (2), artifact absent at the declared head (5), directory (2), `docs/../../outside.md` (2). `TestDoneRejectsStaleOrInvalidClosure`: evidence naming a path absent at the head does not close (5).
- F2: duplicate evidence for the same criterion rejected (2), FAIL+PASS case.
- Commands: `gofmt -l cmd internal` no files; `go vet ./...` exit 0; `go test -race -count=2 ./...` exit 0; `python3 scripts/verify.py` 2/2 PASS.

## Limitations

- Clearing the dependents' reviews in `submit` is defensive: with domain validation a dependent cannot have an APPROVED review while its predecessor is in rework, so the branch has no end-to-end case that clears anything (covered by the CHANGES_REQUESTED path, same function).
- The Python bootstrap remains the operational tracker until the cutover (AXI-009). Windows/macOS not verified (AXI-024).
