# MT-003 review, gate of the Micro work — APPROVED at round 1

Reviewer `reviewer-final-1` (fresh context), DEEP, `ba9b133..277d0cc`. Summary of the report by the coordinator; findings in `findings-mt003-round1.json`.

All criteria met. J1-J5 reproduced before and after with an own build and an own driver; same six hashes of the distribution; 7 end-to-end tests with the installed binary, none skipped; all the checks of the project, exit 0; `commands.md` compared with the code; 25 mutations, 24 killed (N2). 340 random projects of up to 60 steps mixing this version, 0.2.2 and two Lite trackers, and a real retrospective open next to a Micro approval: no work on a plan that the listed person had not approved, always a way out. Nothing out of scope was touched, nothing personal in the range.

## Follow-ups (D007: approved code is not changed)

- **N1, P3**: compute `state` in `validate` as `status` does.
- **N2, P3**: one assertion after the second `new`; `skills lock` without `--apply` in the table.
- **N3, P3**: one sentence in CLI-CONTRACTS and SKILLS-GUIDE: who wants to keep a Micro approval copies it before the next `new`. For this work: `request.md`, `events.jsonl` and `evidence-mt00*.md` in this folder.

Not checked: native Windows and macOS, PowerShell, interrupted writes, Go and Lite writing at the same moment, a team vote next to a Micro plan.
