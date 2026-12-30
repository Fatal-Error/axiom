# MT-001 review — APPROVED at round 1

Reviewer `reviewer-approval-1` (fresh context), DEEP, `ba9b133..079eb68`. Summary of the report by the coordinator; findings in `findings-mt001-round1.json`.

All criteria met. Checks by the reviewer: 120 random projects of up to 45 steps mixing 0.2.2 and this version, six forms of the two lists, locks, changed requests, done and reopened tasks: no work on a plan that a listed person had not approved, always a way out. About 60 commands compared in three kinds of project without a list: the only difference from before is the hint of J4. 38 mutations, 34 killed. All the checks of the project and 7 end-to-end tests, exit 0.

AC04: the table and the code are in one commit, so Git does not prove that the table came first. Next time the table gets its own commit before the code.

## Follow-ups (D007: approved code is not changed)

- **M1, P3**: where a list counts, refuse `approve` when the work's branch does not resolve, and treat a failure of `git show` other than "path not there" as an unreadable list. Same cause as L2 of MT-002. It needs an edit of the list by hand, a declared limit.
- **M2, P3**: a read error counts as an unreadable list; do not require the text `execution_policy`.
- **M3, P3**: tests for four surviving mutations.
- **M4, P3**: no warning for a completed work, or say `new`; correct the contract.
- **M5, P3, older**: resolve the joined path too, in `internal/store/lock.go`.

Not checked: native Windows and macOS, interrupted writes, an older Lite approving a changed plan (declared limit).
