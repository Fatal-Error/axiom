# Progress

Bootstrap prepared; 23 TODO, no task claimed. `tasks.json` authoritative. Next AXI-001. No Go implementation yet.

### 2026-11-29 M0-AUDIT — AXI-001 + AXI-002 integrated on main
Tasks: AXI-001 DONE, AXI-002 DONE (STANDARD, block M0-AUDIT)
Branch: axiom/m0-audit 7f9b391..c5ff825; integrated c5ff825
Checks: scripts/verify.py → 2/2 PASS (tracker + selftest); go build/vet OK (local Go toolchain 1.27.4, Linux x86_64 only)
Review: nietzsche-subagent (fresh context) cumulative block APPROVED; first round CHANGES_REQUESTED fixed
Decisions/compat: D006 local Go toolchain; D004 license open (owner); parity matrix in docs/COMPATIBILITY-MATRIX.md
Uncommitted state: none
Next: AXI-003 DEEP gate (M0)

### 2026-11-29 M0-GATE — AXI-003 DONE (M0 complete)
Tasks: AXI-003 DONE (DEEP, block M0-GATE)
Branch: axiom/m0-gate 3203beb..c0152a4; integrated c0152a4
Checks: scripts/verify.py → 2/2 PASS; go build/vet OK (local Go toolchain 1.27.4, Linux x86_64 only)
Review: erdos-subagent (fresh context) DEEP review APPROVED; first round CHANGES_REQUESTED fixed (legacy_done, section(), ready ranking, gitignore, submit state)
Decisions/compat: D006 local Go toolchain; parity matrix complete (12 commands + 9 transitions + legacy_done/section/ready/cmd_status); R1–R17 in docs/evidence/AXI-001/regression-list.md
Uncommitted state: none
Next: AXI-004 (M1, not authorized in this session)

### 2026-11-29 M1-CORE — AXI-004 DONE, AXI-005/006 in review (M1 partial)
Tasks: AXI-004 DONE (STANDARD, block M1-CORE); AXI-005/AXI-006 APPROVED but not DONE (AC02 FAIL native Windows missing; dependency AXI-005 not DONE)
Branch: axiom/m1-core d0329b0..b071689; integrated b071689 (fast-forward onto main)
Checks: verify.py 2/2 PASS; go build/vet OK; go test -race -count=2 ./... PASS (domain 25 + store 7 tests); python3 scripts/tasks.py validate OK rev 57; Go validate envelope valid=true
Review: ohm-subagent (block, AXI-004+006) APPROVED; bohr-subagent (deep, AXI-005) AC01 APPROVED / AC02 OPEN — P3 nits in docs/evidence/M1-CORE/followups.md
Decisions/compat: D007 review-closure directive; R7/R17 (strict schema, legacy DONE), R9/R12/R16 (ready FAST, mentions, section edge), R13 (recovery+backup), R1/R15 Windows NOT VERIFIED natively
Uncommitted state: none (administrative commits on main)
Next: AXI-007 blocked — dependency AXI-006 not DONE; M1 gate (AXI-009) blocked until native Windows proof of AXI-005

### 2026-11-29 M1-CORE — Windows validation package for AXI-005 AC02 prepared (awaiting evidence)
Tasks: AXI-005/AXI-006 in REVIEW; AC02 OPEN (native Windows proof missing). No change to the approved code.
Branch: main e4b033e (clean)
Checks: Go test binary cross-compiled from source commit d0329b0 (tree 3a6e2213) — GOOS=windows/amd64, SHA-256 cea9d293...; manifest + PowerShell script + README in .build/windows-validation/; ZIP archive axiom-ac02-windows-validation.zip (SHA-256 8d13c06f...)
Review: none — already approved code not re-reviewed (D007)
Decisions/compat: D007 kept; no PASS declared before the real execution on Windows
Uncommitted state: docs/PROGRESS.md + docs/HANDOFF.md modified (session notes)
Next: product owner runs the package on the Windows machine; report returned → coordinator verifies and records AC02, then AXI-006 done, AXI-007/008, gate AXI-009

### 2026-12-08 M3-MICRO — AXI-025 DONE (Micro mode in Axiom Lite)
Tasks: AXI-025 DONE (DEEP, block M3-MICRO); recorded in the backlog (9a1ff1f, D009) before development
Branch: axiom/m3-micro 9a1ff1f..9aacb57; integrated 9aacb57 (fast-forward onto main)
Checks: test_tasks.py 13/13 (3 Macro + 10 Micro, including dogfooding on an Axiom clone); verify.py 2/2; go test unchanged; project update procedure verified
Review: deepcheck-subagent (fresh context) DEEP CHANGES_REQUESTED (F1 gate not enforced) → fixed → APPROVED at 9aacb57; P3 follow-ups in docs/evidence/M3-MICRO/followups.md
Decisions/compat: D009; tracker governed by the stable version at base_sha (git show 9a1ff1f:scripts/tasks.py | python3 -); project-review-gate plugin disabled locally (.claude/settings.local.json, not versioned)
Uncommitted state: none
Next: real dogfooding — next feature with `tasks.py --micro`; AXI-007 (M1) and AXI-024 (M3) remain ready

### 2026-12-08 Micro FM1/FM2 — first real Micro work item (outside the Macro backlog)
Micro: MT-001 FM2 (d4939a4), MT-002 FM1 (3e021df) DONE integrated on main; gate MT-003 DEEP APPROVED and DONE at e1fff86 (micro completed 3/3); AXI-025 not reopened
Checks: test_tasks.py 15/15; verify.py 2/2; STANDARD review MICRO-FM fresh-context APPROVED at 3e021df
Traceability: docs/evidence/M3-MICRO/followups.md (FM1/FM2 P3→P2 resolved; new P3 FM5/FM6)

### 2026-12-08 Micro FM4/FM5 — atomic events.jsonl (outside the Macro backlog)
Micro: MT-001 FM4+FM5 (20ebc36) DONE; gate MT-002 DEEP APPROVED and DONE at 4afbfec (micro completed 2/2); AXI-025 not reopened
Checks: test_tasks.py 18/18; verify.py 2/2; 3 new tests fail on 669b257; STANDARD review MICRO-EV fresh-context APPROVED at 20ebc36
Traceability: docs/evidence/M3-MICRO/followups.md (FM4/FM5 P3→P2 resolved; new P3 FM9–FM11); fsync/power-loss excluded (product owner)

### 2026-12-08 Micro operational autonomy (outside the Macro backlog, D010)
Micro: MT-001 engine (3d89ed4), MT-002 instructions/template (beda4ce) DONE; gate MT-003 DEEP; plan 31c41e6429ac approved by the product owner
Checks: test_tasks.py 24/24 (6 new); verify.py 2/2; acceptance test of a freshly generated project; clean clone; STANDARD review MICRO-AUTONOMY fresh-context APPROVED at beda4ce
Traceability: docs/evidence/M3-MICRO/followups.md (FM16–FM18 P3); authorization only in `authorized_milestones`; Macro writes now with `--expect-revision` and `--claim`
Gate: MT-003 DEEP `reviewer-deep-gate-1` CHANGES_REQUESTED at 6752ae6 (P2: AXI-007 interrupted, unproductive cycles) → fixed in 334b50e → APPROVED and DONE at 334b50e; micro completed 3/3; follow-ups FM16–FM23 (P3). AXI-007/008/009 outside the autonomous scope until the owner's decision (HANDOFF).

### 2026-12-08 M1-LIFECYCLE — AXI-007, AXI-008 DONE
Branch: axiom/m1-lifecycle (2f6daeb..); AXI-007 recovered from the suspended attempt, AXI-008 new; integrated on main (fast-forward)
Checks: gofmt, go vet, go test -race ./... exit 0; verify.py 2/2; CLI smoke on a temporary clone
Review: DEEP fresh-context round 1 CHANGES_REQUESTED (F1–F3 P2) → fixed → round 2 APPROVED (P2-A non-blocking, P3 in followups)
Next: AXI-009 M1 gate

### 2026-12-08 M1-GATE — AXI-009 DONE (M1 completed)
Branch: axiom/m1-gate; integrated cf82bfb (fast-forward)
Checks: go test -race, vet, gofmt; verify.py 2/2; tests/parity.py (37 steps, no unexpected deviation); tests/migration_trial.py (15 checks PASS)
Review: DEEP fresh-context APPROVED (non-blocking P2 G1, P3 G2–G9 in docs/evidence/M1-GATE/followups.md)
Next: M2 AXI-010

### 2026-12-08 M2-INIT — AXI-010, AXI-011 DONE
Branch: axiom/m2-init; integrated 728893a (fast-forward)
Checks: go test -race, vet, gofmt; verify.py 2/2
Review: DEEP fresh-context; AXI-011 round 1 CHANGES_REQUESTED (P2-1) → round 2 APPROVED; P3 in docs/evidence/M2-INIT/followups.md
Next: AXI-012 (owner's Windows/macOS smoke)

### 2026-12-09 M3-COMPAT — AXI-024 DONE (native Windows; macOS BLOCKED)
Branch: axiom/m3-compat; integrated 296ca7b (fast-forward)
Evidence: axiom-windows-evidence-20261209T141652Z.zip (SHA-256 7663a65a…), verbatim in docs/evidence/AXI-024/windows-20261209/; runner PARTIAL 67/0/1 (only skip POSIX) accepted by the owner; store 8/8, stress 20/20, no crash
Review: DEEP round 1 CHANGES_REQUESTED (P1 logs ignored by .gitignore) → round 2 APPROVED; follow-up docs/evidence/M3-COMPAT/followups.md

### 2026-12-09 M2-DIST — AXI-012 fixed, BLOCKED on the native smoke
Branch: axiom/m2-dist (73a5de1 code+evidence); first Windows run FAIL (PS 5.1: empty $PSScriptRoot in the param() default); fix in the script body, regression test (static on all .ps1 files, installer from another directory)
Checks: tests/test_dist.py 7/7; verify.py 2/2; go vet/test
Review: STANDARD fresh-context APPROVED (P3 in dist-evidence.md)
Next: owner's execution of axiom-windows-validation-20261209-axi012.zip; macOS BLOCKED

### 2026-12-09 M2 — AXI-012 DONE, gate AXI-013 DONE (M2 4/4)
- AXI-012: Windows evidence `axiom-windows-evidence-20261209T150703Z.zip` (SHA-256 5db662c8…), 18/18 mandatory PASS; copy with personal data redacted in docs/evidence/AXI-012/windows-20261209T150703Z/. STANDARD review APPROVED. Integrated 63cda47. macOS BLOCKED.
- AXI-013: `tests/test_init_gate.py` (end-to-end init with the installed CLI: before/after diff, idempotence, missing headless input, rollback and restore). DEEP review APPROVED (P3 in docs/evidence/M2-GATE/followups.md). Integrated 88eceb5.

### 2026-12-09 M3-IMPORT — AXI-014 BLOCKED (D007)
- Branch `axiom/m3-import` (not integrated, head 1bd08e2): `axiom import` (`plan` | `memento-v2`), ID `PREFIX-NNN[SUFFIX]`, trial on Gatling (49 tasks preserved) and Memento (explicit refusal).
- DEEP review: round 1 CHANGES_REQUESTED (2 blocking P2) → fixed; round 2 CHANGES_REQUESTED with a new blocking P2 introduced by the fix (N1, CLI `--expect-revision` in dry-run) → BLOCKED per rule D007. Details: docs/evidence/M3-IMPORT/followups.md.
- Next: owner's decision on round 3.

### 2026-12-09 M3-IMPORT — AXI-014 DONE
- Round 3 authorized by the owner: N1 (`--expect-revision` in dry-run) fixed with a CLI test. The race between `init --apply` and `import --apply` was reproduced and fixed with exclusive creation (hard link).
- DEEP review round 3 APPROVED; P3 in docs/evidence/M3-IMPORT/followups.md. Integrated ccb5bde.

### 2026-12-09 M3-VERIFY — AXI-015 and AXI-016 BLOCKED (D007)
- Branch `axiom/m3-verify`, not integrated:
  - AXI-015 `axiom verify`: head 6750756;
  - AXI-016 `axiom doctor` and `axiom handoff`: head 037b776.
- AXI-015:
  - round 1 CHANGES_REQUESTED (F1: Ctrl-C/SIGTERM left the command tree alive) → fixed;
  - round 2 CHANGES_REQUESTED with a new blocking P2 introduced by the fix (N1: an interruption between two commands can result in PASS with exit 0) → BLOCKED per D007.
- AXI-016: round 1 CHANGES_REQUESTED (F1 detached HEAD, F2 handoff exit) → fixed and resubmitted; blocked as a provisional dependent.
- Details and ready fix: docs/evidence/M3-VERIFY/followups.md (the AXI-015 and AXI-016 evidence is also on the branch).
- Next: owner's decision on round 3 of AXI-015.

### 2026-12-09 M3-VERIFY — AXI-015 and AXI-016 DONE
- Round 3 authorized by the owner: N1 (an interruption with commands not started is never PASS/exit 0) and E1 (unrecorded outcomes declared, distinct reruns). Scope frozen.
- Block review APPROVED (block-reviewer-m3-verify-5). Integrated f53a8ac (fast-forward).
- Rerun on main f53a8ac (2026-12-09T16:59:51Z, clean worktree): gofmt, `go vet` linux/windows/darwin, `go test -race` (9 packages), verify.py 2/2, test_dist, test_init_gate, import_trial: all exit 0.
- Follow-up: docs/evidence/M3-VERIFY/followups.md.
- Next: AXI-017 (MVP gate on Gatling).

### 2026-12-09 M3-GATE — AXI-017 BLOCKED (human gates)
- Gate on Gatling (a copy, never Gatling itself) run on Linux at 01b5d82: adoption and migration without reset, GAT-001 reconciled, E2E fixture with review and verified merge. All PASS.
- Remaining Windows validations (AXI-014..017) gathered in a single package, with independent review APPROVED at round 2. Awaiting the owner's execution and their approval of the cutover.
- Cutover risk: CRLF on Windows (Gatling without `.gitattributes`).
- Next: Windows evidence zip → DEEP review AXI-017 → approval of the cutover.

## 2026-12-09 — M6
- AXI-027 DONE: robust atomic replacement on Windows.
- AXI-026 DONE: native Micro mode in the Go CLI, Go-only installed instructions, multi-process concurrency proven.
- AXI-028 DONE: final acceptance test.
  - Linux PASS.
  - Native Windows PARTIAL 138/0/1, accepted by the owner: the only SKIP is the POSIX test.
  - DEEP review APPROVED.
  - M6 closed.
- Final 0.2.0 distribution for Linux and Windows, with the guide `docs/OPERATING-GUIDE.md`.
- Development for internal use concluded.
- 2026-12-10: Git history sanitized (username redacted, `reference/memento` removed) and force-pushed; project text translated into English; distribution 0.2.1 (English `axiom handoff` labels).
- 2026-12-10: 0.2.2 (D012) — Micro work on its own branch (no Macro integration branch, no `main` fallback, closure only on the work's branch), `axiom init --micro` for Micro-only projects; governed as a Micro work (MT-001..MT-003, independent reviews), distribution 0.2.2 built locally.
- 2026-12-10: 0.2.2 amended before publication — a Micro claim belongs to the work by name (work branch or `micro/<work branch>/<name>`), gate P2-1 reclassified blocking by the owner and fixed; approval deviation documented (D012).
- 2026-12-30: M7 Axiom Skills (D013-D017) — skills, contracts and lock, process measurement, retrospectives with choices and votes, runs (AXI-029..AXI-036) integrated on local `main`; version 0.3.0, guide `docs/SKILLS-GUIDE.md`, governance moved to the Go CLI (AXI-037).
- 2026-12-30: M7 closed. AXI-038 (gate) DONE after four DEEP rounds: who decides as a person is listed in `authorized_people` and checked in one place (D019, D020). Retrospective recorded, four rules adopted by the owner (D021). 0.3.0 built and tested locally, not published.
- 2026-12-31: findings J1-J5 of the M7 gate corrected as a Micro work: record of who approved a Micro plan, both lists of people, Lite in every locale, projects in a subdirectory. 0.3.0 rebuilt locally, not published.
- 2026-12-31: package to validate a commit on native Windows with a double click, and README with every function of 0.3.0 and a map of the documents. The native run is still to be done.
- 2026-12-31: 0.3.0 run by the owner on native Windows amd64: PARTIAL, no failure (`docs/evidence/WINDOWS-KIT/evidence-windows-20261231.md`). README and operating guide say so. Not pushed, not published.
- 2026-12-31: six sentences about the native Windows run corrected (R1-R5 of its review, and LEGGIMI.txt of the package). No code changed.
- 2027-01-01: release candidate of 0.3.0, publication approved by the owner (Micro plan `5ecb26707f65`). The outcome of the publication is in the line after this one; without it, look at the release page.
- 2027-01-01: 0.3.0 published at `ec8b530`, tag `v0.3.0` (`docs/evidence/RELEASE-0.3.0/evidence.md`).
