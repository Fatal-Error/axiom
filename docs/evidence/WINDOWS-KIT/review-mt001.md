# MT-001 — reviews (independent, fresh context, STANDARD)

| Round | Head | Result | Findings |
|---|---|---|---|
| 1 | `4df274f` | CHANGES_REQUESTED | F1 P1: false failures where Go is not on PATH. F2 P2: a user name with an accent reaches the results. F3-F7 P3 |
| 2 | `57b527a` | CHANGES_REQUESTED | F1-F4, F6, F7 resolved. F8 P2, new, brought by the correction of F3: without identity Git fails where the host name has no domain. F3, F5 P3 remainders |
| 3 | `84fdda7` | APPROVED | F8, F3, F5 resolved. F9, F10 P3, corrected in MT-003 |

After round 2 the work stopped, as rule 4 of D021 says when a correction brings a new blocking defect. The owner authorized the third round and the following ones, within the same limits.

Details of the findings: `findings-mt001-round*.json`. Not verified by the reviewer: anything on native Windows, by lack of a machine.
