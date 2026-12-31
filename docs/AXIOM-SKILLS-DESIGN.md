# Axiom Skills — design of milestone M7

Status: authorized by the owner on 2026-12-30 (D013), as planned at commit `329a120`. Requirements and acceptance criteria are in `docs/AXIOM-TASKS.md` (M7); this document explains the choices. How to use the result: `docs/SKILLS-GUIDE.md`.

Agents change. Rules remain. Skills describe *how* to work; the Go core keeps deciding *whether* a transition is allowed. No scheduler, no agent launcher, no network, no new dependency (stdlib only). Nothing is taken from DEFT: no code, no dependency.

## What exists and is reused

| Need | Already in Axiom | M7 change |
|---|---|---|
| Plan approval | Micro fingerprint (request, policy, plan fields); Macro `authorized_milestones` and baseline SHA-256 | skill lock stored inside `execution_policy`, so the Micro fingerprint covers it with no format change |
| Non-destructive generation | `internal/project` plan/apply: manifest, hashes, proposals, backup, journal, rollback | same engine, second manifest |
| Evidence | one result per criterion, exact head, SHA-256 for local Micro evidence | optional type |
| Review | independence, allowed kinds per mode, head match | optional structured findings |
| Task brief | `axiom brief` | adds the resolved skills and expected evidence |
| Checks | `axiom verify` profiles with approval and durations | reused, not duplicated |
| Process data | `claimed_at`, `reviewed_at`, `previous_attempts`, Micro `events.jsonl`, Git history of `tasks.json` | Macro journal and explicit phase measurements |

Measured on this repository before M7: 99 committed snapshots of `tasks.json` give 98 distinct revisions out of 168 and 9 `CHANGES_REQUESTED` rounds. Review start, token use and finding severity are not recorded in structured form: the retrospective must report them as missing.

## Skills

**Source.** One Markdown file, `SKILL.src.md`, with a JSON object as front matter (strict decoding, unknown keys refused) and sections marked by kind: `## final: Title {#id}`, `## abstract: ...`, `## default: ...`. Built-in skills are embedded in the binary; project skills live in `.axiom/skills/<id>/`. A project skill cannot reuse a built-in id: it extends it.

**Front matter.** `id`, `version`, `description`, `purpose`, `role` (`implement`, `review`, `retrospective`), `stack`, `extends`, `requires`, `inputs`, `outputs`, `prerequisites`, `capabilities`, `evidence`, `review_levels`.

**Inheritance.** Single parent, any depth. `final` sections cannot be redefined or removed; `abstract` ones must be filled before a skill can be resolved; `default` ones can be replaced. A child can add requirements, never drop them. Cycles in `extends` or `requires` are errors.

**Compilation.** Deterministic: ordinary `SKILL.md` files under `.agents/skills/<id>/`, and also under `.claude/skills/<id>/` when that adapter is selected. An adapter is only an output location; it carries no rules. `.axiom/skills.manifest.json` records id, version, origin, source hash and output hash. Foreign and customized files are kept and the new version is written as a proposal, as `axiom init` does.

**Resolution.** Input: task, role, stack (from the plan, otherwise from the configured or detected stacks). Result: the specialization, or the generic skill with the reason for the fallback. It stops with exit 5 when the plan requires a specialization that is missing, a capability is missing, or the skill does not support the task's review level. The level always comes from the plan; a skill cannot lower it. `claim` makes the same check, so a task that cannot be resolved does not start.

## Contracts

`TaskBrief -> ChangeSet -> EvidenceBundle -> ReviewVerdict -> transition`. These are typed views of data the tracker already holds, not new stores. `skills validate` checks before execution that each input of a step is an output of an earlier one, and that the evidence types a task requires can be produced by its skill. Criteria can declare `evidence_type` (`unit-test`, `integration-test`, `e2e`, `browser`, `static-analysis`, `build`, `inspection`, `document`): a PASS of another type is refused. A correct format does not prove that the evidence is true: exact heads, committed artifacts and independent review stay mandatory.

**Lock.** `execution_policy.skills` holds the version and hash of each skill and of the workflow, plus, per task, the stack and `required` flags and the skills approved for it while it is unfinished. A task added later cannot be claimed until a new lock. If a locked skill used by an unfinished task changes, writes stop until a new approval: the plan fingerprint in Micro, `axiom skills lock --fingerprint` in Macro. DONE tasks are not affected. A tracker without the lock behaves as today.

## Process measurement and retrospective

- Every Macro write by the Go CLI appends an event to `.axiom/journal.jsonl` (versioned) before `tasks.json` is replaced, as Micro does. `axiom measure` records start and end of implementation, verification and review, with optional tokens.
- `axiom retrospective plan --milestone M` computes metrics from the journal and, where it has no data, from the Git history of `tasks.json`. Each metric has a source, a sample size and a coverage; missing data is `null` with a reason, never zero.
- The result is a `ProcessImprovementPlan` (JSON): bottlenecks linked to metrics, proposed changes, current and proposed configuration, risks, quality impact, acceptance metrics, rollback. The agent running the skill completes causes and rationale; `retrospective check` recomputes the metrics and refuses altered values, or causes that cite missing ones.
- Each draft is recorded in the journal with the SHA-256 of its measured part. `check` compares the plan with that record, not with what the plan says of itself (product owner, 2026-12-30).
- The retrospective starts by itself. When `done` closes a milestone gate, the core computes the metrics, writes the draft plan and marks the retrospective as due in `status`, `ready` and `handoff`. The protocol requires the coordinator to run the skill immediately, in every run mode and without asking.
- Axiom starts no agent: if the session ends first, the due retrospective is the first thing the next session finds, and no new plan starts until it is recorded (D014). If the draft fails, the closure stands and the retrospective stays due.
- State: `execution_policy.retrospective` with `due`, `recorded`, `reopened` and the settings of the team; its presence enables the feature. The Lite tracker keeps working in such a project, but closes no gate and writes nothing while a retrospective is due.
- On by default for new projects and enabled in this repository; existing projects opt in. A Micro work has no retrospective of its own, but a new Micro plan is not approved while a Macro one is due. Running it is automatic; who chooses follows the run mode. New plans wait until every proposal has a decision; running plans never wait.

## Runs and controlled self-correction

- Two separate authorizations: *development* (milestones, modes) and *process* (allowed changes, limits, criteria). Each is approved by fingerprint, recorded, revocable and optionally expiring. Neither widens `authorized_milestones`.
- Run modes: `SUPERVISED`, `AUTOPILOT`, `ADAPTIVE_AUTOPILOT` (needs both authorizations). One active run per project; state and history in `tasks.json` under the usual lock and revision check. While a run is open, claims outside its scope are refused, and all of them when it is stopped or its authorization is no longer valid: its agent can resume it or replace it with a new run within a valid authorization, and only a person gives back the claims without a run. Who decides as a person is listed by the owner in `authorized_people`, not inferred from being absent among the agents; who works here never decides, even if listed; the identity is recorded as declared (D019). An authorization is bound to the requirements baseline it was given for. A run starts no agent.
- A retrospective ends with choices between options (D015): keep the current rules, what is proposed, its alternatives, or a new option written by a person. Without a run, or in a SUPERVISED one, a person chooses. In an autopilot run a team of `max_agents` agents votes, each with an id made by Axiom, for the good of the project. The rule is plurality, absolute majority or unanimity. A person can step in until the last vote, and then makes the choices left. That choice binds the teams within the same retrospective; a later milestone starts from new data (D016).
- A team may adopt any change except those to gates, mandatory checks, acceptance criteria and scope. Options declare what they touch, and what is not declared needs a person. The vote of a team does not close such a proposal: it stays postponed for the person. Milestones already running keep their rules (D014): only the process authorization of an adaptive run, with its classes and criteria, lets a team change their tasks.
- Axiom carries out one change: a review recalibration between DEEP and STANDARD for named tasks of a category and risk class. Gates, claimed tasks and closed tasks are excluded, whoever chooses. Any other change is adopted as a rule, and work on it follows the normal tasks and reviews.
- Each decision has an id, who chose, the run, the authorization, every vote, before and after values, the reason and the metrics, and can be rolled back. What is proposed is copied in `tasks.json` when the retrospective is recorded.
- Runs and automatic changes are Macro only: a Micro mode change alters the approved fingerprint and always needs the user.

## Compatibility

- All new `tasks.json` fields are optional and omitted when unused: existing fingerprints do not change. Axiom 0.2.2 and earlier refuse a tracker that uses them (strict decoding) instead of ignoring them.
- The Lite tracker (`scripts/tasks.py`) gets one check: it refuses to write a tracker that uses the new governance fields, because it cannot enforce them.
- Micro still works without `axiom init`, with built-in skills.

## Known limits

- Axiom records a declared identity; it cannot prove cryptographically that a person typed an approval. M7 separates approver from agent, requires the fingerprint and keeps an audit trail, but an agent with full shell access that lies about the approver is only detectable, not prevented.
- Token counts are declared by the agent. Metrics are marked as declared or observed.
- M7 was closed without a native Windows run: cross-compilation and `go vet` only. The owner ran 0.3.0 on Windows amd64 on 2026-12-31, with no failure (`docs/evidence/WINDOWS-KIT/evidence-windows-20261231.md`). macOS stays unverified.

## Not included

Marketplace or remote skills, agent plugins, YAML, multiple inheritance, specializations other than Go, automatic changes other than the DEEP/STANDARD recalibration, push and release.
