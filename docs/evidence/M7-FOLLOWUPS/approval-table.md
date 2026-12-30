# MT-001 — Who approves a Micro plan: actors, states, actions

Written before the code and attacked by a fresh agent (D021, rule 1): its cases are in the last section, and the rows below already include them. "This version" is the code of MT-001.

## Definitions

- **Lists.** `authorized_people` of the Macro `tasks.json`, read in two places: the file checked out (F) and the one committed on the work's branch (C). Each place is: *without a list* (no file, a file of something else, a backlog without the field); *readable*; or *unreadable* (it looks like a backlog and has the key, but it is damaged, of a wrong type or null). An unreadable F gives way to the list in C, if there is one; otherwise an unreadable list counts and has no names. **Listed project**: at least one list counts, also an empty one. Otherwise **unlisted project** (Micro only, made before 0.3.0, or no backlog).
- **Name allowed**: in every list that counts (J3). Never who works here: agents of `process`, coordinator, owners of unfinished tasks, Macro or Micro.
- **Record**: `approval` in `.axiom/tasks.json`: `{by, at, fingerprint, identity: "declared"}`. Written by `--micro approve` of this version in a listed project only. Axiom 0.2.2 refuses to read a state that has it.
- **Signed plan**: `authorized_milestones` not empty, plan unchanged since the approval, record complete and with the fingerprint approved (`requirements_sha256`). An incomplete record, or one with another `identity`, counts as missing. In an unlisted project the record is not asked for.

## Who may approve (`--micro approve`)

| Actor | Unlisted project | Listed project |
|---|---|---|
| A name that is allowed | accepted, no record; a record left there is removed | accepted, record written |
| A name in only one of two lists that count | — | refused, exit 5: the error names the list that lacks it |
| Anybody, when a list that counts is unreadable or empty | — | refused, exit 5: the error names the file |
| Anybody, for a plan not started, while a retrospective is open (D014) | refused, exit 5 | refused, exit 5 |
| An alias that nobody listed | accepted (as 0.2.2) | refused, exit 5 |
| Who works here, listed or not | refused, exit 5 | refused, exit 5 |
| Empty name | refused, exit 2 | refused, exit 2 |
| Axiom 0.2.2, older versions, older Lite, with any name | accepted | they write an approval without a matching record: this version treats the plan as not approved |

## What each state allows in this version

"Give back" is `release`, `block`, `unblock`. "Work" is `claim`, `submit`, `review`, `done`, `reopen`.

| State of the plan | Work | Give back | `skills lock --apply` | `approve` by an allowed name | `validate` |
|---|---|---|---|---|---|
| Draft | refused (not authorized) | nothing to give back | yes | yes | valid, `approved: false` |
| Unlisted project, approved, unchanged | yes | yes | yes | yes | valid, `approved: true` |
| Listed, signed | yes | yes | yes | yes | valid, `approved: true` |
| Listed, approved without a record (0.2.2, or before the list existed), or with an incomplete one | refused, error `approval.missing` | yes | yes | yes | invalid, `approved: false` |
| Listed, record with another fingerprint (another tool approved a changed plan) | refused, `approval.missing` | yes | yes | yes | invalid, `approved: false` |
| Plan changed after the approval, any project | refused, `baseline.fingerprint_mismatch` (as now) | yes | yes | yes | invalid, `approved: true` (as now) |
| Listed, without a valid record and changed | refused, both errors | yes | yes | yes | invalid, `approved: false` |
| Changed, then put back as it was | as before the change: it is the plan that was approved | yes | yes | yes | as before the change |
| Plan made invalid by an edit, with live tasks | refused | refused, and the error says: undo the edit, give the tasks back, edit again (J4) | refused | refused, same error | invalid |
| Record in the Macro backlog | every Macro write refused, `approval.invalid` | — | — | — | invalid |
| Completed work without a record, listed project | `reopen` refused | nothing to give back | yes | yes | invalid until it is approved, or until `new` |

"Give back" and `approve` also need the skills of the lock to be the approved ones, as now: otherwise `skills lock --apply` comes first.

Commands that only read: with an approval that is worth nothing, `status` (Macro and Micro) and `ready` show a draft, offer no task and say why on stderr. `brief` warns too; `brief` and `skills resolve` show the task and its instructions in every state, also of a draft. A changed plan reads as now.

`--micro new` does not read approvals: it replaces a completed work, or a cancelled one without claims, and the new draft has no record.

## Changes of the lists

| Change | Effect |
|---|---|
| A list appears after the approval | the plan needs one new approval |
| The list goes away from both places | the record is not asked for any more |
| The name that approved is taken off the list | the approval stays, as for the authorizations of the Macro backlog; to withdraw it: `--micro new --cancel` |
| `tasks.json` checked out is missing, damaged or without the list | C decides |
| An uncommitted edit of F adds a name | refused when C counts; accepted when C has no list: the same as an edit by hand (limit below) |

## Limits that stay (D019)

- Who edits `.axiom/tasks.json` by hand, or signs with a listed name, is not detected.
- Other tools keep their own rules. 0.2.2 works on a plan without a record, cannot read one with it, and can only wipe it, also with live claims (`new --cancel`). Lite of any version ignores the record. This version refuses to go on from an approval without its record; but an older Lite can approve a changed plan, close tasks, and approve the original plan again when it is put back: then the record of the original plan is valid again, and only `events.jsonl` tells.
- A work branch started before the list existed, with that checkout, is an unlisted project; so is a new folder without a `tasks.json`.
- Who works here and an open retrospective are read from F, or from C when F is missing or damaged.
- `.axiom/` is not in Git: the trace of a Micro approval is only there, in `tasks.json` and `events.jsonl`.
- During an open retrospective a plan with started tasks may be approved again (D014: running plans go on). A plan started by 0.2.2 looks the same: the person who approves decides.

## Cases of the independent check, before the code

Thirteen cases, most of them run with the binaries of the time. Four would have been blocking in a review:

1. An incomplete record refused also giving back: no way out. Now it counts as missing.
2. A list that is there but unreadable counted as no list, so anybody approved (conflict markers, byte order mark, wrong type, null). Now it counts, without names.
3. An approval without a record and a changed plan together, and an open retrospective, had no row.
4. `status` and `ready` called approved a plan that `validate` refused.

The others: a project in a subdirectory refused with a relative `--root` (corrected, `internal/store/lock.go`); limits of other tools, old branches and new folders written above (5-9, 11); errors that name the list (8, 10); the way out said for every invalid edit, not only of a live task (12); this work goes on with the binary that approved it (13).

Left out, as outside MT-001: recognizing the last case of the older Lite, and reading who works here and the retrospective from both places.
