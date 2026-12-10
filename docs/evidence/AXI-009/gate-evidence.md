# AXI-009 — M1 tracker gate and internal migration — evidence

Branch `axiom/m1-gate`, base 1edb67c (main with M1-LIFECYCLE DONE, tracker rev 77). Linux x86_64, local Go 1.27.4 (GOTOOLCHAIN=local, GOFLAGS=-mod=readonly), Python 3. Windows/macOS deferred to AXI-024 (D008).

## M1 milestone audit (all tasks, gate excluded)

| Task | Mode | Status | Integrated | Review |
|---|---|---|---|---|
| AXI-004 Data model and validation | STANDARD | DONE | b071689 | block, ohm-subagent, head d0329b0 |
| AXI-005 Atomic persistence and lock | DEEP | DONE | b071689 | deep, bohr-subagent, head d0329b0 (AC02 Windows → AXI-024, D008) |
| AXI-006 Readiness and brief | STANDARD | DONE | b071689 | block, ohm-subagent, head d0329b0 |
| AXI-007 Claim and operational transitions | DEEP | DONE | 75e5405 | deep, deep-reviewer-m1-lifecycle-2, head bfccd06 (round 1 CHANGES_REQUESTED) |
| AXI-008 Submit, review and done | DEEP | DONE | 75e5405 | deep, deep-reviewer-m1-lifecycle-2, head 10fe9b9 (round 1 CHANGES_REQUESTED) |

Open follow-ups: docs/evidence/M1-CORE/followups.md (F1–F8), docs/evidence/M1-LIFECYCLE/followups.md (L1–L17, F4, P2-A).

## Linux suite run (AC01)

| Command | Result |
|---|---|
| `gofmt -l cmd internal` | no files |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, lifecycle, store; cmd/axiom without tests) |
| `python3 scripts/verify.py` | 2/2 PASS (validate + test_tasks.py) |
| `python3 tests/parity.py --ref 1edb67cb282c` | exit 0, no unexpected deviation |
| `python3 tests/migration_trial.py --ref 1edb67cb282c` | exit 0, no failed check |

## Go/Python parity (AC01)

`tests/parity.py` clones the real repository twice at 1edb67c, runs the same scenario with `scripts/tasks.py` and with `cmd/axiom` (commits with fixed identity and dates, hence identical SHAs) and after each step compares the outcome (success/refusal) and the normalized `tasks.json` (claim_id and timestamps excluded). The "probe" steps run on throwaway copies. Exit codes differ by contract: the bootstrap uses 1 for refusals and 3 for conflicts, Go uses 2/3/4/5 (docs/CLI-CONTRACTS.md); the comparison is on the outcome.

| # | Step | Python exit | Go exit | Result |
|---|---|---|---|---|
| 1 | claim not ready (M2) | 1 | 3 | same outcome and state |
| 2 | claim stale revision | 3 | 3 | same outcome and state |
| 3 | claim --worktree (probe) | 0 | 2 | known deviation — Go refuses --worktree (unverifiable, AXI-007 F3); Python records it |
| 4 | task branch | - | - | same outcome and state |
| 5 | claim | 0 | 0 | same outcome and state |
| 6 | double claim | 1 | 3 | same outcome and state |
| 7 | release stale claim | 3 | 3 | same outcome and state |
| 8 | block missing claim | 3 | 2 | same outcome and state |
| 9 | work v1 | - | - | same outcome and state |
| 10 | submit missing criterion | 1 | 5 | same outcome and state |
| 11 | submit uncommitted artifact | 1 | 5 | same outcome and state |
| 12 | submit duplicate evidence (probe) | 0 | 2 | known deviation — Go refuses two results for one criterion (AXI-008 F2); Python accepts them |
| 13 | submit | 0 | 0 | same outcome and state |
| 14 | review by owner | 1 | 5 | same outcome and state |
| 15 | review wrong head | 1 | 5 | same outcome and state |
| 16 | review block type for DEEP | 1 | 5 | same outcome and state |
| 17 | done before review | 1 | 4 | same outcome and state |
| 18 | review changes requested | 0 | 0 | same outcome and state |
| 19 | work v2 | - | - | same outcome and state |
| 20 | resubmit | 0 | 0 | same outcome and state |
| 21 | review approved at head | 0 | 0 | same outcome and state |
| 22 | done off integration branch | 1 | 4 | same outcome and state |
| 23 | integrate | - | - | same outcome and state |
| 24 | done integrated without head | 1 | 4 | same outcome and state |
| 25 | done | 0 | 0 | same outcome and state |
| 26 | done twice | 1 | 3 | same outcome and state |
| 27 | reopen keeps history | 0 | 0 | same outcome and state |
| 28 | claim again | 0 | 0 | same outcome and state |
| 29 | block default owner (probe) | 0 | 0 | known deviation — blocker owner defaults to 'coordinator' in Go, to the task owner in Python (L6) |
| 30 | block | 0 | 0 | known deviation — format only: without --continue-with Python writes continue_with null, Go omits the key (L11) |
| 31 | release blocked | 1 | 3 | known deviation — same refusal; state still carries the blocker of the previous step (L11 format) |
| 32 | unblock keeps history | 0 | 0 | same outcome and state |
| 33 | claim gate | 0 | 0 | same outcome and state |
| 34 | work gate | - | - | same outcome and state |
| 35 | submit gate | 0 | 0 | same outcome and state |
| 36 | review gate | 0 | 0 | same outcome and state |
| 37 | done gate | 0 | 0 | same outcome and state |

- python clone, final `tasks.py validate`: exit 0 — OK rev 91: 25 tasks, graph acyclic, requirements sha256 match, policy invariants hold
- go clone, final `tasks.py validate`: exit 0 — OK rev 91: 25 tasks, graph acyclic, requirements sha256 match, policy invariants hold
- AXI-024 previous_attempts after reopen/unblock: {'python': 2, 'go': 2}
- unexpected deviations: none

Explicit deviations (all intended or format-only):
- `claim --worktree`: Go rejects it (AXI-007 F3), the bootstrap records it.
- Duplicate evidence for one criterion: Go rejects it (AXI-008 F2), the bootstrap accepts it (open defect in the bootstrap).
- Default blocker owner: "coordinator" in Go, the task owner in the bootstrap (L6).
- `continue_with` absent: the bootstrap writes null, Go omits the key (L11); no data loss (the validation of both engines accepts both forms).
- Exit codes of refusals (distinct contract, see above).
- Other known differences not covered by the scenario: artifact verified on the committed blob in Go and on the working tree in the bootstrap (AXI-008 F1); `review.block` serialization "" vs null for FAST self-review (L11); `--claim` optional on claim/unblock/reopen only in the bootstrap (L3); Micro mode only in the bootstrap (D009).

## Trial migration (AC02)

`tests/migration_trial.py` works on a throwaway clone of the real state (never on the live checkout):

ref 1edb67cb282c: revision 77, 25 tasks

- PASS Go validate of the bootstrap state: exit 0
- PASS Go status reads the state: exit 0
- PASS Go claim AXI-024: exit 0 
- PASS Go release AXI-024: exit 0
- PASS top-level fields unchanged
- PASS revision advanced by exactly two writes: 79
- PASS every other task unchanged (status, history, evidence, reviews): 24 tasks compared
- PASS AXI-024 back to TODO with the attempt archived: [{"attempt": 1, "claim_id": "dbbb3731-ce7d-416d-9971-702bc5952ead", "status": "IN_PROGRESS", "head_sha": null, "review": null, "evidence": [], "reason": "migration trial", "at": "2026-12-08T19:01:55Z"
- PASS Go backup holds the exact state before its last write
- PASS bootstrap validate on the Go-written state: OK rev 79: 25 tasks, graph acyclic, requirements sha256 match, policy invariants hold
- PASS bootstrap still writes after Go (claim): claimed AXI-024 (ready) claim=2b3f01e7-ed18-4870-8bd0-5dad6d9c7074 base=1edb67cb282c (rev 80)
- PASS bootstrap release keeps both archived attempts: AXI-024 returned to TODO (rev 81)
- PASS original state restored from Git byte for byte
- PASS restored state validates with the bootstrap: OK rev 77: 25 tasks, graph acyclic, requirements sha256 match, policy invariants hold
- PASS restored state validates with Go: exit 0

failed checks: none

Reversibility: Go's `tasks.json.bak` backup contains exactly the state before the last write, and the original state is restored from Git byte for byte and stays valid for both engines. The restore lowers the revision: it must be done only with no other active writers (an agent with a higher revision would receive CONFLICT only if the CAS is respected).

Bootstrap available: no cutover performed. `scripts/tasks.py` and `scripts/verify.py` are unchanged in this task; AGENTS.md, the protocol and the template still point to the bootstrap as the operational tracker. The cutover to Go requires the owner's approval.

## Cutover preconditions (not part of this gate)

1. Owner's approval.
2. P2-A: Go `done` on duplicate evidence written by other writers → validation rule (M1-LIFECYCLE followups).
3. F4: `review --head` mandatory or one per task.
4. Format parity (L11) and automated CLI tests (L17).
5. Fix of F1/F2 in the bootstrap or a migration that rejects states with duplicate evidence.
6. Native Windows/macOS proof (AXI-024) before release.

## Limitations

- Linux x86_64 only; Windows/macOS deferred to AXI-024 (D008).
- The parity scenario covers a Macro path with a single DEEP chain and the gate; provisional dependencies in the same block and transitive invalidation are covered by the Go tests (`TestTransitiveReworkAndDependencies`), not by the cross comparison.
- `verify.py` includes neither the Go checks nor the scripts in `tests/`: they must be run separately (commands above).
