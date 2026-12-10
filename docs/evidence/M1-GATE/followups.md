# M1-GATE — follow-ups (D007)

DEEP review of gate AXI-009: deep-gate-reviewer-m1-1 (fresh context), APPROVED at ff53d8e.

| # | Finding | Priority | Action |
|---|---|---|---|
| G1 | AXI-005 is DONE with two results for AXI-005-AC02 at the same head d0329b0: FAIL (b071689) and PASS added by the owner in ca1ad29 (D008, Windows deferral to AXI-024); the closing review summary still says "AC02 OPEN". The audit line in gate-evidence presents it as clean. If P2-A is resolved by rejecting duplicate `acceptance_id`s, Go would reject the live state | P2 non-blocking (closure authorized by the owner) | Before the cutover: explicit rule for historical records (e.g. exemption of tasks DONE before the rule, or an owner-approved annotation). Never rewrite the history by hand. Integrates P2-A and precondition 5 of gate-evidence |
| G2 | `tests/parity.py`: `KNOWN` accepts any difference at a named step | P3 | Assert the specific expected difference |
| G3 | `tests/parity.py`: claim_id and timestamp values masked; a missed renewal of the claim or of `updated_at` would pass | P3 | Structural comparison (archived claim = previous live claim) |
| G4 | `tests/parity.py` builds Go from the working tree, not from `--ref` | P3 | Build from a worktree at `--ref` |
| G5 | `tests/migration_trial.py` checks only status and previous_attempts on AXI-024 | P3 | Field-by-field comparison |
| G6 | Incomplete list of deviations: Go rejects unknown JSON keys and legacy DONE records without execution_mode (R17, documented in AXI-004 and COMPATIBILITY-MATRIX), sorts the `review_policy` keys; read commands (status/ready/brief) not compared by the harness (they agree on the real state in the reviewer's check) | P3 | Add to the list and to the harness |
| G7 | Follow-ups addressed to AXI-009 without a result: F6 (`GIT_CONFIG_*`, M1-CORE), L10 (optional CAS in `store.Write`); F4, L3, L6, L17 remain debt for the cutover | P3 | Reassigned to the cutover preconditions |
| G8 | docs/evidence/M1-CORE/followups.md, section "M1-CORE block status", outdated (AXI-005/006 shown OPEN, now DONE) | P3 | Update at the next change to the file |
| G9 | Parity and migration not run by `verify.py` | P3 | With L17 |

The reviewer's replay also covers the fixture case `docs/evidence/AXI-001/fixtures/review-invalidation-case.md` (provisional claim, CHANGES_REQUESTED, resubmit): identical result and state in both engines.
