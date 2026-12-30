# M7-GATE review, round 4 — APPROVED

Reviewer `reviewer-gate-4` (fresh context, compiled `review-go` 1.0.0), DEEP. Range `f3219e2..d061171`, corrections `54636c7..d061171`, milestone audited from `329a120`. Summary of the report by the coordinator; findings also in `findings-round4.json`.

I1-I6 resolved, G1-G7 and H1-H4 not back. AC01, AC02 and AC03 (interim part) met. No blocking finding.

## Follow-ups (D007: approved code is not changed)

- **J1, P2, not blocking, older** (`docs/SKILLS-GUIDE.md` section 11, `docs/CLI-CONTRACTS.md`): with a list `["ada"]`, `axiom` 0.2.2 `--micro approve --by agent` exits 0 and this version accepts the plan. The guide says 0.2.2 cannot read such a tracker: true for Macro only. `.axiom/tasks.json` is not in Git, so a Micro approval leaves no trace there. A plan with a skill lock is protected. A released binary cannot be corrected. Fix: say both limits; optionally record in the Micro state who approved and require it when a list exists.
- **J2, P3** (`scripts/tasks.py`, `macro_people`): `git show` is decoded with the code page of the system; fix: bytes, then UTF-8 with replacement. The text match also refuses a Lite backlog whose project is named `process`. It fails closed.
- **J3, P3** (`internal/lifecycle/micro.go`, `macroTracker`): an older commit with its own list wins over the one of the work's branch; only names the owner once listed can pass. Fix: require the name in both lists, or correct the contract.
- **J4, P3** (`internal/store/save.go`), as in 0.2.2: an edit that makes a live task invalid stops also `release`, `block` and `approve`. Way out: undo the edit, release, edit again. Fix: say it in the error.
- **J5, P3** (`cmd/axiom/micro_test.go`, `scripts/test_tasks.py`): add `reopen` to the refusals on a changed plan, and a project in a subdirectory.

## Rehearsal of the closure

On a copy, with the binary of the head: `done`, draft, commit that adds "owner" to `authorized_people`, retrospective recorded and chosen by "owner" with identity `declared`, `coordinator` and similar names refused, lock `e85db1209721` still valid, Lite checks 2/2.

Run by the reviewer, exit 0: gofmt, go vet (three systems), `go test -race -count=1 ./...`, `verify.py`, `test_guides.py`, `test_dist.py`, `test_init_gate.py`, distribution with the same six hashes, e2e (six tests, none skipped). 14 mutations: 11 killed, 3 survived (J5). Not checked: native Windows and macOS, PowerShell, interrupted writes, a real voting team, whether declared names, tokens and approvals are true.
