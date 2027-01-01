# Axiom Skills — Guide

A skill tells an agent *how* to do one kind of work: implement a task, review it, run a retrospective. Axiom decides *whether* it may: authorization, status, evidence, review level and gates stay in the tracker and in the core. A skill never replaces a check.

Skills are built into the `axiom` binary. They need no network, no plugin and no particular agent. Full contracts and exit codes: [CLI-CONTRACTS.md](CLI-CONTRACTS.md), sections "Skills" and following. In the commands below `N` is the `revision` printed by `axiom status` (by `axiom --micro status` for the commands with `--micro`), `F` a fingerprint printed by the command before, `C` the `claim_id` returned by `claim`, `SHA` a commit. Every command of this guide is run by `tests/test_guides.py`.

## 1. What is included

| Skill | Role | Used for |
|---|---|---|
| `implement-go`, `review-go` | implement, review | Go projects |
| `implement-generic`, `review-generic` | implement, review | any other stack |
| `milestone-retrospective` | retrospective | every closed milestone |
| `implement-task`, `review-task` | bases | the mandatory rules; used only through the others |

## 2. Use

Nothing to install: ask which skill a task needs and print it.

```sh
axiom skills validate
axiom skills resolve --task APP-001 --role implement
axiom skills resolve --task APP-001 --role implement --markdown
```

`resolve` looks at the task, the stack of the project and the review level, and answers with the skill, its version and hash. An agent of any kind can follow the text printed by `--markdown`.

Agents that load skills from files (Codex reads `.agents/skills`, Claude Code `.claude/skills`) can have them compiled in the repository. Preview, then apply and commit:

```sh
axiom skills compile
axiom skills compile --apply
axiom doctor
git add .agents .claude .axiom/skills.manifest.json && git commit -m "compile axiom skills"
```

The copy for Claude Code is written when the project uses the `claude` adapter (`axiom init --apply --integration-branch main --adapters claude`; without `.axiom/config.toml`, `axiom skills compile --adapters claude --apply`). Compiled files are generated: do not edit them. An edited one is kept, and its new version goes to `.axiom/proposals/`.

## 3. Customize and extend

A project skill is one file, `.axiom/skills/<id>/SKILL.src.md`: a JSON header between `---` lines, then sections. Each section has a kind and an id:

- `final`: a rule of the skill; who extends it cannot change it;
- `default`: who extends it may replace it by writing a section with the same id;
- `abstract`: who extends it must write it.

The mandatory rules (claim, scope, evidence, independence of the review...) are `final` in `implement-task` and `review-task`. Every skill of those roles descends from them, so no customization can remove them.

**Change what a built-in skill says.** Extend it, for the same stack. A project skill wins over the built-in one. This one replaces the checks of `implement-go` and keeps everything else:

```markdown
---
{
  "id": "implement-go-team",
  "version": "1.0.0",
  "description": "Implement one task in our Go service.",
  "stack": "go",
  "extends": "implement-go"
}
---
## default: Checks {#checks}

1. `make lint` and `make test`.
2. `go test -race ./...` before submitting.
```

**Add a specialization.** Extend the generic skill and name the stack (`go`, `rust`, `node`, `php`, `python` are detected). `capabilities` are programs that must be on PATH:

```markdown
---
{
  "id": "implement-python",
  "version": "1.0.0",
  "description": "Implement one task in our Python package.",
  "stack": "python",
  "extends": "implement-generic",
  "capabilities": ["git", "python3"]
}
---
## default: Checks {#checks}

1. `python3 -m unittest` on the changed modules, then on everything.
2. Type hints on public functions.
```

Then check, look at what is chosen now, and compile again if you use compiled files:

```sh
axiom skills validate
axiom skills resolve --task APP-001 --role implement
axiom skills compile --apply
git add .axiom/skills .agents .claude .axiom/skills.manifest.json && git commit -m "python skill"
```

Raise `version` when you change a skill. An omitted list of the header is inherited; a declared one must contain everything the parent declares. `validate` explains every refusal with a code.

## 4. Fallbacks and refusals

Axiom never lowers a requirement silently:

- **No skill for the stack:** the generic one is used, with `"fallback": true` and the reason. Refuse it instead with `--require-specialization`.
- **Missing program, unsupported review level, two project skills for the same role and stack:** nothing is resolved, exit 5 with the reason.
- **Something that is not a program on PATH**, such as a browser the agent controls: declare it with `--capability`. Axiom records what you declare, it does not verify it.

```sh
axiom skills resolve --task APP-001 --role review
axiom skills resolve --task APP-001 --role review --require-specialization   # exit 5
axiom skills resolve --task APP-001 --role review --capability browser
```

An agent that is refused blocks the task with the reason and goes on with another one.

## 5. Bind the plan to its skills

The decisions in the rest of this guide are for a person: write your name in `authorized_people`, next to `authorized_milestones` in `tasks.json`, and commit it. The field is there, empty, in a new project; add it to one made before 0.3.0. The name must not be one that an agent uses to work. No command changes the list and no agent should: until your name is there, these decisions are refused.

```json
"authorized_people": ["ada"]
```

Optional. A lock binds each unfinished task to the exact skills, version and hash, that the owner approved. If one changes, or a fallback would take its place, Axiom refuses to go on until the owner approves again.

```sh
axiom skills lock
axiom skills lock --apply --expect-revision N --by ada --fingerprint F
```

The first command prints the lock and its fingerprint: the owner reads it and gives the fingerprint back. An agent never approves in the name of the owner. To demand a specialization for a task, or to give it another stack:

```sh
axiom skills lock --task APP-001=python,required   # exit 5
axiom skills lock --task APP-001=none
```

The first is refused here because there is no `review` skill for Python: `required` applies to both roles.

A Micro work has the same commands with `--micro`. There the lock is part of the plan, and the approval of the plan covers it:

```sh
axiom --micro skills resolve --task MT-001 --role implement
axiom --micro skills lock
axiom --micro skills lock --apply --expect-revision N
```

## 6. Autonomous and adaptive runs

Without a run nothing changes: agents work as the protocol says. A run delegates more, within limits that you approve. Asking an agent to start is not an authorization.

| Mode | The agent | Retrospectives | Needs |
|---|---|---|---|
| `SUPERVISED` | asks before each task | you choose | development authorization |
| `AUTOPILOT` | goes on alone within the scope | a team of agents votes; milestones already running keep their rules | development authorization |
| `ADAPTIVE_AUTOPILOT` | the same | the team may also change the review level of tasks in running milestones | development and process authorizations |

**Authorize.** Without `--by` and `--fingerprint` the command records nothing and prints the proposal. You read it and approve its fingerprint:

```sh
axiom run authorize --kind development --agent agent --milestone M1 --milestone M2 --mode AUTOPILOT --mode ADAPTIVE_AUTOPILOT --expires 2099-01-31T18:00:00Z
axiom run authorize --kind development --agent agent --milestone M1 --milestone M2 --mode AUTOPILOT --mode ADAPTIVE_AUTOPILOT --expires 2099-01-31T18:00:00Z --by ada --fingerprint F --expect-revision N
axiom run authorize --kind process --agent agent --milestone M1 --milestone M2 --change review_recalibration --class docs/low --criterion 'findings.gate_only<=0'
axiom run authorize --kind process --agent agent --milestone M1 --milestone M2 --change review_recalibration --class docs/low --criterion 'findings.gate_only<=0' --by ada --fingerprint F --expect-revision N
```

The scope can only be part of `authorized_milestones`. The two authorizations are separate: the second is needed only for `ADAPTIVE_AUTOPILOT`, and says which class of tasks (`category/risk`) may change and what the measures must show.

**Start and resume.** The state is in `tasks.json`: a new session starts from `status`.

```sh
axiom run start --agent agent --mode ADAPTIVE_AUTOPILOT --authorization A1 --process-authorization A2 --expect-revision N
axiom run status
axiom run stop --by ada --reason "pause" --expect-revision N
axiom run resume --agent agent --expect-revision N
```

**Take it back.** `stop` is a pause that the agent may resume. `revoke` withdraws the authorization, and only a person can end the run (section 9).

Names are declared, and recorded as `"identity": "declared"`. Axiom refuses who works on the project (agents, the coordinator, the owners of open tasks) and any name you have not listed in `authorized_people`, but cannot recognize an agent that signs as you: the record stays in Git, where you can check it. The approval of a Micro plan is the exception: `.axiom/tasks.json` is not in Git, and its record (`approval`) is only there.

## 7. Work on a task

```sh
axiom claim APP-001 --owner agent --branch work/app-001 --expect-revision N
axiom measure start APP-001 --phase implementation
axiom measure end APP-001 --phase implementation --tokens 12000
axiom submit APP-001 --claim C --head SHA --evidence APP-001-AC01:docs/evidence/APP-001.md:PASS:unit-test --expect-revision N
axiom review APP-001 --reviewer reviewer-1 --result APPROVED --summary "checked" --head SHA --findings findings.json --expect-revision N
axiom done APP-001 --integrated SHA --expect-revision N
```

With a lock, `claim` records the skills of both roles. `measure` marks the phases (`implementation`, `verification`, `review`): without it, times are reported as missing. The evidence type is mandatory when the criterion declares `evidence_type`. `findings.json` is a list such as `[{"id": "F1", "severity": "P3", "blocking": false, "category": "documentation", "phase": "implementation", "summary": "..."}]`; the retrospective counts them.

The reviewer is another agent with fresh context, and uses the skill of role `review`.

## 8. The retrospective of a milestone

It is on in new projects. In an existing one add `"retrospective": {}` to `execution_policy` of `tasks.json`. Before the gate you can already look at the data:

```sh
axiom retrospective plan --milestone M1
axiom retrospective check --milestone M1 --interim   # exit 5
```

The check fails until the agent has written its part. When `done` closes the gate, Axiom writes the final draft in `.axiom/retrospectives/M1.json` and the agent runs the skill at once. Missing data are reported as missing, never as zero. From then on no new milestone and no new Micro plan starts until every proposal has a decision; milestones already running go on.

```sh
axiom done APP-002 --integrated SHA --expect-revision N
axiom skills resolve --task APP-002 --role retrospective --markdown
axiom retrospective check --milestone M1
axiom retrospective record --milestone M1 --by agent --expect-revision N
git add tasks.json .axiom/journal.jsonl .axiom/retrospectives && git commit -m "retrospective of M1"
```

Commit the journal and the retrospectives together with `tasks.json`: without them a clone has neither the plan nor the measures.

Each proposal is a choice between options: `keep` the current rules, what is `proposed`, its alternatives.

**In an autopilot run a team votes.** Axiom gives an id to each agent, and the last vote decides. You choose the size of the team (3 if you say nothing) and the rule: `plurality` (the default), `majority` or `unanimity`. Both hold from the next team on.

```sh
axiom retrospective config --max-agents 5 --rule majority --by ada --expect-revision N
axiom retrospective convene --milestone M1 --agent agent --expect-revision N
axiom retrospective vote --milestone M1 --change CH-1 --agent ID --option proposed --reason "reviews of this class found nothing" --expect-revision N
```

A team cannot adopt what touches gates, mandatory checks, acceptance criteria or scope: that waits for you, and holds nothing. Without a winner the current rules stay.

**You can step in until the last vote, and without an autopilot run the choice is always yours.** From your first choice, the ones left in that retrospective are yours too. Pick an option, write another one, or put it off:

```sh
axiom retrospective choose --milestone M1 --change CH-2 --new "one shared checklist for reviews" --by ada --reason "simpler" --expect-revision N
axiom retrospective choose --milestone M1 --change CH-3 --postpone --by ada --reason "wait for M2" --expect-revision N
axiom retrospective choose --milestone M1 --change CH-3 --option keep --by ada --reason "not needed" --expect-revision N
```

**Undo.** Axiom itself carries out one kind of change: the review level, DEEP or STANDARD, of named tasks never started. `rollback` gives back the previous level to those that have not started since. Any other choice is a rule that you and the agents follow.

```sh
axiom retrospective rollback C1 --by ada --reason "defects at the gate" --expect-revision N
```

## 9. End a run

```sh
axiom run revoke A1 --by ada --reason "milestone finished" --expect-revision N
axiom run stop --end --by ada --reason "milestone finished" --expect-revision N
```

## 10. Verify, and move to a new version

```sh
axiom validate
axiom skills validate
axiom skills compile
axiom doctor
```

`doctor` reports compiled files that changed or are missing, a lock that is not current and wrong evidence. When a new version of Axiom changes a built-in skill: `axiom skills compile --apply` updates the files you have not edited, your project skills stay as they are, and a lock needs the approval of the new fingerprint.

## 11. Limits

- Axiom starts no agent. Who coordinates starts reviewers and voters.
- Names (also those of `authorized_people`), tokens, capabilities given with `--capability`, evidence types and what an option touches are declared: Axiom records them and cannot prove them.
- The only specialization included is Go. Skills are local files: there is no marketplace.
- Axiom 0.2.2 and earlier cannot read a backlog with any field that is new in 0.3.0: `authorized_people` (even empty), a lock, `retrospective`, runs, the type of a criterion or of evidence, findings given with `review --findings`, `category` or `risk` of a task. A project created with 0.3.0 has the first and the third from the start. Axiom Lite refuses to write a backlog with people, a lock, runs, types, findings, or a retrospective that is due or has proposals, and to approve a Micro plan next to a backlog with `authorized_people` or runs.
- Axiom 0.2.2 does not look at the backlog when it approves a Micro plan: it still does so for any name. This version does not accept such an approval next to a list of people: the plan needs a new one from a person of the list. 0.2.2 cannot read a plan approved that way, so do not use the two versions on the same Micro work.
