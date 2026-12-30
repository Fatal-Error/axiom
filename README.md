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
- **Agent interoperability.** `AGENTS.md`, plus adapters for Claude Code (`CLAUDE.md`), Gemini and Copilot. Codex reads `AGENTS.md` directly.

## Quick start

The full operating guide is [docs/OPERATING-GUIDE.md](docs/OPERATING-GUIDE.md). It covers installation, adoption, Macro, Micro, Claude Code and Codex, updates and known limitations. Skills, retrospectives and autonomous runs are in [docs/SKILLS-GUIDE.md](docs/SKILLS-GUIDE.md).

### Requirements

- To run: Git, on Linux or Windows (amd64 or arm64).
- To build from source: a local Go 1.27.4 toolchain and Python 3.

### Install

Version 0.3.0 is not published yet: [build it from source](#build-from-source). The last [published release](https://github.com/Fatal-Error/axiom/releases/tag/v0.2.2) is 0.2.2, without skills, retrospectives and runs. With the archive for your system (`.tar.gz` for Linux, `.zip` for Windows, each with its `.sha256`), install per user, with no administrator rights:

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
axiom init --apply --micro --adapters claude                  # Micro only: no integration branch, no backlog
axiom validate && axiom doctor
git add AGENTS.md CLAUDE.md .axiom docs tasks.json && git commit -m "adopt axiom"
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

Axiom separates implementation from completion: a task isn't done just because its code is written.

1. The owner defines requirements, dependencies and acceptance criteria, authorizes milestones (`authorized_milestones`) and lists who decides as a person (`authorized_people`), in `tasks.json`.
2. An agent claims a ready task, implements it on a branch and records evidence.
3. An independent reviewer approves the exact submitted commit. The required rigor depends on the task's mode: FAST, STANDARD or DEEP.
4. The work is integrated and the task is closed. Each milestone ends with a DEEP gate.

### Macro mode: the project backlog

```sh
axiom status | ready | brief APP-001
axiom import --format plan --from plan.json [--apply --expect-revision N]   # add tasks
axiom claim  APP-001 --owner agent --branch work/app-001 --expect-revision N
axiom submit APP-001 --claim C --head SHA --evidence APP-001-AC01:docs/evidence/APP-001.md:PASS --expect-revision N
axiom review APP-001 --reviewer reviewer-1 --result APPROVED --summary "..." --head SHA --expect-revision N
axiom done   APP-001 --integrated SHA --expect-revision N
```

Every write needs `--expect-revision N`; `submit`, `block` and `release` also need `--claim`. Commit `.axiom/journal.jsonl` together with `tasks.json`.

Exit codes:

| Code | Meaning |
| --- | --- |
| 0 | ok |
| 2 | bad input |
| 3 | conflict, lock or illegal transition; re-read `status` before retrying |
| 4 | Git error |
| 5 | review or evidence gate failed |

Output is a versioned JSON envelope.

### Micro mode: a single request

```sh
git switch -c feature/PROJ-1                             # the branch your Git workflow wants (any branch)
axiom --micro new                                        # draft plan in .axiom/, records the current branch
axiom --micro validate                                   # prints the plan fingerprint F
axiom --micro approve --by you --summary "plan ok" --fingerprint F --expect-revision N
axiom --micro status
```

In a project with a Macro backlog, `--by` must be one of its `authorized_people`. Approving a plan authorizes all of its microtasks. Changing the plan or the request afterwards blocks every write until a new approval.

The work runs on the branch checked out at `new`, recorded in the Micro state: never the Macro integration branch, never a fallback to `main`. Microtasks and the final gate close only with that branch checked out. Axiom never merges or pushes: opening a pull request and integrating into main, develop or release branches is up to you.

Optionally, independent microtasks can run in parallel, one agent per worktree, each on a branch named `micro/<work branch>/<name>` started from the work's branch and merged back only into it (claims on any other branch are refused, even at the same commit):

```sh
axiom --micro claim MT-001 --owner agent-1 --worktree DIR --root PRIMARY --expect-revision N
```

The lock, compare-and-swap and exclusive claims guarantee one winner per task and no lost writes. A final DEEP gate validates the whole request.

### Verification and diagnostics

```sh
axiom verify --approve      # approve the detected build/test commands (local, not versioned)
axiom verify                # run them: PASS / FAIL / TIMEOUT / ERROR / NOT_RUN
axiom doctor                # drift, prerequisites, tracker and evidence checks (read-only)
axiom handoff               # resume summary from the real state (read-only)
```

The full contracts for every command, payload and exit code are in [docs/CLI-CONTRACTS.md](docs/CLI-CONTRACTS.md).

## Working with AI agents

Open the project in Claude Code or Codex and point the agent at the rules. For example:

> Read AGENTS.md and the development protocol. Work through the ready tasks of the authorized milestones as the Autonomy section describes: implement, record evidence, get the independent review when required, integrate, close, and continue until nothing is ready.

For a single request:

> Micro mode for this request: <text or issue key>. Prepare the plan in .axiom/ and show me the fingerprint to approve.

Authorization lives in the tracker. The agent doesn't ask again between tasks or after an interruption, and it stops only for decisions reserved to the owner.

- Claude Code starts a fresh-context sub-agent as the independent reviewer.
- With Codex, run the review in a separate session.

Axiom doesn't launch or orchestrate agents itself.

## Updating

There is no automatic update.

1. Install the new distribution over the old one, using the same prefix.
2. In each project, run `axiom init --plan`, then `axiom init --apply`. This refreshes the managed files you haven't customized and puts proposals for the others in `.axiom/proposals/`.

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

**Axiom 0.3.0 adds skills, milestone retrospectives and autonomous runs** (milestone M7). It is built from source and not published yet.

Up to 0.2.x the CLI, with Macro and Micro mode, init, import, verify, doctor, handoff and the installers, was validated end to end:
- on Linux, with the installed distribution binary, on new and existing projects, including concurrent microtasks from separate processes;
- natively on Windows. The only skipped test is POSIX-only. 0.3.0 has not been run natively on Windows.

Known limitations:
- macOS isn't validated and isn't shipped.
- Binaries aren't signed, so Windows Smart App Control may block them.
- Not available: an interactive terminal interface, automatic updates and plugins.

All residual limitations are listed in the [operating guide](docs/OPERATING-GUIDE.md#8-residual-limitations).

This repository governs its own development with the `axiom` CLI and its skills. The earlier Python edition, Axiom Lite (`axiom.py`, `scripts/tasks.py`), remains available but is superseded.

No license has been chosen yet (see `docs/DECISIONS.md`).

## Contributing

Issues and proposals are welcome. When reporting a problem, include your operating system, the command you ran, the expected behavior and the actual result. Don't include credentials or private project data.

---

**Axiom — Agents change. Rules remain.**
