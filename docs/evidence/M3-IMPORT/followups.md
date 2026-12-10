# M3-IMPORT — AXI-014 findings and attempts

## Round 1 (deep-reviewer-m3-import-1, 578b164): CHANGES_REQUESTED

- Blocking P2s F1 and F2.
- P2s F3, F4, F5.
- Various P3s.

All fixed at 1bd08e2, except the P3s recorded as follow-ups in docs/evidence/AXI-014/import-evidence.md.

## Round 2 (deep-reviewer-m3-import-2, 1bd08e2): CHANGES_REQUESTED

F1–F5 are resolved.

- **N1 — P2 blocking, introduced by the round 1 fix.**
  - Problem: `cmd/axiom/main.go` (`cmdImport`) reads `--expect-revision` only with `--apply`. In dry-run the flag is ignored, even if non-numeric. docs/CLI-CONTRACTS.md and the evidence instead state that a non-current `--expect-revision` is rejected in dry-run too. The library (`ImportPlan`) does it, the command does not.
  - Data risk: none, because `--apply` rechecks under CAS.
  - Fix ready, not applied: read `--expect-revision` whenever it is present (exit 2 if non-numeric), pass it in dry-run too, and add a CLI check in the trial.
- N2 — P3: the envelope revision check in the trial runs only on the collision path, where `revision == current_revision`, so it does not distinguish the two cases. It should be done on a dry-run without collisions.
- N3 — P3: four mutants survive the tests, even though the logic, verified by hand, holds:
  - `notPreserved` after a successful strict decode;
  - `checkText` in the plan path;
  - the recheck of `planChecks` under the lock;
  - a tolerance extended to every error before the write.
- N4 — P3:
  - `GAT-0001` is accepted (3 digits plus suffix `1`), with `number()` and `TaskRefs` inconsistent;
  - a milestone declared without tasks is written with `task_count` 0;
  - in a `memento-v2` conflict, `current_revision` stays 0 even if `tasks.json` exists.

## Result

The task is BLOCKED under rule D007 (Autonomy section): the fix introduced a new blocking finding, so there is no concrete progress. The blocking findings went down from 2 to 1, but the rule applies anyway.

Unblocking requires the owner's decision: continue the repairs with a round 3 (apply the N1 fix and the cheap P3s N2 and N4, then a new DEEP review), or some other direction. The branch `axiom/m3-import` (1bd08e2 and later) is not integrated.

## Round 3 (authorized by the owner, 2026-12-09)

- N1 fixed.
- The concurrency risk between `init --apply` and `import --apply` was verified as real and treated as blocking at the owner's request; it is fixed with exclusive creation. Details are in docs/evidence/AXI-014/import-evidence.md, section Round 3.
- Remaining P3 follow-ups: N3, N4, the round 1 P3s and the windows on `init`'s `update` steps (I4, without loss thanks to the backup).

## Round 3 (deep-reviewer-m3-import-3, 6cc9a94): APPROVED

No blocking P0, P1 or P2. P3 follow-ups (D007):
- **R3-1:** store-side exclusivity has no deterministic test. The `store.Create` mutant with rename survives, because the window is microseconds. A test is needed that creates `tasks.json` between the check and the publication.
- **R3-2:** `PublishNew` returns an error if removing the temporary file fails after a successful link, which is plausible on Windows with antivirus. No data loss, but a wrongly reported result (import "not applied", `init` journal "rolled-back"). A failed removal should be treated as success.
- **R3-3:** `init`'s rollback removes a created file without checking that it is still its own (scenario: a concurrent plan import after the link). Preexisting and very unlikely problem. The hash should be compared before removing.
- **R3-4:** on filesystems without hard links (FAT, exFAT, some SMB/FUSE) `init --apply` and the migration now fail explicitly. It is a usability regression, not data loss; it is documented.
- **R3-5:**
  - the help of `--expect-revision` needs updating;
  - `--expect-revision ""` is treated as absent;
  - import-evidence.md cites the stores as "already validated in AXI-024", but the `os.Link` path was not validated natively.
- **R3-6:** the extended `TaskRefs` regex makes `SHA-256`, `ISO-8601` and similar appear among the brief's mentions.
- **I4:** "without loss" is a slightly excessive claim. A write between the read for the backup and the rename of an `update` step is lost; the window is microseconds and concerns only the managed documents.
