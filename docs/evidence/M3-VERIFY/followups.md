# M3-VERIFY — follow-ups

- **AXI-015 F4 (P3):** `--approve` approves whatever is on disk at that moment. `--approve --fingerprint <fp>` is needed, as for the approval of micro plans.
- **AXI-015 F2 (P2 non-blocking, debt):** approvals bound to a per-user secret, or stored outside the repository. Today the boundary is documented: a git dir not created locally is not trusted.
- **AXI-015 F8 (P3):** on Windows a Job Object instead of `taskkill /T`. On POSIX the case of descendants calling `setsid` remains.
- **AXI-016 (P3):**
  - the evidence check also accepts symlinks as `blob` and wrongly rejects non-normalized recorded paths (`d/../x.md`): the gate's `ls-tree -z` logic should be reused;
  - the manifest check follows symlinks;
  - the doctor envelope has `revision` 0;
  - in a partial clone `cat-file --batch-check` can download missing objects.

## AXI-015 — round 2 (standard-reviewer-m3-verify-3, 6750756): CHANGES_REQUESTED → BLOCKED per D007

F1 resolved in all scenarios: SIGTERM, SIGINT to the group, 34 signals with random delays; no orphan processes.

**N1 — P2 blocking, introduced by the F1 fix.**
- In `internal/verify/verify.go` (`Run`), `pr.Status = StatusPass` is set before the command loop.
- An interruption arriving after the `execute` check and before the loop's next check exits the loop with `break`. The commands never started are discarded without being counted anywhere.
- Result: profile `PASS` and exit 0, even with 0 results if the interruption falls between the `switch` and the loop.
- Reproduced 2 times out of 400 with real SIGTERMs (17 and 21 commands run out of 40) and deterministically with a context that cancels at call N.
- Violates AC01 ("NOT_RUN distinct from PASS") and the contract.
- **Fix (round 3, applied at ebb9719):** after the loop, if `len(pr.Results) < len(p.Commands)`:
  - profile not `PASS`, with the reason "interrupted: N commands not started";
  - commands not started counted so that `ExitCode` is not 0;
  - regression test with a context that cancels at call N, for both windows.

**N2 — P3:** `TestInterruptKillsTheTreeAndStopsTheRun` cancels the context as soon as the pid file exists. If the file is still empty, `Atoi` returns 0 and `alive(0)` is true, so the test can fail intermittently. It should wait for non-empty content, as the CLI test already does.

**Result:** AXI-015 BLOCKED under rule D007 ("the fix introduces a new blocking finding"). The provisional dependent AXI-016 is blocked first, as the protocol requires. Its review round 2 was in progress at the time of the block.

Unblocking requires the owner's decision on round 3 of AXI-015: fix of N1 and N2, then a new review. AXI-016 is reassessed afterwards. The branch `axiom/m3-verify` is not integrated.

## AXI-016 — round 2 (standard-reviewer-m3-verify-4, 037b776): CHANGES_REQUESTED

The result arrived after the block, so it is not recorded in the tracker: it must be recorded on resumption.

- F1 and F2 are fixed. The mutations (old `git branch --no-merged`; handoff exit 1 on an invalid tracker) are detected by the tests.
- The cumulative change stays read-only and contains no new defects in the code.

**E1 — P2 blocking, on the truthfulness of the evidence.**
- `docs/evidence/AXI-016/doctor-evidence.md` says the command results "are in the submit commit". This is false: the submit commits (3ba9fea, 5ec93b3) contain only `tasks.json` and a title.
- The same sentence appears in `docs/evidence/AXI-015/verify-evidence.md`.
- The real results of the suites (all green at every head, run by the coordinator and the reviewers) are not recorded in the evidence files.
- Fix to be made on resumption, for both tasks: replace the sentence with a table of commands and exit codes at the submitted head, as in the AXI-014 evidence.

**P3:**
- in the contract, "unreadable (JSON or schema)" should be written as "structure/`schema_version`", so as not to confuse it with the `schema.*` validation codes (which give exit 0);
- the `head_sha` of evidence has no format check: a hand-written `HEAD` is resolved to the current HEAD.

## Round 3 (block-reviewer-m3-verify-5, 57475b1): APPROVED for AXI-015 and AXI-016

N1 and E1 are resolved. N1 is covered in all windows and the mutations are detected. The test with real signals (1100 runs) gave no exit 0 and no PASS for incomplete runs.

P3 follow-ups:
- docs/CLI-CONTRACTS.md, verify Report section: `summary` should be described including `not_started`.
- "An interrupted run never gives exit 0" is too strong. A signal arriving after the last check gives exit 0 with a complete and truthful report. Correct wording: "a run with commands not executed never gives exit 0".
- An interruption before a profile gives exit 3, like an unapproved profile. To distinguish them, read the reason "interrupted before start".
- N2: possible intermittent test, still open (it did not fail in 30 repetitions).
