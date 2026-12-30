# Micro request

Owner, 2026-12-30: "sì, prepara il piano Micro per i rilievi del gate", answering: "Do you want me to prepare the Micro plan for the five findings of the gate, to be approved before I touch the code?"

Source: J1-J5 of `docs/evidence/M7-GATE/review-round4.md`. Work branch `fix/m7-gate-followups`, from local `main`.

Out of scope: verified identity (`docs/evidence/M7-GATE/verified-identity.md`), the other follow-ups of M7, any change to skills, workflow contracts or `authorized_people`, push, release, M4, M5, Gatling cutover. The version stays 0.3.0, not published.

The rules of D021 apply. Approving this plan also authorizes the further review rounds of each block as rule 4 says: at most 6 rounds for a block, and the work stops if a resolved finding returns, a correction brings a new blocking defect or a choice of the owner is needed. After the gate the branch is merged into local `main` by fast-forward.

<a id="mt-001"></a>
## MT-001 — Who approved a Micro plan (J1, J3, J4, J5)

Before the code: a table of who approves, with which version, on which state, and what is then allowed. A fresh agent tries to break it, and its cases become tests (D021, rule 1).

- **J1.** Next to a backlog with `authorized_people`, `--micro approve` records in `.axiom/tasks.json` who approved, when, the fingerprint and `identity: "declared"`. There, a plan without that record, or whose record has another fingerprint, is not approved: every write is refused as after a change of the plan, except `release`, `block` and `unblock`, until an authorized person approves. So the approval written by Axiom 0.2.2, or by another tool that does not check who decides, is worth nothing. A plan approved before the list existed needs one new approval.
- Without a list nothing changes: no record is written, and the state stays readable by 0.2.2.
- **J3.** When both the `tasks.json` checked out and the one committed on the work's branch have a list, the name must be in both.
- **J4.** When an edit makes a live task invalid, the refusal of `release`, `block`, `unblock` and `approve` says how to go on: undo the edit, give the task back, edit again. What is refused does not change.
- **J5.** `reopen` is among the writes refused on a changed plan, and a project in a subdirectory of the repository is tested.
- `docs/CLI-CONTRACTS.md`, `docs/SKILLS-GUIDE.md` and `docs/OPERATING-GUIDE.md` say what 0.2.2 can and cannot read, and that `.axiom/` is not in Git: a Micro approval leaves its trace only there.

Limit that stays (D019): who edits `.axiom/tasks.json` by hand, or signs with a listed name, is not detected.

<a id="mt-002"></a>
## MT-002 — The Lite tracker reads the committed backlog as UTF-8 (J2, J5)

- The `tasks.json` committed on the work's branch is read as bytes and decoded as UTF-8, whatever the code page of the system: a legitimate Lite project with accents or typographic quotes approves its Micro plan.
- A project that is only named `process`, or has that word in a text, is not refused. A backlog with the key `authorized_people` or `process` still is, also when the file is damaged, missing or of an older commit.
- A project in a subdirectory of the repository is tested.

<a id="mt-003"></a>
## MT-003 — Gate: the result against the request

- J1-J5 reproduced before and after, with the 0.2.2 binary built from its tag for J1.
- The whole product: distribution of the six targets, end-to-end tests with the installed binary, every check of the project.
- Every command that depends on the approval of a Micro plan is listed and tested (D021, rule 3).
- Independent DEEP review with attacks.
