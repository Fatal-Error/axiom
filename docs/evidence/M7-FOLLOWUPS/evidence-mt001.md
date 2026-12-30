# MT-001 evidence — head 079eb68e0b496dac4750fbfd1c44c6f153a6b103 (code in 280b85c)

Linux, Go of the project toolchain. The working binary was used only on throwaway projects: this work goes on with the binary that approved it.

| Criterion | Result | How |
|---|---|---|
| AC01 | PASS | `TestMicroApprovalWithoutItsRecordIsWorthNothing`: 6 forms of approval, plan unchanged and changed, 5 states of the task; claim, submit, review, done, reopen refused, release/block/unblock pass, then the approval of a listed person opens the work. `TestE2EMicroApprovedBy022` with the real 0.2.2 |
| AC02 | PASS | `TestMicroApprovalWithoutAList`; the second half of `TestE2EMicroApprovedBy022` (0.2.2 claims on a plan approved by this version); every test that existed passes unchanged |
| AC03 | PASS | `TestMicroApproverIsInEveryListThatCounts` (24 cases), `TestMicroApprovalFollowsTheWorkBranch`, `TestMicroInAProjectOfASubdirectory`, `TestMicroInvalidEditSaysHowToGoOn` |
| AC04 | PASS | `docs/evidence/M7-FOLLOWUPS/approval-table.md`, attacked before the code by a fresh agent: 13 cases, in its last section; CLI-CONTRACTS, SKILLS-GUIDE, OPERATING-GUIDE |

J5: `reopen` and the other four writes in `TestMicroPlanChangeNeedsNewApproval`.

Beyond the letter of the specification, all needed by a criterion: a list that is there but unreadable counts (found on the table); `status` and `ready` do not offer the tasks of an approval worth nothing; a project in a subdirectory was refused with a relative `--root` (`internal/store/lock.go`), now it is not.

Checks, exit 0: gofmt, go vet for linux, windows and darwin, `go test -race ./...`, selftest of Lite, test_guides, test_dist, test_init_gate, end-to-end 7 pass and 0 skip with the binary built from this code, 0.2.2 and a clone of an existing project.

Mutations: 35 on the new code. 33 killed; two survived and showed superfluous code, removed. NOT_RUN: native Windows and macOS.
