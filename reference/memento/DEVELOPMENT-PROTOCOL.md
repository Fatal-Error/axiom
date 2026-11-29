# Memento 2.0 — Development protocol v2

Adopted 26 November 2026 ([ADR-012, ADR-013](DECISIONS.md)). Replaces the v1 multi-agent procedure, which used one coordinator, one worker and one reviewer per task, each in its own worktree. The architecture, requirements, 75 tasks, dependencies, acceptance criteria, gates M0–M8, compatibility and security requirements, and all recorded state and evidence are unchanged. MEM-001 to MEM-004 were completed under v1, and their records remain valid.

Goal: the same guarantees with fewer agents, sessions, commits and document reads. A deterministic script, [`scripts/tasks.py`](../scripts/tasks.py), enforces the rules below. When this text and the script disagree, stop and reconcile them. Do not work around the script.

## 1. Execution modes

Every task that is not DONE has an `execution_mode`, a `mode_rationale` and a `review_block` in `tasks.json`.

| | FAST | STANDARD (default) | DEEP |
|---|---|---|---|
| Use for | mechanical or read-only work with no data, secret, policy, legacy-semantics or remote-effect risk | ordinary implementation and audit work verified by tests and fixtures | secrets, policy/trust, real installations, destructive Git, remote-mutation recovery, legacy code execution, MCP policy, beta, every gate |
| Agents | one | one | one implementer; up to two subagents with explicit scope (a focused helper and the independent reviewer) |
| Branch | commit directly on `2.x` | one local branch per review block, `memento2/<block>` in lowercase, in the main checkout | as STANDARD; a separate worktree only per §4 |
| Reading budget (§6) | brief + files touched | + cited roadmap section, evidence READMEs of dependencies | + related ADRs, compatibility rows, full legacy sources in scope |
| Review before DONE | self-verification by scripted checks; independently audited by the milestone gate | independent **cumulative** review of the whole block | independent **deep** review of the exact head: repeat checks, adversarial safety and recovery pass |
| Review type in `tasks.json` | `self` (result `SELF_VERIFIED`) | `block` or `deep` | `deep` |

Rules:

- A gate is always DEEP and alone in its review block. The gate review audits every task in the milestone, including FAST tasks, against the DoD milestone row.
- Raise the mode (FAST→STANDARD→DEEP) as soon as the actual change reaches a DEEP area or a shared contract that was not in the plan. Lowering a mode requires an entry in the exception log of [DECISIONS](DECISIONS.md). A mode change is a coordinator edit to `tasks.json` followed by `tasks.py validate`.
- A block containing a DEEP task gets a deep review for that task. A STANDARD task in the same block can be reviewed in that same session.
- Assignments are in `tasks.json`: 3 FAST, 46 STANDARD and 27 DEEP (M5.1 added 27 Nov 2026). The M9 assignments are provisional because M9 is not authorized.

## 2. Roles

| Role | Who by default | Boundary |
|---|---|---|
| Coordinator + implementer | the single working agent (Codex or Claude Code session) | sole writer of `tasks.json`, PROGRESS, DECISIONS and the matrix; never marks unverified work DONE |
| Independent reviewer | a separate session with fresh context: preferably the *other* subscription (Codex ↔ Claude Code), otherwise a fresh-context subagent | must not be the owner; receives diff, criteria and commands, not the implementer's conclusions; can reject |
| Product owner / operator | human | product semantics, exceptions, real data/credentials, scope, release (§8) |

One coordinator at a time. Without an available independent reviewer, tasks stay in REVIEW. Never present a self-review as independent.

## 3. States, readiness and DONE

`TODO → IN_PROGRESS → REVIEW → DONE`; `IN_PROGRESS|REVIEW → BLOCKED`; `REVIEW → IN_PROGRESS` (changes requested); `BLOCKED → TODO`; `IN_PROGRESS → TODO` (release after reconciliation); `DONE → TODO` (regression reopen). There is no SKIPPED state.

| Transition | Command | Script guard |
|---|---|---|
| claim | `tasks.py claim ID --owner WHO` | task ready (below); new `claim_id`, `attempt+1`, `base_sha`=HEAD, branch |
| submit | `tasks.py submit ID --head SHA --evidence AC ARTIFACT PASS\|FAIL\|NOT_RUN …` | head descends from base; artifacts exist; every criterion has evidence |
| review | `tasks.py review ID… --reviewer R --result APPROVED\|CHANGES_REQUESTED --summary S` | reviewer ≠ owner; review type allowed for mode; bound to the submitted head |
| done | `tasks.py done ID… --integrated SHA` | dependencies DONE; PASS evidence per criterion; head contained in integrated SHA on current branch; mandatory review approved for that head (FAST: self record); a gate closes only when no task of its milestone is IN_PROGRESS/REVIEW |
| block / unblock | `tasks.py block ID --reason R --unblock U [--continue-with W]` / `unblock ID --reason` | blocker recorded with owner and unblock condition |
| release / reopen | `tasks.py release\|reopen ID --reason` | dependents must be TODO or BLOCKED first; previous attempt archived in `previous_attempts` |

**Ready:** TODO, authorized milestone (M0–M8), every dependency DONE. **Provisionally ready:** the same, except that dependencies not yet DONE are in REVIEW in the *same* review block. This lets a block proceed sequentially before its single cumulative review. A FAST task never starts provisionally. At most `max_open_blocks` (1) review blocks can have IN_PROGRESS/REVIEW tasks at the same time. Raising the limit is a recorded coordinator decision.

**DONE** means: required review approved on the exact head, integration on `2.x` verified, every dependency DONE. A task whose mandatory review is pending stays in REVIEW whatever the state of the rest of the block. A new commit to a task invalidates its review and requires a new submit and review. Ranking: P0, then P1, then P2; then milestone; then ID. M9 needs separate authorization. Open decisions are linked through `tasks.py brief`. Investigation can proceed, but finalization cannot assume an unapproved answer.

Every write holds an exclusive lock (`.git/memento-tasks.lock`), re-validates the whole file, increments `revision` once and replaces the file atomically. `--expect-revision N` adds compare-and-set for external automation.

## 4. Task loop (sequential default)

1. `git status --short --branch`; `python3 scripts/tasks.py status`. Reconcile any IN_PROGRESS/REVIEW task first (§7).
2. `python3 scripts/tasks.py brief ID` gives the spec, criteria, dependency states, linked decisions and compatibility rows. Plan small: criteria → checks.
3. Branch: FAST on `2.x`. STANDARD/DEEP: `git switch -c memento2/<block>` from `2.x` once per block, then stay on it. Use a separate worktree only if two blocks truly run in parallel or the main checkout holds user changes that must not be touched.
4. `tasks.py claim ID --owner <agent>`. Implement only the task scope. Store evidence under `docs/evidence/MEM-NNN/`. Name repeatable checks `verify-*.py` or `*smoke*.{sh,py}` so that `verify.py` discovers them.
5. `python3 scripts/verify.py --evidence MEM-NNN` (add `--rust` once a Cargo workspace exists, plus the task-specific tests). Output is one line per check, with logs only on failure.
6. One content commit for the task, then `tasks.py submit ID --head HEAD --evidence …`. Continue with the next task of the block (provisional start), or request review when the block is complete.
7. Review: give the reviewer `tasks.py brief <BLOCK>`, the range it prints, and the verify commands. The reviewer reads the diff and criteria, reruns the checks and records `tasks.py review …`. With CHANGES_REQUESTED, fix on the block branch, commit, resubmit and re-review the affected tasks. A rejection or resubmission clears the reviews of every same-block task that depends on it, directly or transitively (`tasks.py` does this and reports them). Those tasks must be re-evaluated against the reworked dependency, and reworked if needed, before a new approval.
8. Integrate: `git switch 2.x && git merge --ff-only memento2/<block>`; rerun `verify.py --evidence <block tasks>` on `2.x`; `tasks.py done <block tasks> --integrated HEAD`; closure commit (§5). FAST: verify on `2.x`, then `done`.
9. After two materially unsuccessful repair attempts, reassess the cause, split the work or `block` with evidence. Never hide a failure, and never weaken a test to pass.

## 5. Commits

- **Per task:** one content commit, `<type>(MEM-NNN): <summary>`, containing code, tests, evidence and docs. State edits from `claim` and the previous `submit` are committed together with it. They are not committed separately.
- **Per block:** one closure commit on `2.x`, `chore(<BLOCK>): record review and DONE`, containing the review records, DONE transitions, compatibility/decision updates and the PROGRESS entry.
- Admin-only commits are allowed only for block closure, a session handoff with uncommitted state, or recording a BLOCKED task. No claim, submit or merge commits: merges are fast-forward only. No push, PR, tag or release without explicit authorization.

## 6. Reading budget

Always: `AGENTS.md` (Claude Code: also `CLAUDE.md`), `tasks.py status`, `tasks.py brief ID`. Then read only what the task needs:

| Area | Roadmap section ([roadmap](MEMENTO-2-TECHNICAL-ROADMAP.md)) |
|---|---|
| M0 audit, compatibility | §2, §16 |
| M1 registry, config, storage, policy | §5, §6, §11 |
| M2 migration | §13 |
| M3 providers, Git | §8 |
| M4 workflow | §7 |
| M5 MCP | §10 |
| M5.1 technology upgrade | §3, §8, §10, §15 |
| M6 CLI/TUI | §9 |
| M7 plugins, bridge | §12 |
| M8 testing, release | §14, §15 |

Locate a section with `grep -n '^## ' docs/MEMENTO-2-TECHNICAL-ROADMAP.md`, then read only that range. From the [DoD](DEFINITION-OF-DONE.md), read the universal gate and the relevant profile row. Do not read the whole backlog Markdown, the whole roadmap, all evidence or the PROGRESS history. Read this protocol in full only when changing the process. Prefer `git diff --stat`, `grep -n` and `sed -n` ranges over whole files, and never paste long logs into context.

## 7. Quota, handoff and restart

- Use only the existing Codex and Claude Code subscriptions. No API keys and no paid API credits. Spend independent review where it buys safety (STANDARD block, DEEP, gates), preferably on the other subscription, so that each review is cross-model and the load is spread.
- Reasoning effort follows the mode: FAST low, STANDARD medium, DEEP high. A subagent's context is a cost: brief it with the task ID, the block range and the commands, not with document dumps.
- Stop only at a transition boundary. When quota runs low, finish or `release` the current step and write the handoff.

**Handoff.** Replace the "Current state" table in [PROGRESS](PROGRESS.md) with fresh `tasks.py status` figures and append at most eight lines:

```text
### <UTC date> <block or session> — <outcome>
Tasks: MEM-NNN <status> …            Mode/block: …
Branch: <branch> <base>..<head>; integrated <sha or none>
Checks: scripts/verify.py … → N/N PASS (failures + log hint)
Review: <reviewer, session/tool> <type> <result> | pending
Decisions/compat: <ADR/D/CMP ids or none>
Uncommitted state: <none | what and why>
Next: <tasks.py ready top or blocker + unblock condition>
```

**Restart.** Trust the repository over recollection: run `git status`, `tasks.py validate` and `tasks.py status`. An IN_PROGRESS claim left by an ended session can continue only if its branch and working tree match the claim. Otherwise `release` it and claim it again. A REVIEW task keeps its head only if that commit exists unchanged. Never assume that another agent or a background process is still running.

## 8. Approval and escalation

Ordinary technical choices inside approved requirements are autonomous; record consequential ones as ADRs. Human approval is needed for product semantics that cannot be inferred from the baseline, deviations from supported legacy behavior, data/security policy changes outside the requirements, real credentials or environment access, scope changes, beta with real installations, and release or publication. MEM-007 records the baseline and contract sign-off; MEM-095 cannot publish without explicit release approval. Silence is not approval. Escalate with `task | question | evidence | options + recommendation | impact | what can continue`, recorded in PROGRESS. Do not claim that a message was sent through a channel that is not connected.

## 9. External orchestrators

`tasks.py ready` is the read-only selection function. `claim`, `submit`, `review` and `done` are the only supported state writers. An adapter must also provide process isolation, permissions, cancellation, durable logs, bounded retries and real review/merge steps before running unattended. It must never run two coordinators, because the file lock is local to one machine. No scheduler, notification channel or agent worker is installed by this repository.
