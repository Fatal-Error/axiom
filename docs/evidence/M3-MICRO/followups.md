# M3-MICRO — Follow-ups (D007)

Independent DEEP review deepcheck-subagent: CHANGES_REQUESTED at 24ec19a (F1 P2 resolved), APPROVED at 9aacb57. Residual non-blocking findings, no change to the approved code:

- FM1 (P3 → P2, RESOLVED in 3e021df): revision repeatable across works when the previous `.axiom/tasks.json` is unreadable or deleted (`micro_new` restarts from `int(time.time())`); a stale agent with that revision could pass the CAS on review/done/claim (submit/block/release stay protected by `--claim`). Proposed fix: start from the maximum between the revision recoverable from `events.jsonl` + 1 and `time()`.
- FM2 (P3 → P2, RESOLVED in d4939a4): `except Exception` in `micro_new` includes OSError: a valid but unreadable work (permissions) is treated as unreadable and with `--cancel` is wiped without a revision and claim check. Proposed fix: catch only ValueError/TypeError/KeyError/AttributeError/SystemExit.
- FM3: Go core parity of Micro mode (`--micro`, approval fingerprint, `sha256` field of local evidence, gate rule) — outside the D009 perimeter.
- FM4: `events.jsonl` informational: append not atomic with respect to the save and follows planted symlinks.

## FM1/FM2 resolution — first real Micro work (2026-12-08)

Product owner request; governed in Micro mode (`.axiom/`, MT-001 FM2, MT-002 FM1, MT-003 DEEP gate), not in the Macro backlog; AXI-025 not reopened (product owner decision). Governing tracker (D009): stable 0af1397 for MT-001/MT-002, integrated 3e021df for the gate.

- Severity reassessment against AXI-025-AC01 (D007): FM2 → P2 blocking (with OSError, `new --cancel` wiped a work with live claims without CAS: reproduced on 0af1397, tasks and evidence destroyed); FM1 → P2 (non-monotonic revision across works on the `--cancel`/deleted tasks.json recovery path).
- FM2, d4939a4: `micro_read` (lstat + read_bytes) before interpreting the state; OSError or a non-regular file stop `new` even with `--cancel`; only malformed content stays recoverable with `--cancel`. Test `test_unreadable_live_work_is_never_reset`.
- FM1, 3e021df: new revision = max(highest revision in tasks.json or events.jsonl + 1, clock), computed before deleting files; read errors of events.jsonl and, with no revision in tasks.json, uninterpretable lines refuse `new`. Residual limit accepted by the product owner: `.axiom/` deleted entirely → clock only (Micro protocol, point 6). Test `test_revision_monotonic_when_previous_state_is_lost`.
- Checks: test_tasks.py 15/15, verify.py 2/2; the two new tests fail on tracker 0af1397. Independent STANDARD review (block MICRO-FM, fresh-context subagent): APPROVED at 3e021df.
- Residual P3 follow-ups from the review (non-blocking, approved code unchanged):
  - FM5 (P3): `new` deletes events.jsonl and rewrites it shortly after; a crash in that window, with a malformed tasks.json, loses the floor and repeating `new --cancel` restarts from the clock. Proposed fix: atomic rewrite of events.jsonl (temp + `os.replace`), together with FM4.
  - FM6 (P3): a symlinked or non-regular events.jsonl now refuses `new` (before, it was replaced); it must be removed by hand, the message says so.
- Gate MT-003: independent DEEP review (fresh-context subagent) APPROVED at e1fff86, integrated on main; Micro work completed 3/3. Gate P3s (non-blocking):
  - FM7 (P3): D009 does not govern stacked provisional claims (base_sha of MT-002 = head of MT-001 not yet reviewed); choice applied: stable tracker 0af1397 until review and integration. Clarify the text of D009.
  - FM8 (P3): `tasks.json` with pathologically nested JSON raises RecursionError (no longer recoverable with `--cancel`); fail-safe, no write; recovery: remove tasks.json by hand (the events.jsonl floor remains).
  - FM5 also reproduced at the gate.

## FM4/FM5 resolution — Micro work (2026-12-08)

Product owner request; governed in Micro mode (`.axiom/`, MT-001 FM4+FM5, MT-002 DEEP gate), not in the Macro backlog; AXI-025 stays DONE. Governing tracker (D009): stable 669b257 for MT-001, integrated 20ebc36 for the gate. Excluded from the perimeter with the product owner's acceptance: fsync and durability under power loss.

- Severity reassessment against AXI-025-AC01 (D007). After FM1, `events.jsonl` is the source of the revision floor when `tasks.json` is lost or malformed, so it is no longer informational.
  - FM5 → P2: a `new` interrupted between deleting and rewriting `events.jsonl`, with a malformed `tasks.json`, lost the floor; this contradicts "idempotent if interrupted" and "monotonic revision across works".
  - FM4 → P2: (a) the event written after `tasks.json` could lag one revision behind (same AC01 clause if `tasks.json` is then lost); (b) the append followed a planted symlink and wrote outside `.axiom/` (confinement, AXI-025-AC02).
- Joint fix, 20ebc36: `replace_file` (temp + `os.replace`) shared by `tasks.json` and `events.jsonl`; a non-regular `events.jsonl` refuses the write; the event is recorded after validation and before `tasks.json` (an event bounds the revisions, it does not prove the write: `tasks.json` is authoritative, line in the Micro protocol); `new` replaces `events.jsonl` instead of deleting it.
- Tests with an interruption before every filesystem mutation: `test_interrupted_reset_keeps_revisions_monotonic` (FM5), `test_events_never_lag_behind_tasks_json` and `test_events_symlink_is_never_written_through` (FM4). All three fail on tracker 669b257 and pass on 20ebc36; test_tasks.py 18/18, verify.py 2/2.
- Independent STANDARD review (block MICRO-EV, fresh-context subagent): APPROVED at 20ebc36. P3 follow-ups (non-blocking, approved code unchanged):
  - FM9 (P3): the docstring of `previous_revision` ("tasks.json bounds every event") is no longer exact: `events.jsonl` can be ahead; with an `events.jsonl` line tampered to N+1 and a valid `tasks.json` at N, `new` can reuse N+1, a revision never seen by any agent. Fix: reword the docstring.
  - FM10 (P3): an interruption before `tasks.json` leaves a "ghost" event and the retry repeats the same revision in `events.jsonl`; readability for the user, the code does not use it (documented in the protocol).
  - FM11 (P3): `events.jsonl` now always 0o644; non-UTF-8 bytes of tampered lines become U+FFFD on rewrite; on Windows a file held open can make the replacement fail (unhandled PermissionError, before `tasks.json`, consistent state). Windows not verified (AXI-024).
- Gate MT-002: independent DEEP review (fresh-context subagent) APPROVED at 4afbfec, integrated on main; Micro work completed 2/2. Gate P3s (non-blocking):
  - FM12 (P3): the original entries FM4 ("informational") and FM5 ("(P3)") above are not marked "P3 → P2, RESOLVED in 20ebc36" like FM1/FM2; the resolution is in this section.
  - FM13 (P3): `log_event` uses `micro_read`: an unreadable `events.jsonl` blocks every Micro write (fail-safe) with the message "`new` never resets what it cannot read" even for `claim`/`approve`; to be handled with FM6/FM11.
  - FM14 (P3, preexisting): a `.axiom/tasks.json` symlink to an external file is read as live state; the next write replaces the link inside `.axiom/` (write confinement respected, only the read follows the link).
  - FM15 (P3): AXI-025-AC02 cited for the confinement of `events.jsonl` by analogy (it concerns evidence); the P2 severity of FM4(b) holds anyway as security (D007).

## Operational autonomy — Micro work (2026-12-08)

Product owner request after the autonomy audit; governed in Micro mode (`.axiom/`, plan 31c41e6429ac: MT-001 engine 3d89ed4, MT-002 instructions and templates beda4ce, MT-003 DEEP gate), not in the Macro backlog (unchanged). Decision D010. Governing tracker (D009): stable 6d2f182 for MT-001/MT-002, integrated beda4ce for the gate.

- Independent STANDARD review (block MICRO-AUTONOMY, fresh-context subagent `reviewer-standard-1`): APPROVED at beda4ce, approval criteria and constraints met. P3 follow-ups (non-blocking, approved code unchanged):
  - FM16 (P3): "rules it introduces apply to tasks claimed after that" (DEVELOPMENT-PROTOCOL, D009) and "D009: applies to tasks claimed after integration" (D010) can be read as a general exemption for tasks claimed before, in contrast with the engine (no exemption) and the README. Temporary limit, not permanent. Reword: only the task that modifies the tracker stays on the tracker at its own base_sha until done; every other write uses the integrated tracker.
  - FM17 (P3): the fix progress criterion does not catch rounds that resolve one finding while introducing another blocking one. Add "and the open blocking findings decrease; a new blocking finding caused by the previous fix counts as no progress" (identical in protocol and template).
  - FM18 (P3): historical entries in PROGRESS ("not authorized in this session") and HANDOFF (self-hosting command without `--expect-revision`); they are dated logs, not operational instructions.
- Gate MT-003, first round: independent DEEP review (fresh-context subagent `reviewer-deep-gate-1`) CHANGES_REQUESTED at 6752ae6, two blocking P2s (D007, documentary):
  - G1 (P2): HANDOFF presented AXI-007 as simply ready while there is an attempt interrupted by the product owner's stop on `axiom/m1-lifecycle`; autonomous resumption would have restarted it from scratch (requirement "resume interrupted work"). Resolved: HANDOFF records the attempt and narrows the perimeter (AXI-007/008/009 excluded until the owner's decision); Autonomy §Resume reads the unintegrated branches and forbids restarting from scratch.
  - FM17 → P2 (constraint 3 of the approval: no unproductive cycles): resolved in Autonomy §Findings (the open blocking findings must decrease; a new blocking finding introduced by the fix counts as no progress), identical in protocol and template.
  - Gate P3s (non-blocking): FM19 the scope of a Micro session is its plan (after the gate do not continue with the Macro backlog without the owner's direction) — to be made explicit in Autonomy §Loop; FM20 (preexisting) `locked()` opens the lock file outside the `try`: an unreadable file ends with a traceback instead of `ERROR`; FM21 `--claim` passed to `claim` fails with the misleading message "stale or missing".
- Gate MT-003, second round: independent DEEP review `reviewer-deep-gate-1` APPROVED at 334b50e, integrated on main; Micro work completed 3/3. Gate P3s (non-blocking):
  - FM22 (P3): Autonomy §Resume points to `git branch` (unmerged task branches), but `git branch` does not show which ones are not integrated: use `git branch --no-merged <integration branch>`, identical in protocol and template.
  - FM23 (P3): the progress criterion also blocks a round in which the reviewer finds a preexisting blocking finding, not caused by the fix, if the count does not go down; conservative. Specify "caused by the fix" together with FM19.
