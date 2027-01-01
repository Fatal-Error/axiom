# Axiom

**Agents change. Rules remain.**

A lightweight, agent-agnostic governance toolkit for AI-assisted software development.

![Version](https://img.shields.io/badge/version-0.3.0-blue)
![Status](https://img.shields.io/badge/status-complete%20for%20internal%20use-brightgreen)
![Go](https://img.shields.io/badge/Go-single%20binary-00ADD8)
![Dependencies](https://img.shields.io/badge/runtime%20dependencies-Git%20only-brightgreen)

## Why Axiom?

AI coding agents can write code, run tests and implement complex features. Switching agents, starting new sessions or losing context makes a project's development process inconsistent.

Axiom keeps the development rules, requirements, task state and verification evidence inside the repository, so they don't depend on the memory of any single agent.

The goal: **make the development process persistent, explicit and independent of the agent executing it.**

**Contents:** [What it provides](#what-axiom-provides) · [Quick start](#quick-start) · [Project structure](#project-structure) · [Development workflow](#development-workflow) · [Who decides](#who-decides) · [Skills](#skills) · [Retrospectives](#retrospectives) · [Autonomous runs](#autonomous-runs) · [Working with AI agents](#working-with-ai-agents) · [Commands](#commands) · [Updating](#updating) · [Project status](#project-status) · [Documentation](#documentation)

## What Axiom provides

- **A single native CLI (`axiom`)** for Linux and Windows. At runtime it needs only Git: no Python, no Go, no network.
- **Project initialization and adoption.** New and existing Git repositories get a consistent structure. Initialization is non-destructive, with a plan you can preview, backups and rollback.
- **Macro mode.** A versioned backlog (`tasks.json`) with milestones, dependencies, acceptance criteria, review blocks and milestone gates.
- **Micro mode.** One request, such as an issue or a user ask, runs as an approved plan of microtasks in `.axiom/`, on the branch you are on when it starts. It respects your Git workflow: no integration branch, no merges into other branches, no push. Several agents can work on it concurrently. A project can adopt Axiom for Micro only (`axiom init --apply --micro`).
- **Safe concurrent writes.**
  - Every tracker write runs under an exclusive lock with compare-and-swap (`--expect-revision`).
  - Each claim has its own fencing token (`--claim`).
  - Files are replaced atomically, including on Windows.
- **Evidence-based completion.**
  - A task closes only with recorded evidence and an independent review at the submitted commit.
  - The work must be integrated on the integration branch (Macro) or on the Micro work's own branch (Micro).
- **Project verification.** Build and test profiles run only after you approve the exact commands, with timeouts and a minimal environment.
- **Skills.** Built-in instructions to implement, review and run retrospectives, for any agent. Projects can extend them. Axiom picks the one for the stack, says when it falls back to the generic one, and refuses to go on when a requirement is missing.
- **Retrospectives.** Every closed milestone gets one, from measured data. Each proposal is a choice between options: yours, or of a team of agents that votes.
- **Autonomous runs.** You delegate milestones to an agent with an authorization that is explicit, recorded and revocable.
- **Decisions of people.** What only a person may decide is accepted only under a name you listed (`authorized_people`), and recorded.
- **Agent interoperability.** `AGENTS.md`, plus adapters for Claude Code (`CLAUDE.md`), Gemini and Copilot. Codex reads `AGENTS.md` directly.

## Quick start

This page shows each function briefly. The step-by-step guides are [docs/OPERATING-GUIDE.md](docs/OPERATING-GUIDE.md) (installation, adoption, Macro, Micro, updates, limitations) and [docs/SKILLS-GUIDE.md](docs/SKILLS-GUIDE.md) (skills, retrospectives, runs). Everything else is in the [map of the documentation](#documentation).

### Requirements

- To run: Git, on Linux or Windows (amd64 or arm64).
- To build from source: a local Go 1.27.4 toolchain and Python 3.

### Install

Download 0.3.0 from its [release page](https://github.com/Fatal-Error/axiom/releases/tag/v0.3.0), or [build it from source](#build-from-source). With the archive for your system (`.tar.gz` for Linux, `.zip` for Windows, each with its `.sha256`), install per user, with no administrator rights:

```sh
sha256sum -c axiom-0.3.0.tar.gz.sha256
tar -xzf axiom-0.3.0.tar.gz
sh axiom-0.3.0/install.sh          # into ${XDG_BIN_HOME:-$HOME/.local/bin}; --prefix DIR to change
axiom version
```

```powershell
Expand-Archive axiom-0.3.0.zip -DestinationPath .
powershell -ExecutionPolicy Bypass -File .\axiom-0.3.0\install.ps1 -AddToPath
axiom version                      # in a new terminal
```

The installers check each binary against `SHA256SUMS` and try it before replacing anything. They never overwrite a file that isn't Axiom. To uninstall, run `sh install.sh --uninstall` or `install.ps1 -Uninstall`.

### Build from source

The build downloads nothing and is reproducible:

```sh
python3 scripts/dist.py --version 0.3.0 --targets linux/amd64,linux/arm64,windows/amd64,windows/arm64 --out dist/axiom-0.3.0
```

Then install from `dist/axiom-0.3.0/` with the same installers.

### Initialize a project

New or existing repositories use the same commands. Preview first, then apply:

```sh
cd /path/to/project                 # a Git repository with at least one commit
axiom init --plan  --integration-branch main --adapters claude
axiom init --apply --integration-branch main --adapters claude
axiom validate && axiom doctor
git add AGENTS.md CLAUDE.md .axiom docs tasks.json && git commit -m "adopt axiom"
```

For Micro mode only, without integration branch and backlog, use these instead:

```sh
cd /path/to/project
axiom init --plan  --micro --adapters claude
axiom init --apply --micro --adapters claude
axiom doctor
git add AGENTS.md CLAUDE.md .axiom docs && git commit -m "adopt axiom"
```

- Application code is never touched.
- Existing files that Axiom would generate, such as your own `AGENTS.md`, are kept. The proposed version goes to `.axiom/proposals/` for you to merge.
- Every write is backed up under `.axiom/backup/` and rolled back on failure.

## Project structure

```text
my-project/
├── AGENTS.md                      # agent instructions (managed)
├── CLAUDE.md                      # Claude Code adapter (managed, optional)
├── tasks.json                     # Macro tracker: live task state
├── .axiom/
│   ├── config.toml                # project settings and verify profiles (managed)
│   ├── manifest.json              # hashes of managed files
│   ├── skills/                    # skills of the project (optional)
│   ├── journal.jsonl              # history of the tracker, for the retrospectives
│   ├── retrospectives/            # one plan per closed milestone
│   └── request.md, tasks.json, …  # current Micro work (ignored by Git)
└── docs/
    ├── TASKS.md                   # requirements and acceptance criteria
    ├── DEVELOPMENT-PROTOCOL.md    # development, review and autonomy rules (managed)
    ├── DEFINITION-OF-DONE.md      # completion conditions (managed)
    ├── DECISIONS.md, PROGRESS.md, HANDOFF.md
    └── evidence/                  # verification evidence
```

Managed files are updated by later `axiom init --apply` runs, unless you have customized them. All other files belong to the project and are never rewritten.

## Development workflow

```mermaid
flowchart LR
    A[TODO] --> B[IN_PROGRESS]
    B --> C[REVIEW]
    C --> D[DONE]
    C -->|Rework| B
    B --> E[BLOCKED]
    E -->|Unblock| A
```

Axiom separates implementation from completion: a task isn't done just because its code is written. In the commands below `N` is the `revision` printed by `axiom status` (`axiom --micro status` in Micro mode), `F` a fingerprint printed by the command before, `C` the `claim_id` returned by `claim`, `SHA` a commit.

1. The owner defines requirements, dependencies and acceptance criteria, authorizes milestones (`authorized_milestones`) and lists [who decides](#who-decides) as a person (`authorized_people`), in `tasks.json`.
2. An agent claims a ready task, implements it on a branch and records evidence, one result per acceptance criterion.
3. An independent reviewer approves the exact submitted commit. The required rigor depends on the task's mode: FAST, STANDARD or DEEP.
4. The work is integrated and the task is closed. Each milestone ends with a DEEP gate.

### Macro mode: the project backlog

```sh
axiom import --format plan --from plan.json [--apply --expect-revision N]   # add tasks: a preview without --apply
# you authorize the milestone in tasks.json and commit it
axiom status | ready | brief APP-001
git switch -c work/app-001
axiom claim  APP-001 --owner agent --branch work/app-001 --expect-revision N
# work, then commit it with its evidence
axiom submit APP-001 --claim C --head SHA --evidence APP-001-AC01:docs/evidence/APP-001.md:PASS --expect-revision N
axiom review APP-001 --reviewer reviewer-1 --result APPROVED --summary "..." --head SHA --expect-revision N
git switch main && git merge --ff-only work/app-001              # commit tasks.json and .axiom/journal.jsonl first
axiom done   APP-001 --integrated SHA --expect-revision N
```

Every write needs `--expect-revision N`; `submit`, `block` and `release` also need `--claim`. A task that cannot go on is given up with `block` or `release`, and a finished one is opened again with `reopen`. Commit `.axiom/journal.jsonl` together with `tasks.json`: it is the history from which the retrospectives are made.

The format of `plan.json` and the whole cycle, step by step: [operating guide, section 4](docs/OPERATING-GUIDE.md#4-macro-use-project-backlog).

### Micro mode: a single request

```sh
git switch -c feature/PROJ-1                             # the branch your Git workflow wants (any branch)
axiom --micro new                                        # draft plan in .axiom/, records the current branch
# the agent writes the request in .axiom/request.md and the microtasks, with a final gate, in .axiom/tasks.json
axiom --micro validate                                   # prints the plan fingerprint F; you read the plan
axiom --micro approve --by you --summary "plan ok" --fingerprint F --expect-revision N
axiom --micro status
```

Approving a plan authorizes all of its microtasks. Changing the plan or the request afterwards stops the work until a new approval. Next to a Macro backlog with `authorized_people`, `--by` must be one of those names, both in the file you have checked out and in the one committed on the work's branch. The approval is then recorded with who gave it; one without that record, such as an approval made by Axiom 0.2.2, is worth nothing until a person of the list approves again. Do not use 0.2.2 and 0.3.0 on the same Micro work.

The work runs on the branch checked out at `new`, recorded in the Micro state: never the Macro integration branch, never a fallback to `main`. Microtasks and the final gate close only with that branch checked out. Axiom never merges or pushes: opening a pull request and integrating into main, develop or release branches is up to you.

Optionally, independent microtasks can run in parallel, one agent per worktree, each on a branch named `micro/<work branch>/<name>` started from the work's branch and merged back only into it (claims on any other branch are refused, even at the same commit):

```sh
git worktree add -b micro/feature/PROJ-1/mt-001 ../wt-mt-001 feature/PROJ-1
axiom --micro claim MT-001 --owner agent-1 --worktree ../wt-mt-001 --root <main checkout> --expect-revision N
```

The lock, compare-and-swap and exclusive claims guarantee one winner per task and no lost writes. A final DEEP gate validates the whole request. Details: [operating guide, section 5](docs/OPERATING-GUIDE.md#5-micro-use-a-single-request).

### Verification and diagnostics

```sh
axiom verify --approve      # approve the detected build/test commands (local, not versioned)
axiom verify                # run them: PASS / FAIL / TIMEOUT / ERROR / NOT_RUN
axiom doctor                # drift, prerequisites, tracker and evidence checks (read-only)
axiom handoff               # resume summary from the real state (read-only); needs the backlog
```

Profiles are detected for Go, Rust, Node, PHP, Python and Compose, and customized in `.axiom/config.toml`.

## Who decides

Some decisions belong to a person: authorizing or ending a run, approving a skill lock or a Micro plan, choosing in a retrospective. Write the names of those people in `tasks.json`, next to `authorized_milestones`, and commit the file:

```json
"authorized_people": ["ada"]
```

The field is there, empty, in a new project; in one made before 0.3.0 you add it. No command changes it, and no agent should. Axiom refuses these decisions under any other name, and under the name of anybody who works on the project: agents, the coordinator, the owners of open tasks. A project without the field approves Micro plans under any name that is not of somebody who works on it; the other decisions need the list.

Names are declared, not verified: Axiom cannot recognize an agent that signs as you. It records each decision, so that you can check it.

## Skills

A skill tells an agent *how* to do one kind of work. Axiom decides *whether* it may, and a skill never replaces a check. They are built into the binary: `implement-go` and `review-go`, `implement-generic` and `review-generic` for the other stacks, `milestone-retrospective`.

```sh
axiom skills resolve --task APP-001 --role implement --markdown   # the instructions for this task, for any agent
axiom skills compile --apply                                      # optional: as files that Codex and Claude Code load
```

- **Your own.** A project extends them with `.axiom/skills/<id>/SKILL.src.md`: other checks, another stack. The mandatory rules cannot be removed. `axiom skills validate` explains every refusal.
- **No silent fallback.** When there is no skill for the stack, Axiom says that it uses the generic one. When a requirement is missing, it refuses with the reason.
- **Lock.** Optionally, each unfinished task is bound to the exact version and hash that you approved:

```sh
axiom skills lock                                                 # prints the lock and its fingerprint
axiom skills lock --apply --expect-revision N --by ada --fingerprint F
```

Details: [skills guide, sections 1-5](docs/SKILLS-GUIDE.md#1-what-is-included).

## Retrospectives

When a milestone gate closes, Axiom drafts a retrospective from what it measured: times, review rounds, findings, tokens when they were declared. Missing data are reported as missing, never as zero. The agent adds causes and proposals, and no new milestone or Micro plan starts until each proposal has a decision. It is on in new projects; in an existing one add `"retrospective": {}` to `execution_policy` in `tasks.json`.

```sh
axiom measure start APP-001 --phase implementation               # optional, for the times of each phase
axiom measure end APP-001 --phase implementation --tokens 12000
# `done` has closed the gate, and the agent has written its part of .axiom/retrospectives/M1.json
axiom retrospective check --milestone M1
axiom retrospective record --milestone M1 --by agent --expect-revision N
axiom retrospective choose --milestone M1 --change CH-3 --option keep --by ada --reason "not needed" --expect-revision N
```

Each proposal is a choice: keep the current rules, take what is proposed or an alternative, write your own, or put it off. You choose. In an autopilot run a team of agents votes instead, and you can step in until the last vote. A team cannot adopt what touches gates, mandatory checks, acceptance criteria or scope.

Details: [skills guide, sections 7 and 8](docs/SKILLS-GUIDE.md#8-the-retrospective-of-a-milestone).

## Autonomous runs

Without a run, agents work as the protocol says. A run delegates more, within limits that you approve:

| Mode | The agent | Retrospectives |
| --- | --- | --- |
| `SUPERVISED` | asks before each task | you choose |
| `AUTOPILOT` | goes on alone within the scope | a team of agents votes; it may change the review level of tasks in milestones not started yet |
| `ADAPTIVE_AUTOPILOT` | the same | with a second authorization, also in milestones already running, for tasks never started |

The authorization names the agent, the milestones, the modes and, if you want, an expiry. The first command records nothing and prints the proposal: you read it and approve its fingerprint with the second.

```sh
axiom run authorize --kind development --agent agent --milestone M1 --mode AUTOPILOT
axiom run authorize --kind development --agent agent --milestone M1 --mode AUTOPILOT --by ada --fingerprint F --expect-revision N
axiom run start --agent agent --mode AUTOPILOT --authorization A1 --expect-revision N
axiom run status
axiom run stop --by ada --reason "pause" --expect-revision N
axiom run resume --agent agent --expect-revision N
axiom run revoke A1 --by ada --reason "milestone finished" --expect-revision N
axiom run stop --end --by ada --reason "milestone finished" --expect-revision N
```

A run is not a program: Axiom records what the agent may do and starts nothing. Details: [skills guide, sections 6 and 9](docs/SKILLS-GUIDE.md#6-autonomous-and-adaptive-runs).

## Working with AI agents

Open the project in Claude Code or Codex and point the agent at the rules. For example:

> Read AGENTS.md and the development protocol. Work through the ready tasks of the authorized milestones as the Autonomy section describes: implement, record evidence, get the independent review when required, integrate, close, and continue until nothing is ready.

For a single request:

> Micro mode for this request: <text or issue key>. Prepare the plan in .axiom/ and show me the fingerprint to approve.

Authorization lives in the tracker. The agent doesn't ask again between tasks or after an interruption, and it stops only for decisions reserved to the owner.

- Claude Code starts a fresh-context sub-agent as the independent reviewer.
- With Codex, run the review in a separate session.

Axiom doesn't launch or orchestrate agents itself. More prompts, and how to change agent or session: [operating guide, section 6](docs/OPERATING-GUIDE.md#6-use-with-claude-code-and-codex).

## Commands

| Command | What it does |
| --- | --- |
| `version` | version, Go version and platform of the binary |
| `detect` | stacks, documents and integration branch found in a repository (read-only) |
| `init` | adopts Axiom in a repository, or updates its managed files |
| `import` | adds a plan to the backlog, or migrates the state of an older tracker |
| `validate` | checks the tracker; in Micro mode prints the fingerprint to approve |
| `status`, `ready`, `brief` | state, tasks that can start, requirements of one task |
| `claim`, `submit`, `review`, `done` | the cycle of a task |
| `block`, `unblock`, `release`, `reopen` | interruptions and rework |
| `new`, `approve` | start and approve a Micro work (with `--micro`) |
| `skills` | `validate`, `resolve`, `compile`, `lock` |
| `measure` | start and end of the phases of a task |
| `retrospective` | `plan`, `check`, `record`, `choose`, `convene`, `vote`, `config`, `rollback` |
| `run` | `authorize`, `start`, `status`, `stop`, `resume`, `revoke` |
| `verify` | runs the approved build and test commands |
| `doctor`, `handoff` | diagnosis and resume summary (read-only) |

`--micro` goes before the command. Data are JSON on standard output, in a versioned envelope; messages go to standard error. Exit codes:

| Code | Meaning |
| --- | --- |
| 0 | ok |
| 1 | error, or invalid state |
| 2 | bad input |
| 3 | conflict, lock or illegal transition; re-read `status` before retrying |
| 4 | Git error |
| 5 | review, evidence, gate or authorization missing |
| 6 | reserved: toolchain or environment missing |

Every option, payload and refusal: [docs/CLI-CONTRACTS.md](docs/CLI-CONTRACTS.md).

## Updating

There is no automatic update.

1. Install the new distribution over the old one, using the same prefix.
2. In each project, run `axiom init --plan`, then `axiom init --apply`. This refreshes the managed files you haven't customized and puts proposals for the others in `.axiom/proposals/`.

A project made by 0.2.2 keeps working as before: skill locks, retrospectives and runs stay off until you ask for them. The only new file is `.axiom/journal.jsonl`, created by the first write to the backlog. Once the backlog has a field that is new in 0.3.0, such as `authorized_people` or the findings of a review, 0.2.2 cannot read it any more: update everybody who works on the project first. What changes and in which order to proceed: [operating guide, section 7](docs/OPERATING-GUIDE.md#7-updating-existing-installations-and-projects).

Projects created with Axiom Lite (`scripts/tasks.py`) keep their `tasks.json`, whose format is compatible. Adopt them with `axiom init` as above.

## Design principles

- **Agent independence:** rules belong to the project, not the model.
- **Explicit state:** task progress and requirements are inspectable.
- **Traceability:** decisions and evidence survive session boundaries.
- **Proportional rigor:** verification and review scale with the risk of the work.
- **Human authority:** authorization, plan approval and requirement changes belong to the owner.
- **Simplicity first:** governance should help teams deliver software, not become a project of its own.

Axiom is a workflow tool, not a security sandbox. Repository instructions guide agents, but can't stop an agent with filesystem access from bypassing them.

## Project status

| Version | State |
| --- | --- |
| 0.2.2 | [previous release](https://github.com/Fatal-Error/axiom/releases/tag/v0.2.2): Macro, Micro, init, import, verify, doctor, handoff, installers |
| 0.3.0 | last [published release](https://github.com/Fatal-Error/axiom/releases/tag/v0.3.0): adds skills, retrospectives, autonomous runs, `authorized_people` and the record of Micro approvals (milestone M7) |

How they were tried:
- **Linux:** end to end with the installed distribution, on new and existing projects, with concurrent microtasks from separate processes.
- **Windows:** 0.3.0 was run natively on amd64 on 2026-12-31 with no failure: installer, Go and end-to-end tests, upgrade from 0.2.2. Skipped: one Go test and three of the old Python tracker that are not made for Windows, and the test on an existing project ([evidence](docs/evidence/WINDOWS-KIT/evidence-windows-20261231.md)). Not tried: `install.ps1 -AddToPath`, a machine without Developer Mode, Smart App Control turned on. No arm64 binary has been run, on any system. `tests/windows_kit.py` builds a package to try a commit there.

Known limitations:
- macOS isn't validated and isn't in the published archives.
- Binaries aren't signed, so Windows Smart App Control may block them.
- Not available: an interactive terminal interface (milestone M4), automatic updates (M5) and plugins.
- The only stack with its own built-in skills is Go.

All residual limitations are listed in the [operating guide](docs/OPERATING-GUIDE.md#8-residual-limitations).

This repository governs its own development with the `axiom` CLI and its skills. The earlier Python edition, Axiom Lite (`axiom.py`, `scripts/tasks.py`), remains available but is superseded.

No license has been chosen yet (D004 in [docs/DECISIONS.md](docs/DECISIONS.md)).

## Documentation

**To use Axiom**

| Document | For | Contents |
| --- | --- | --- |
| [OPERATING-GUIDE](docs/OPERATING-GUIDE.md) | who uses Axiom | installation, adoption, Macro, Micro, agents, updates, limitations |
| [SKILLS-GUIDE](docs/SKILLS-GUIDE.md) | who uses Axiom | skills, lock, runs, measures, retrospectives, limits |
| [CLI-CONTRACTS](docs/CLI-CONTRACTS.md) | who automates it | options, JSON payloads, exit codes and file formats |

**To work on Axiom**

| Document | For | Contents |
| --- | --- | --- |
| [AGENTS.md](AGENTS.md) | agents | instructions for this repository; `CLAUDE.md` and `GEMINI.md` point to it |
| [DEVELOPMENT-PROTOCOL](docs/DEVELOPMENT-PROTOCOL.md) | contributors and agents | cycle, reviews, autonomy, Micro, rules adopted from retrospectives |
| [DEFINITION-OF-DONE](docs/DEFINITION-OF-DONE.md) | contributors and agents | when a task is finished |
| [AXIOM-SPEC](docs/AXIOM-SPEC.md) | contributors | the initial specification: purpose, functions, boundaries; some functions are not built |
| [AXIOM-ARCHITECTURE](docs/AXIOM-ARCHITECTURE.md) | contributors | packages, persistence, Git, interfaces; first design, with what was built |
| [AXIOM-SKILLS-DESIGN](docs/AXIOM-SKILLS-DESIGN.md) | contributors | why skills, retrospectives and runs are made this way |
| [DECISIONS](docs/DECISIONS.md) | everybody | decisions of the owner, D001 onwards |
| [AXIOM-ROADMAP](docs/AXIOM-ROADMAP.md) | everybody | milestones; what is authorized is in `tasks.json` |
| [AXIOM-TASKS](docs/AXIOM-TASKS.md) | contributors and agents | requirements and acceptance criteria of every task |
| [HANDOFF](docs/HANDOFF.md) | who resumes the work | open points and follow-ups, the most recent at the bottom |

**History**

| Document | For | Contents |
| --- | --- | --- |
| [PROGRESS](docs/PROGRESS.md) | who looks for when | log of what was completed |
| [BOOTSTRAP](docs/BOOTSTRAP.md) | who still uses Axiom Lite | the first Python tracker |
| [COMPATIBILITY-MATRIX](docs/COMPATIBILITY-MATRIX.md) | who migrates or compares | parity of the older tracker, and the invariants of `tasks.json` |
| [evidence](docs/evidence) | who verifies | commands, results and reviews of each task |

## Contributing

Issues and proposals are welcome. Changes follow the [development protocol](docs/DEVELOPMENT-PROTOCOL.md). When reporting a problem, include your operating system, the command you ran, the expected behavior and the actual result. Don't include credentials or private project data.

---

**Axiom — Agents change. Rules remain.**
