# M2-INIT — follow-ups from the DEEP review (round 1)

Non-blocking (D007 P3); to be evaluated before the cutover or in AXI-012/AXI-024.

- I1 — Silent discovery depth limit (`detect.go`, MaxDepth=4): report the cut-off directories.
- I2 — Monorepo flag with only `compose.yaml` in a subdirectory; repository without commits: the current branch becomes the integration branch without ambiguity (documented).
- I3 — The config `tracker` field is ignored by init (fixed `tasks.json`); a foreign `tasks.json` is kept as keep-project without a warning.
- I4 — Plan/apply window: a `create` does not recheck that the target is still absent; no lock against two concurrent `--apply` (only concurrent local processes).
- I5 — A comment added to `.axiom/config.toml` makes it keep-customized with a proposal on every run (noise, no loss).
- I6 — No automated test for recovery after a crash (`in-progress` journal) or for `rollback-failed`; manual procedure documented.

## Round 2 (APPROVED)

- I7 — If `ensureBackupDir` or the first journal save fail, empty directories and `.axiom/backup/.gitignore` are left behind (Axiom's area, no project file written).
- I8 — `templates.Render` builds the pairs in map order: today it is deterministic because no key is a prefix of another; sort the keys if more are added.
- Review incident: the round 2 reviewer mistakenly ran `axiom init --apply` in the root of the Axiom repository (failed cd in a script). Only `create` operations (proposals, `docs/TASKS.md`, `docs/evidence/README.md`, config, manifest, backup); no existing file modified. Files moved to the scratchpad, state verified by the coordinator with `git status --short --ignored` identical to the initial one. Useful result: on a real repository the preexisting files stayed intact with separate proposals.
