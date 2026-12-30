# MT-003 evidence — head 277d0cc813f989c4a829a47f5f1c134b510327ff

Linux amd64. Binary installed with `install.sh` from the distribution 0.3.0 built from the code of this head (the last commit changes documents only); distribution built twice with the same six hashes. "Before" is the code of `ba9b133`; 0.2.2 is the released binary.

| Criterion | Result | How |
|---|---|---|
| AC01 | PASS | Output below. J5 also by mutations: the path without `./` in Go and Lite, and `reopen` that passes on a changed plan, now fail the tests |
| AC02 | PASS | End-to-end: 7 pass, 0 skip, with the installed binary, 0.2.2 and a clone of an existing project. gofmt, go vet for three systems, `go test -race ./...`, selftest of Lite (33 tests), test_guides, test_dist, test_init_gate: exit 0 |
| AC03 | PASS for the list, `docs/evidence/M7-FOLLOWUPS/commands.md`; the independent review follows this submission |

NOT_RUN: native Windows and macOS.

## J1-J5 before and after

```
J1  0.2.2 approves for an agent                                                exit 0  
J1  before: claim on that approval                                             exit 0  
J3  before: bob, listed only in another commit, approves                       exit 0  
J4  before: release after an invalid edit: exit 1, says how to go on: False
J5  before: reopen on a changed plan                                           exit 1  ERROR: invalid state before write: 1 validation error(s): [baseline.fingerprint_mismatch] Micro request or plan changed since approval (new fin
J5  before: project in app/, `approve --root app`                              exit 4  ERROR: writers require the primary checkout (git-dir /dev/shm/axiom-t/tmp2ee3osrx/.git != common-dir .git; worktrees are not writers)
J1  0.2.2 approves for an agent                                                exit 0  
J1  after: claim on that approval                                              exit 1  ERROR: invalid state before write: 1 validation error(s): [approval.missing] the approval of this Micro plan does not say which of the people i
J3  after: bob, listed only in another commit, approves                        exit 5  ERROR: only a person approves a plan, and bob is not in authorized_people of tasks.json committed on main (the owner adds a name there in an ex
J4  after: release after an invalid edit: exit 1, says how to go on: True
J5  after: reopen on a changed plan                                            exit 1  ERROR: invalid state before write: 1 validation error(s): [baseline.fingerprint_mismatch] Micro request or plan changed since approval (new fin
J5  after: project in app/, `approve --root app`                               exit 0  
J2  before: Lite approves in a legitimate project (accents, ASCII locale)      exit 1  Traceback (most recent call last): File "/dev/shm/axiom-t/fgate.MsyD/lite_before.py", line 931, in <module> sys.exit(main()) ^^^^^^ File "/dev/
J2  before: Lite approves in a legitimate project (named process)              exit 1  ERROR the Macro backlog says who decides, which only the `axiom` CLI enforces: approve with `axiom --micro approve`
J2  before: Lite next to a list                                                exit 1  ERROR the Macro backlog says who decides, which only the `axiom` CLI enforces: approve with `axiom --micro approve`
J2  after: Lite approves in a legitimate project (accents, ASCII locale)       exit 0  
J2  after: Lite approves in a legitimate project (named process)               exit 0  
J2  after: Lite next to a list                                                 exit 1  ERROR the Macro backlog says who decides, which only the `axiom` CLI enforces: approve with `axiom --micro approve`
```

## Distribution

```
cf5845454143b01ee885136289a436d8dcfff119847215fe10a6079ac1c4c696  linux-amd64/axiom
dafedb1c0c35e4f51c9f49c42473851d02459ce72c03ceb11747dc4455fed907  linux-arm64/axiom
1209caf6b88bf418f40fa1eb13b0946b06a30c8fb834d55c27e12941f828fee3  darwin-amd64/axiom
b70b0d1f64da2cffefd87cf01d588396f36f049af89199d5a978026ca81868e2  darwin-arm64/axiom
9cd3face9b8444bbad9203af7aa63ac7e8ffc4f8c3b80bef5f84f39810ee02ff  windows-amd64/axiom.exe
ffde333a527dd4603ada8527be45ec46aa20b92853b9273f07a93ff0bcbc8eef  windows-arm64/axiom.exe
```
