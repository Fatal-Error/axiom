# Commands that depend on the approval of a Micro plan (D021, rule 3)

Every command that accepts `--micro` (`microCommands` in `cmd/axiom/main.go`), and those of Macro that read the Micro work. "Worth nothing": next to a list of people, without the record of who approved. Tests in `cmd/axiom/approval_test.go` unless named.

| Command | Approval worth nothing | Plan changed | Test |
|---|---|---|---|
| `claim`, `submit`, `review`, `done`, `reopen` | refused, `approval.missing` | refused, `baseline.fingerprint_mismatch` | `TestMicroApprovalWithoutItsRecordIsWorthNothing`; `TestMicroPlanChangeNeedsNewApproval` (`micro_test.go`) |
| `release`, `block`, `unblock` | pass, and approve nothing | pass | the same; `TestWhoWorksOnAMicroPlanCanApproveItAgain` (`micro_test.go`); refused with a hint on an invalid edit: `TestMicroInvalidEditSaysHowToGoOn` |
| `skills lock --apply` | passes, and approves nothing | passes | the same first test; `TestWhoWorksOnAMicroPlanCanApproveItAgain` |
| `approve` | a person of every list that counts | the same | the first test; `TestMicroApproverIsInEveryListThatCounts`, `TestMicroApprovalFollowsTheWorkBranch`, `TestMicroInAProjectOfASubdirectory`; `TestOnlyAuthorizedPeopleDecide` (`internal/lifecycle/people_test.go`) |
| `new` | does not read approvals; starts a draft without a record | the same | `TestMicroResetGuardsAndStaleAgents` (`micro_test.go`) |
| `validate` | invalid, `approved: false` | invalid | the first test |
| `status`, `ready`, `brief`, and `status` of Macro | a draft, no task offered, a warning | as before | the first test |
| `skills resolve` | neutral: prints the instructions | neutral | the first test |

Lite (`scripts/tasks.py --micro`): only `approve` looks at who decides, and refuses next to a list or runs: `test_who_decides_*`, `test_a_legitimate_backlog_*`, `test_names_outside_ascii_*` (`scripts/test_tasks.py`). Its other commands do not know the record (declared limit).

Released 0.2.2: `TestE2EMicroApprovedBy022` (`e2e/skills_test.go`).

The other commands (`run`, `retrospective`, `verify`, `handoff`, `doctor`, `measure`, `init`, `import`) refuse `--micro` or do not read the approval of the Micro work.
