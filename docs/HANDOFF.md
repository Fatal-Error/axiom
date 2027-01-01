# Handoff — Axiom

Current status: `axiom status` (authoritative; how to build it: docs/DEVELOPMENT-PROTOCOL.md, Self-hosting). Sections follow chronological order: the most recent is at the bottom.

## Status as of 2026-11-29 (historical, superseded by the tracker)

- main: b92ab90 (fast-forward from axiom/m1-core; AXI-004 DONE at b071689)
- Tracker: rev 57; M0 3/3, M1 1/6 (AXI-004 DONE)
- Branch: main (integrated). Feature branch axiom/m1-core kept for reference.

## Completed in this session

- AXI-004 (Data model and validation) — DONE. Strict schema (DisallowUnknownFields), structured errors, SHA-256 baseline confined to the root (symlink escape rejected), legacy DONE rejected (R17), DAG/milestone/anchor/gate validated, deterministic output. 25 domain tests + Python parity verified.
- AXI-005 (Atomic persistence and lock) — code approved, AC01 APPROVED (bohr-subagent deep): POSIX interprocess lock (non-blocking flock), CAS under lock, atomic save temp+fsync+rename, atomic backup tasks.json.bak, documented recovery, real crash test, multiprocess, worktree/symlink alias refusal, sanitized env leak. AC02 OPEN — native Windows proof missing (R1/R15); not DONE per tracker rules.
- AXI-006 (Readiness and brief) — code approved (ohm-subagent block): Go status/ready/brief with ranking, provisional same-block only (never FAST), stable JSON envelope, task/block brief, Python parity verified. Not DONE — dependency AXI-005 not DONE.

## Open blocks

- AXI-005 AC02: native Windows proof absent in this environment (Linux x86_64 only). R1/R15 remain open. Requires a Windows machine for real verification, or an explicit declaration of the gap to the product owner.
- AXI-006: blocked by AXI-005 (dependency).
- AXI-007/008/009: not ready (dependencies not DONE) — do not start until AXI-005 closes.
- M1 gate (AXI-009): not executable until AXI-005 is DONE.

## Decisions

- D007 (product owner 2026-11-29): finding classification P0/P1 mandatory, P2 if it compromises requirements/criteria/security/correctness/invariants, otherwise documented debt, P3 non-blocking = follow-up. Review cycle concluded at APPROVED with only non-blocking findings; no refactoring of approved code.
- D006: local Go toolchain (1.27.4), zero external dependencies in the M0/M1 bootstrap; Cobra/TUI to be pinned in later phases.
- License D004: open (owner) — does not block internal development, prevents publication.

## P3 follow-ups

docs/evidence/M1-CORE/followups.md — F1–F8 (nil guards, code mislabel, DEEP fixture test, crash worker exit codes, exported var, sanitizedEnv broadness, Windows syncDir, native review-closure policy).

## Verification

- verify.py: 2/2 PASS; go build/vet OK; go test -race -count=2 ./... PASS; python3 scripts/tasks.py validate OK rev 57; Go validate envelope valid=true.
- Native Windows/macOS NOT verified (cross-compilation only).

## Next step

1. Native Windows proof of AXI-005 AC02 (Windows machine or explicit declaration of the gap to the product owner).
2. Once AXI-005 is closed: done AXI-006, then AXI-007/008 (M1-LIFECYCLE) and gate AXI-009 with independent DEEP review.
3. Do not start M2 before the M1 gate.

## 2026-11-29 — Windows validation package AXI-005 AC02 (awaiting evidence)

- Self-contained package in `.build/windows-validation/axiom-ac02-windows-validation.zip` (SHA-256 8d13c06f7951da0eac7a450fac801508281ea471ae7534f33effe34f7914992e):
  - `bin/axiom-store.test.exe` — cross-compiled from d0329b0 (tree 3a6e2213), SHA-256 cea9d2931db1c7804a83441abddd5c5d06ac3ee73713aaa61ea1cd3a0191b74c
  - `run-validation.ps1` — verifies hashes, captures the environment, runs the store tests in isolated temporary repos, generates `results/report.json` + `report.md`
  - `manifest.json`, `README.md` (simple instructions; prerequisite: Git for Windows >= 2.28, no runtime installation)
- Status: AC02 OPEN — no PASS declared before the real execution on Windows.
- Next step: the product owner runs the package on the Windows machine and returns report.json/report.md; the coordinator verifies the evidence, records the AC02 outcome (submit), closes AXI-005/AXI-006, then AXI-007/008 and gate AXI-009.

## 2026-12-08 — AXI-025 Micro mode (DONE)

- main: 9aacb57 + closing commit; tracker rev 67; M3 1/6.
- Micro mode available: `python3 scripts/tasks.py --micro new|validate|approve|status|…` (rules in docs/DEVELOPMENT-PROTOCOL.md, Micro mode section). State in `.axiom/`, local and ignored by Git.
- Self-hosting rule: a task that modifies the tracker uses the version at its own base_sha (`git show <base>:scripts/tasks.py | python3 - --root . <cmd>`).
- P3 follow-ups: docs/evidence/M3-MICRO/followups.md (FM1–FM4). Windows/macOS not verified (AXI-024).
- Next step: use `--micro` for a real feature in the Axiom repository (dogfooding); AXI-007 and AXI-024 ready in the Macro backlog.

## 2026-12-08 — Micro FM1/FM2 (real dogfooding)

- Micro work item in `.axiom/` (local, not versioned): FM2 d4939a4, FM1 3e021df on main; Macro backlog unchanged, AXI-025 stays DONE.
- Tracker: stable 0af1397 for the microtasks that modify it (D009); the gate uses the integrated tracker.
- Follow-ups: docs/evidence/M3-MICRO/followups.md (FM3–FM8 open, P3/out of scope). Work item completed 3/3, gate e1fff86. No push.

## 2026-12-08 — Micro FM4/FM5

- MT-001 20ebc36 on main: `events.jsonl` replaced atomically, before `tasks.json`, never through symlinks; `new` no longer deletes it. Stable tracker 669b257 for MT-001 (D009).
- Gate MT-002 4afbfec, work item completed 2/2. Open follow-ups: docs/evidence/M3-MICRO/followups.md (FM3, FM6–FM15). No push.

## 2026-12-08 — Micro operational autonomy (D010)

- main: beda4ce (MT-001 3d89ed4, MT-002 beda4ce) + gate MT-003; Macro backlog unchanged, tracker rev 67; `ready` shows AXI-007 and AXI-024 (M0–M3 authorized in `authorized_milestones`).
- **Scope restriction, pending the product owner: AXI-007, AXI-008 and AXI-009 excluded from autonomous execution.** AXI-007 has an attempt interrupted by an explicit stop of the product owner (2026-11-29) on the non-integrated branch `axiom/m1-lifecycle` (46d91fb code, 099563b submit, 8ee4849 suspension): it was in REVIEW in that branch's tracker, with an independent CHANGES_REQUESTED review never recorded and pending fixes (one Go test fails); on main the tracker shows it TODO, attempt 0. Owner's decision: resume from `axiom/m1-lifecycle` or restart from main. Never restart from scratch without that decision.
- AXI-024 requires the owner's native Windows/macOS machines: it may be claimed only to prepare its verification, then must be blocked with the condition "owner's native execution".
- Rules: DEVELOPMENT-PROTOCOL Autonomy section (identical in the template). Every tracker write: `--expect-revision`; `submit`/`block`/`release`: `--claim` (in `status`); CONFLICT = exit 3, re-read and re-evaluate. Self-hosting: `git show <base_sha>:scripts/tasks.py | python3 - --root . --expect-revision N [--claim ID] <cmd>`.
- Follow-ups: docs/evidence/M3-MICRO/followups.md FM16–FM18 (P3). No push.


## 2026-12-08 — Resumption of AXI-007 authorized (product owner)

- Scope restriction on AXI-007, AXI-008 and AXI-009 **removed** by the product owner: they return to autonomous execution (acceptance criteria and dependencies unchanged; `authorized_milestones` unchanged).
- Owner's decision on the interrupted attempt: resume the work of `axiom/m1-lifecycle` if technically valid. The original branch is kept as `axiom/m1-lifecycle-suspended` (8ee4849) until verified recovery.

## 2026-12-08 — M1-LIFECYCLE DONE (AXI-007, AXI-008)

- AXI-007 recovered from `axiom/m1-lifecycle-suspended` (Go code unchanged on main from the base, branch tracker discarded); AXI-008 implemented. DEEP fresh-context review: round 1 CHANGES_REQUESTED (F1 artifact on the working tree, F2 duplicate evidence, F3 worktree not verified) → fixed → round 2 APPROVED. Integrated on main by fast-forward.
- Branch `axiom/m1-lifecycle-suspended` kept (recovery verified; deletion only on the owner's decision).
- Follow-ups: docs/evidence/M1-LIFECYCLE/followups.md. **P2-A to be resolved by the AXI-009 cutover** (Go done with FAIL+PASS written by other writers); F1/F2 also present in the live Python tracker (`scripts/tasks.py`), to be fixed with a dedicated work item (D009).
- Next: AXI-009 (M1 gate, DEEP). No push.

## 2026-12-08 — M1 gate DONE (AXI-009)

- main cf82bfb + closing; M1 6/6. DEEP review of the gate APPROVED (deep-gate-reviewer-m1-1). `tests/parity.py` and `tests/migration_trial.py` repeatable (`--ref <commit>`).
- No cutover: `scripts/tasks.py` remains the operational tracker. Cutover preconditions in docs/evidence/AXI-009/gate-evidence.md and M1-GATE follow-ups (G1: historical AXI-005-AC02 FAIL+PASS to be handled without rewriting history).
- Next: M2 (AXI-010 ready); AXI-024 requires the owner's native machines. No push.

## 2026-12-08 — M2-INIT DONE (AXI-010, AXI-011); AXI-012 in progress

- `axiom detect` and `axiom init --plan|--apply` on main (728893a). DEEP review: AXI-010 APPROVED; AXI-011 round 1 CHANGES_REQUESTED (P2-1 non-deterministic render) → fixed → round 2 APPROVED. Follow-ups I1–I8 in docs/evidence/M2-INIT/followups.md.
- Incident: the round 2 reviewer ran `init --apply` in the repository root (only new files, no existing file modified); files moved to the scratchpad, state verified identical.
- AXI-012 (branch `axiom/m2-dist`): build and installer ready and tested on Linux; native Windows (`install.ps1`) and macOS smoke requires the owner (procedure in docs/evidence/AXI-012/dist-evidence.md). No push.

## 2026-12-08 — AXI-012 and AXI-024 blocked on the owner's native machines

- Tracker alignment: the claim and block of AXI-012 (rev 91–92) and the previous handoff were only on `axiom/m2-dist`; brought onto main with cherry-pick (tasks.json/docs only, no rewriting). Rule: tracker writes of a blocked task must be brought onto main before switching branch. When resuming AXI-012, bring main's state onto `axiom/m2-dist` (on a conflict on tasks.json, main's wins).
- AXI-012: distribution `dist/axiom-73882c7f00d2` (ignored by Git), procedure in docs/evidence/AXI-012/dist-evidence.md.
- AXI-024 (branch `axiom/m3-compat`): cause of the Windows crash found (null OVERLAPPED) and fixed; packages in `.build/native-validation/18243be40a6f/` (ignored by Git), procedure in docs/evidence/AXI-024/native-validation.md.
- No other task ready. No push.

## 2026-12-08 — Windows validation package (AXI-012, AXI-024)

- Single package, ignored by Git: `.build/windows-validation/axiom-windows-validation-20261208.zip`. SHA-256 `1e9629de38678a9d4ada8a967d3d51f1e4904baf44073724c1af586803b3a10b`, also written in the `.zip.sha256` next to it. Contents:
  - Git bundle with `main`, `axiom/m2-dist` and `axiom/m3-compat`;
  - distribution 73882c7, rebuilt from a clean checkout, with binaries identical to the original;
  - native tests at 18243be for windows-amd64 and windows-arm64;
  - evidence documents;
  - `WINDOWS-VALIDATION.md`, a prompt for a Windows agent, with the helpers in `tools/winval.ps1`;
  - `SHA256SUMS`.
- The Windows agent returns `axiom-windows-evidence-<UTC>.zip` and its `.sha256`. Inside are `summary.json` (PASS/PARTIAL/FAIL/BLOCKED states for each check and each task), `commands.log`, the runner results and the `steps/` files.
- When resuming:
  - verify the zip's SHA-256;
  - extract it with `python3 -I` into a new folder;
  - record the evidence in the task documents;
  - unblock, then claim;
  - for AXI-012, bring main's state onto `axiom/m2-dist`.
- macOS stays BLOCKED for both tasks (no machine). No task has been closed.
- Helpers and prompt went through 3 rounds of independent review (P0/P1 fixed). Nobody could run them: there is no PowerShell here.
- P3 follow-up: the test binaries of `tests/native_package.py` are not reproducible, because `-trimpath` is missing and the build happens in a temporary directory. Provenance is guaranteed by construction and by `manifest.json`, not by a rebuild.

## 2026-12-09 — AXI-024 DONE; AXI-012 fixed and BLOCKED again

- Windows evidence `axiom-windows-evidence-20261209T141652Z.zip` (SHA-256 `7663a65aa72b601b1aadd7081e1128bdc4324c1e66c3c8dd82f16be1c2ed70de`, verified; the zip stays untracked in the root, verbatim copy in the repository without the files containing the full user PATH).
- AXI-024 DONE at 296ca7b (rev 101): Windows PARTIAL accepted by the owner (only skip POSIX), macOS BLOCKED by their decision (allowed by AC02; the macOS proof remains mandatory before the release). DEEP review: round 1 CHANGES_REQUESTED (P1 logs) → round 2 APPROVED. Follow-up: docs/evidence/M3-COMPAT/followups.md.
- AXI-012 (branch `axiom/m2-dist`, not integrated): Windows FAIL at 73882c7 due to empty `$PSScriptRoot` in the `param()` default in PS 5.1; fixed at 7152e91 (resolution in the body), regression test, evidence at 73a5de1; STANDARD review APPROVED; BLOCKED rev 104.
- New package (AXI-012 only, ignored by Git): `.build/windows-validation/axiom-windows-validation-20261209-axi012.zip`, SHA-256 `90c71c2401af099e5135e358e5bdbb8735a8a30f8e4f0d6faca9c4673ef7fea6`; same flow as the previous one (`WINDOWS-VALIDATION.md`, return `axiom-windows-evidence-<UTC>.zip` + `.sha256`). AXI-024 is not to be repeated.
- When resuming: verify the evidence zip, record it in docs/evidence/AXI-012/, unblock and claim on `axiom/m2-dist` (first bring main onto it; conflicts on tasks.json: main wins), submit (AC02 with macOS BLOCKED if the owner confirms it), cumulative STANDARD review, integration and done; then AXI-013 (M2 gate, DEEP).
- No other task ready (AXI-013 depends on AXI-012). No push.

## 2026-12-09 — M2 closed; AXI-014 BLOCKED per D007

- main: AXI-012 DONE (63cda47), AXI-013 DONE (88eceb5); tracker rev 119; M2 4/4, M3 2/6.
- AXI-012 Windows evidence verified, with matching SHA-256. Copy in the repository redacted (user name and user PATH); the original zip stays untracked in the root. The copies of the first run (AXI-012 and AXI-024) still contain the Windows user name in the local history: P2 for the owner to decide before any push (docs/evidence/M2-DIST/followups.md).
- **AXI-014 BLOCKED**, branch `axiom/m3-import` not integrated.
  - The code is at 1bd08e2; the tracker commits are brought onto main with cherry-pick.
  - Round 2 of the DEEP review found N1: the CLI ignores `--expect-revision` in dry-run, while contract and evidence declare the check. It was introduced by the round 1 fix, so the block is mandatory per D007. The fix is ready (about one line plus a test) and is described in docs/evidence/M3-IMPORT/followups.md.
  - When resuming, if the owner approves round 3:
    1. `unblock` AXI-014 and `claim` on `axiom/m3-import`, first bringing main onto the branch (on a conflict on `tasks.json`, main wins);
    2. fix N1, N2 and N4;
    3. resubmit and new fresh-context DEEP review;
    4. then AXI-015 → AXI-016 → AXI-017.
- AXI-017 will require the owner's Windows execution and their approval before the real cutover on Gatling.
- Follow-up for Gatling (repository not to be modified): Gatling's Lite `number()` errors on `GAT-009W` among the ready tasks.
- No push.

## 2026-12-09 — AXI-014 DONE; AXI-015 and AXI-016 BLOCKED per D007

- main: AXI-014 DONE (ccb5bde); tracker rev 135; M3 3/6. No task ready.
- **AXI-015 BLOCKED**, branch `axiom/m3-verify` not integrated (code head 037b776).
  - Round 2 found N1: with an interruption between two commands of the same profile, the profile stays PASS with exit 0 even though the subsequent commands never started. It was introduced by the fix of F1 (signal handling), so the block is mandatory per D007.
  - Fix ready, a few lines plus a test with a context that is cancelled at call N: docs/evidence/M3-VERIFY/followups.md.
- **AXI-016 BLOCKED** as a provisional dependent. The round 1 fixes are at 037b776. Round 2 (outcome arrived after the block, to be recorded when resuming) confirms the code but asks for E1: the AXI-015 and AXI-016 evidence refers to outcomes "in the submit commit" that do not exist; a table of commands and exit codes is needed.
- When resuming, if the owner approves round 3:
  1. `unblock` AXI-015 and AXI-016, then `claim` on `axiom/m3-verify` (first bringing main onto the branch: for `tasks.json`, main wins);
  2. fix N1 and N2;
  3. resubmit both and new reviews;
  4. integrate and then AXI-017.
- AXI-017 (gate on Gatling) requires the native Windows execution and the owner's approval before the cutover. In Gatling GAT-001 is BLOCKED and must be reconciled explicitly.
- The personal data in the history is inventoried in docs/evidence/PRIVACY-HISTORY.md; the sanitization will happen before the first push, on the owner's decision.
- No push.

## 2026-12-09 — AXI-017 BLOCKED on the mandatory human gates

- Tracker rev 145: M3 5/6, AXI-017 BLOCKED. Branch `axiom/m3-gate` not integrated.
  - Gate code and tests: 01b5d82.
  - Evidence: docs/evidence/AXI-017/gate-evidence.md.
- **Gate on Linux executed.** Full suite at 01b5d82, all commands with exit 0. The three `TestGate*` tests pass on a copy of Gatling 96c7632:
  - adoption without reset (`tasks.json` byte-for-byte identical);
  - migration with import (49 tasks);
  - GAT-001 BLOCKED reconciled and preserved;
  - end-to-end fixture with independent review and verified merge.

  The native Linux runner gives 125 pass, 0 fail, 0 skip.
- **Single Windows package** for AXI-014, AXI-015, AXI-016 and AXI-017: `.build/windows-validation/axiom-windows-validation-20261209-axi017.zip`, SHA-256 `fec5619e72f205e9850d93fb5ad096065f817fb90f4005980544434ac586ecd2`.
  - It touches neither PATH nor the registry and does not require administrator privileges.
  - Independent review: round 1 CHANGES_REQUESTED (three procedure problems, fixed), round 2 APPROVED.
  - Usage: extract the zip, then "Read WINDOWS-VALIDATION.md and run everything autonomously".
- **Cutover risk:** Gatling has no `.gitattributes`. With `core.autocrlf=true`, which is the Git for Windows default, the tracker baseline does not match and `validate` fails. The owner decides: `.gitattributes` in Gatling or `autocrlf=false` in the clone.
- **When resuming:**
  1. verify the evidence zip (SHA-256, aggregates, privacy) and version a copy of it without personal data;
  2. `unblock` and `claim` of AXI-017, `submit`, independent DEEP review;
  3. real cutover of Gatling only with the owner's approval;
  4. then `done` and M3 gate.
- M4 is not authorized: no other task ready. macOS BLOCKED. No push.

### 2026-12-09 M6 — native Micro, Windows robustness, final acceptance test
- Owner's authorization (D011): M6 only (AXI-026, AXI-027, AXI-028). Not authorized: M4, M5, Gatling cutover, plugins, interactive interfaces, optional P3s. No push.
- **AXI-027 DONE:** `store.Replace` retries for a limited time on `Access is denied` / sharing violation at all replacement points.
- **AXI-026 DONE:** `axiom --micro <cmd>`, with `new` and `approve --fingerprint`; fingerprint compatible with Lite.
  - Micro claim on a local branch or registered worktree, for concurrent agents that write with `--root` in the main checkout; `submit` without `--head` uses the tip of the claim's branch.
  - Go-CLI-only templates, version 0.2.0.
  - DEEP review: round 1 CHANGES_REQUESTED (P1 fixed), round 2 APPROVED.
- **AXI-028 DONE (rev 165), M6 closed 3/3.**
  - AC01: Linux PASS.
  - AC02: native Windows package run by the owner.
    - Evidence `axiom-windows-evidence-20261209T212939Z.zip`, SHA-256 `b93527af…c725`.
    - Redacted copy in `docs/evidence/AXI-028/windows-20261209T212939Z/`.
    - Outcome 138/0/1 **PARTIAL**, preserved. The owner accepted it because it depends only on the POSIX SKIP (precedent AXI-024).
    - Documented deviation: execution from an SMB share.
  - DEEP review round 2 APPROVED at `61c4b26`; 3 P3s in `docs/evidence/M6-GATE/followups.md`.
- **Final 0.2.0 distribution** (Linux and Windows, amd64 and arm64), built from `6b1bbfa`. Built locally in `.build/release/`.
  - Archives:
    - `axiom-0.2.0.tar.gz`, SHA-256 `cf575e2d027db235e700d9fec9829c63417a6cce780200a4410584f0c8c1c49f`;
    - `axiom-0.2.0.zip`, SHA-256 `1d326964f9ae54df463401a8662235b3286a7508cef49f45a5deb4ed2f1cd6bf`.
  - The build is reproducible.
  - Checks with the installed binary: E2E (new project and copy of Gatling) PASS, full suite OK and smoke of the guide's commands OK.
  - Guide: `docs/OPERATING-GUIDE.md`, included in the archives.
- **Development of the internal-use version concluded** (owner's decision, 2026-12-09). No new work authorized.
  - Still out of scope: M4, M5, the Gatling cutover (AXI-017 BLOCKED), macOS, the P3s and the history sanitization before any push.
- AXI-017 stays BLOCKED (on its branch, not integrated). macOS BLOCKED.
- **Cleanup of 2026-12-10** (owner's decision).
  - Deleted:
    - the Windows validation packages (`.build/windows-validation/`) and native ones (`.build/native-validation/`);
    - the duplicate copies of the evidence zips and checksums.
  - The `.build/windows-validation/...` paths cited in the evidence are therefore historical only; the recorded hashes remain valid as reference.
  - The non-redacted originals of the four Windows evidence sets (141652Z, 150703Z, 173513Z, 212939Z) are kept outside Git, in a single archive `axiom-windows-evidence-originals-20261209.tar` with an internal `SHA256SUMS` and `.sha256`, in the owner's Documents folder.
  - Still present: `.build/release/` (0.2.1 distribution only; the 0.2.0 files were deleted on 2026-12-10), `.build/dist/` and `.build/toolchain/`.
- **History rewrites of 2026-12-10** (owner's decision, force-pushed to `origin` main and `axiom/lite`): the Windows username was redacted from all commits, then `reference/memento/` was removed from the whole history. Every SHA changed; see `docs/evidence/PRIVACY-HISTORY.md` and `docs/evidence/HISTORY-REWRITE-20261210.tsv`. Tracker SHAs remapped (rev 166, 167).
- **English translation and 0.2.1** (2026-12-10): all project text translated into English; `docs/GUIDA-OPERATIVA.md` became `docs/OPERATING-GUIDE.md`; requirements baseline resynced (rev 168). `axiom handoff --markdown` labels are now English, so the binary changed: version 0.2.1.
  - Distribution 0.2.1 built from `ffb771f`, reproducible, published as GitHub release `v0.2.1` at tag `v0.2.1` (`9137171`, same binaries, guide pointing to the release):
    - `axiom-0.2.1.tar.gz`, SHA-256 `917b51879b1db0430a9bbc876a6abd0ec4ad5ef3d937e7822ba740b3bf63db7a`;
    - `axiom-0.2.1.zip`, SHA-256 `a35a53fc84ded98c4b6f7c944a8a1301b750766612eb77e830d63b3e5eab4580`.
  - Checks with the installed 0.2.1 binary: E2E (new project and copy of Gatling) PASS, guide smoke OK, full suite OK.
  - The 0.2.0 archives are superseded.

### 2026-12-10 0.2.2 — Micro work on its own branch (D012)
- Owner's request: `integration_branch` is Macro only; Micro runs on the current branch and never integrates elsewhere; Micro-only adoption. Governed as a Micro work in `.axiom/` (plan fingerprint `0646d9c0a589`; deviation: approved under the owner's general pre-authorization, not by the owner's explicit approval of that fingerprint, see below), run with the stable Lite tracker at `062fab7` (D009).
- MT-001 DONE at `9a75ea8`: `new` records the current branch (Go and Lite), claims must start from it, `done` only on it. STANDARD review APPROVED (5 P3).
- MT-002 DONE at `4a2f738`: `axiom init --micro`, doctor, templates (`AGENTS-micro.md`), protocol, README, CLI contracts, guide; template 0.2.2. Review round 1 CHANGES_REQUESTED (P2 fixed), round 2 APPROVED.
- MT-003 (DEEP gate) DONE at `db167f6`, Micro work completed (3/3): full suites, E2E of every request scenario with the 0.2.2 binary (66/66, plus Go e2e on new and existing projects), adversarial DEEP review APPROVED. No new native Windows validation: no platform-specific code changed.
- Superseded (see the next section): distribution 0.2.2 built from `db167f6`, reproducible (rebuilt by the reviewer, identical SHA256SUMS), in `.build/release/`:
  - `axiom-0.2.2.tar.gz`, SHA-256 `66dfb1fbf55f29748ecc9ae566fc1ff2358180e401e5de28cbf8bf7fc70f05f0`;
  - `axiom-0.2.2.zip`, SHA-256 `5aa5cda778429d9edb5ed7d0a9b334c1954435ebfea28e7628f7442ff4af29a3`.
- Reclassified by the owner as blocking and fixed before publication (see the next section). Originally P2, non-blocking per the DEEP review: a Micro claim from the primary checkout on a branch identical to the work's tip (for example `main` right after `new`) is accepted; closure is still refused off the work's branch. Possible hardening: without `--branch`/`--worktree`, require the work's branch.
- Not done: push, GitHub release `v0.2.2` (the README/guide links work once the owner publishes it). P3 follow-ups (the Micro evidence in `.axiom/evidence/` is local) summarized here: gate stale-head check no longer reached by tests (still enforced); the work's branch is checked by name only (rename and recreate can close); a Macro config whose `integration_branch` is removed by hand is treated as Micro-only by init; doctor on a Micro-only project parses an unrelated root `tasks.json`; Macro `axiom status` on a Micro-only project gives no Micro hint; Lite claims check the primary HEAD only; a refused `new` may leave an empty `.axiom/`; the Micro-only plan lists a Macro discovery ambiguity; the shared protocol mentions Macro files absent in a Micro-only project.

### 2026-12-10 0.2.2 — a Micro claim belongs to the work by name (owner, before publication)
- Owner's request: reclassify the gate's P2-1 (a Micro claim accepted on a foreign branch at the work's commit) as blocking and fix only that; document the approval deviation; rebuild 0.2.2; scan commits and archives. Governed as a new Micro work (plan fingerprint `1d7c4c749e4c`, explicitly approved by the owner), stable Lite tracker at `421a970` (D009).
- Rule: a Micro claim's branch is the work's branch or a secondary branch named `micro/<work branch>/<name>`, and it still contains the work's tip; any other branch is refused even at the same commit (Go and Lite; Lite checks the current branch and `--branch`). Regression tests in Go and Lite.
- Distribution 0.2.2 rebuilt from `8da3655` (archive mtime of that commit; binaries identical to the `f595294` build), reproducible (built twice, identical), in `.build/release/`; it replaces the `db167f6` archives:
  - `axiom-0.2.2.tar.gz`, SHA-256 `acd223ca7f21e5abb55c607e7f33f1663c2fc1394045269bbd60e54414cd471b`;
  - `axiom-0.2.2.zip`, SHA-256 `d5098f69f692671ff3155e8cc84be158e34d5e345c309de00e89f77409ffef5a`.
- Deviation of the previous 0.2.2 work: its plan (`0646d9c0a589`) was approved under the owner's general pre-authorization ("considerali autorizzati"), recorded as approved by the owner, without the owner seeing and approving that fingerprint. That is not what Micro mode requires: the Macro authorization (`authorized_milestones`) or a general pre-authorization never equals the explicit approval of a Micro plan fingerprint, which is always shown to the user first.

### 2026-12-30 M7 Axiom Skills — block M7-SKILLS stopped after review round 3 (D007)
- Owner authorized M7 (D013). Branch `axiom/m7-skills`, not integrated; the current tracker state is on that branch (`main` still shows rev 170).
- AXI-029, AXI-030, AXI-031 implemented (skill model, compiler, six built-in skills, resolver) and BLOCKED: round 3 left two blocking findings (H1, H2), as many as round 2. Details and the fix ready for round 4: docs/evidence/M7-SKILLS/review-round3.md.
- When resuming, if the owner authorizes round 4: unblock and claim AXI-029, AXI-030, AXI-031 in this order on the branch, apply the fix, resubmit, new independent DEEP review. AXI-032 and later depend on this block; no other task is ready.
- No push.

## 2026-12-30 M7 — M7-SKILLS and M7-CONTRACTS integrated, AXI-034 blocked after round 4 (supersedes the M7 entry above)

- AXI-029..AXI-032 DONE on local `main`. AXI-033 approved and waiting for its block. Branch `axiom/m7-retro`.
- AXI-034 BLOCKED (D007) after round 4: H1 resolved with the draft recorded in the journal; I1, present since round 1, is the only open blocking finding. Correction suggested in `docs/evidence/M7-RETRO/review-round4.md`.
- Needed: the product owner authorizes round 5. Then unblock, claim, correct I1 (and I2-I4), submit, fresh DEEP review.
- AXI-034 transitions use the tracker of its base (D009): `git show 6ebe2a9:scripts/tasks.py`. AXI-035..AXI-038 depend on it. Nothing else is ready.
- Not authorized: push, release, M4, M5, Gatling cutover.

## 2026-12-30 M7 — AXI-029..AXI-036 integrated, adoption in progress (supersedes the M7 entries above)

- AXI-029..AXI-036 DONE on local `main`. AXI-037 on branch `axiom/m7-docs`, then the gate AXI-038 and the retrospective of M7.
- This repository is governed by the `axiom` CLI (D017): build it on `main` as `docs/DEVELOPMENT-PROTOCOL.md` (Self-hosting) says. The Lite tracker cannot write `tasks.json` any more.
- The skill lock (fingerprint `e85db1209721`) was approved by the owner: a change to `implement-go`, `review-go` or the workflow contracts needs a new approval.
- This repository has no `authorized_people` yet: until "owner" is in it, `retrospective choose` and `skills lock` are refused. The owner agreed (2026-12-30) to have it added in a commit of its own, after AXI-038 is integrated and `.build/axiom` rebuilt (the binary before it cannot read the field).
- When the gate closes, its retrospective is due at once and the owner chooses among the options of each proposal (D015).
- Open P3 follow-ups: `docs/evidence/M7-SKILLS/review-round4.md`, `docs/evidence/M7-CONTRACTS/review-round3.md`, `docs/evidence/M7-RETRO/followups.md`, `docs/evidence/M7-RUN/review-round4.md`, `docs/evidence/M7-DOCS/review-round2.md`.
- Not authorized: push, release, M4, M5, Gatling cutover.

## 2026-12-30 M7 closed (supersedes the M7 entries above)

- AXI-029..AXI-038 DONE on local `main`, not pushed. 0.3.0 is not published. Retrospective of M7 concluded: rules in `docs/DEVELOPMENT-PROTOCOL.md`, Rules adopted from retrospectives (D021).
- `authorized_people` lists "owner" (D020). An agent never decides under that name without the owner's explicit answer.
- `.build/axiom` must be built from `main` at or after the closure: older binaries cannot read the tracker.
- Follow-ups of the gate, J1-J5: closed by the Micro work of 2026-12-31 (below). The P3 of the other blocks are listed above.
- Proposed, not authorized: verified identity (`docs/evidence/M7-GATE/verified-identity.md`).
- Nothing is ready. Not authorized: push, release, M4, M5, Gatling cutover, the follow-ups. NOT_RUN: native Windows and macOS for 0.3.0.

## 2026-12-31 Micro work on J1-J5 of the M7 gate

- Closed on local `main`, not pushed: plan approved by the owner, MT-001, MT-002 and the gate MT-003 reviewed and approved. Everything in `docs/evidence/M7-FOLLOWUPS/`.
- Next to a list of people a Micro plan needs the record of who approved it: `approval-table.md` has the states and the limits, `commands.md` the commands and their tests.
- Do not use Axiom 0.2.2, or a binary built before this work, on a Micro plan approved with this version.
- Open, all P3 and not authorized: M1-M5 (`review-mt001.md`), L1-L4, K3, K4 (`review-mt002.md`), N1-N3 (`review-mt003.md`). This work was approved without the record: a newer binary warns about it in `status` until the next `--micro new` (M4). M1 and L2 have one cause: a work's branch that does not resolve.
- D021, rule 1: commit the table before the code, so that Git shows the order.

## 2026-12-31 Windows validation package and README

- Micro work approved by the owner (MT-001..MT-003), no change to the product (in `cmd`, two test files only). Everything in `docs/evidence/WINDOWS-KIT/`.
- `python3 tests/windows_kit.py --out DIR`, on a clean checkout and with the published `axiom-0.2.2.zip` in `.build/release/`, makes the package. `PWSH=... python3 tests/test_windows_kit.py` tries it on Linux.
- Next: the owner runs the package on native Windows and gives back `axiom-windows-results-*.zip`. Expected PARTIAL: some tests are POSIX-only, and the package holds no existing project (choice of the owner). A FAIL of LITE alone is about the old Python tracker, never run on Windows before. Then record the evidence and update README (Project status) and OPERATING-GUIDE section 8.
- `README.md` describes every function of 0.3.0 and has a map of the documents: a new file in `docs/` or a new command needs its line there, and a new `sh` block its place in `tests/test_guides.py`.
- `-trimpath` in `tests/native_package.py` closes half of an old follow-up: whether the test binaries are now reproducible was not checked.
- Open, P3, not authorized: F8, G3, G5 (`review-mt002.md`); H2 (`review-mt003.md`): Python of the Microsoft Store may redirect files under AppData, where the package works. I1 (same file): the package does not turn off `core.fsmonitor`; look there first if Go tests fail while removing their folders.

## 2026-12-31 Native Windows run of 0.3.0

- Done by the owner at `de59a02`, on amd64: PARTIAL, 23 PASS, 0 FAIL, 4 SKIP, 1 NOT_RUN. It answers the "Next" of the section above and the native Windows NOT_RUN of 0.3.0 in the sections before it. Evidence, reasons and what the run does not show: `docs/evidence/WINDOWS-KIT/evidence-windows-20261231.md`.
- H2 and I1 did not appear; they stay open, P3, with the others listed above.
- R1-R5 (`review-windows-20261231.md`, wording of the documents) and the old sentence about Lite in `tests/windows-kit/LEGGIMI.txt`: corrected the same day by a Micro work. What R1 found is still true: Lite with accented branches and folders was not tried on Windows. The zip of the package in the owner's archive keeps the old LEGGIMI.txt.
- Nothing is ready. Not authorized: push, release, M4, M5, Gatling cutover, the follow-ups. NOT_RUN for 0.3.0: macOS, arm64, and on Windows what the evidence file lists under "What this run does not show".
- Open, P3, not authorized: S1 (`review-windows-wording.md`): the package replaces the global Git configuration of the user, not the one of the system; the evidence file does not say it.

## 2027-01-01 Release 0.3.0

- The owner approved push of `main`, tag `v0.3.0` and GitHub release (Micro plan `5ecb26707f65`, `docs/evidence/RELEASE-0.3.0/request.md`). This supersedes "not authorized: push, release" above for 0.3.0 only.
- Published on 2027-01-01: `origin/main` and the tag `v0.3.0` on `ec8b530`, release with four files, the latest. Commits, hashes, recipe and what went differently from the plan: `docs/evidence/RELEASE-0.3.0/evidence.md`.
- Open, P3, not authorized: U2 in the operating guide (update everybody before committing what `init --apply` changes), U1 and U3 in the skills guide (`docs/evidence/RELEASE-0.3.0/findings-mt001-round2.json`). The published notes already say U1 and U2.
- In zsh, write `${H}:refs/...`, not `$H:refs/...`, and never filter the output of a push without `pipefail`.
- Published commits and tags are never rewritten. D004 (license) is still open.
- Not authorized: any other push or release, M4, M5, Gatling cutover, the P3 follow-ups.
