# Axiom

**Agents change. Rules remain.**

A lightweight, agent-agnostic governance toolkit for AI-assisted software development.

![Status](https://img.shields.io/badge/status-early%20development-orange)
![Python](https://img.shields.io/badge/Python-3-blue)
![Dependencies](https://img.shields.io/badge/external%20dependencies-none-brightgreen)

## Why Axiom?

AI coding agents can write code, run tests, and implement complex features. But switching agents, starting new sessions, or losing context can make a project's development process inconsistent.

Axiom keeps development rules, requirements, task state, and verification evidence inside the repository, rather than relying on the memory of any individual agent.

The goal is simple: **make the development process persistent, explicit, and independent of the agent executing it.**

## What Axiom provides

- **Project initialization** — bootstrap a new or existing Git repository with a consistent development structure.
- **Persistent task tracking** — maintain task status, dependencies, milestones, and acceptance criteria in a machine-readable backlog.
- **Development governance** — define how tasks are claimed, implemented, verified, reviewed, and completed.
- **Evidence-based completion** — require recorded verification evidence and applicable approvals before closing tasks.
- **Agent interoperability** — provide repository-level instructions and handoff documents that different coding agents can use across sessions.
- **Non-destructive initialization** — preserve existing files and skip them on subsequent runs.
- **Local-first operation** — no hosted service, API key, or external Python package required.

## Quick start

### Requirements

- Git
- Python 3
- Linux (currently the verified development environment)

### Get Axiom

```bash
git clone https://github.com/Fatal-Error/axiom.git
cd axiom
```

### Initialize a project

For an existing Git repository:

```bash
python3 axiom.py init /path/to/project
```

For a new project:

```bash
mkdir my-project
cd my-project
git init -b main
python3 /path/to/axiom/axiom.py init .
```

Axiom creates missing files without overwriting existing ones. In an existing project, reconcile any skipped files with the generated configuration before relying on the workflow.

### Verify the setup

From the initialized project directory:

```bash
python3 scripts/tasks.py validate
python3 scripts/tasks.py status
python3 scripts/tasks.py ready
python3 scripts/verify.py
```

A newly initialized project has an empty, valid backlog. Add your project's requirements and tasks before starting development.

## Project structure

```text
my-project/
├── AGENTS.md
├── CLAUDE.md
├── tasks.json
├── scripts/
│   ├── tasks.py
│   └── verify.py
└── docs/
    ├── TASKS.md
    ├── DEVELOPMENT-PROTOCOL.md
    ├── DEFINITION-OF-DONE.md
    ├── DECISIONS.md
    ├── PROGRESS.md
    └── HANDOFF.md
```

| File | Purpose |
| --- | --- |
| `AGENTS.md`, `CLAUDE.md` | Repository-level instructions for coding agents |
| `tasks.json` | Operational task state and dependency tracking |
| `docs/TASKS.md` | Task requirements and acceptance criteria |
| `scripts/tasks.py` | Task management and validation CLI |
| `scripts/verify.py` | Project verification entry point |
| `docs/DEVELOPMENT-PROTOCOL.md` | Development and review rules |
| `docs/DEFINITION-OF-DONE.md` | Conditions for completing work |
| `docs/DECISIONS.md` | Recorded project decisions |
| `docs/PROGRESS.md` | Development progress |
| `docs/HANDOFF.md` | Context for resuming work across sessions |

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

Axiom separates implementation from completion. A task is not necessarily done just because its code has been written.

1. Define requirements, dependencies, and acceptance criteria.
2. Select a ready task and claim it through the tracker.
3. Implement the task according to the repository's development protocol.
4. Run the required checks and record their results.
5. Obtain any review required by the task's execution mode.
6. Complete the task once its requirements and applicable gates are satisfied.

The tracker supports different levels of review rigor (FAST, STANDARD, and DEEP), allowing the development process to distinguish routine changes from higher-risk work.

### Inspect and manage tasks

```bash
python3 scripts/tasks.py status
python3 scripts/tasks.py ready
python3 scripts/tasks.py brief TASK-001
python3 scripts/tasks.py --help
```

`TASK-001` is an illustrative identifier; replace it with a task from your own backlog. Consult the CLI help for the supported mutation commands and their required arguments. Every write needs `--expect-revision N` (the `rev` printed by `status`); `submit`, `block` and `release` also need `--claim ID` (printed by `claim` and shown by `status`). A write that lost a race exits 3 with `CONFLICT`: re-read `status`, check the operation still makes sense, then retry.

### Define your backlog

Add task specifications to `docs/TASKS.md` using anchored sections and matching entries in `tasks.json`. Define dependencies, milestones, and acceptance criteria; list in `authorized_milestones` the milestones you authorize agents to execute (the standing authorization, changed only by you), then update the requirements fingerprint as described in:

```bash
python3 /path/to/axiom/axiom.py --help
```

Run `scripts/tasks.py validate` after changing the backlog.

The generated verification script initially validates the tracker. Extend it with your project's actual build, test, lint, and other required checks. Axiom does not automatically infer or execute a complete project-specific test suite.

### Micro mode: a single request

For one request from an issue tracker or from the user, without editing the backlog, put `--micro` before the command of the `axiom` CLI (no Python needed). The agent writes a plan, you approve it, and then the same tracker rules apply. The current work lives in `.axiom/`, is ignored by Git and keeps no history.

```bash
axiom --micro new                          # draft; later works: axiom --micro new --expect-revision N
# agent: request + microtasks in .axiom/request.md and .axiom/tasks.json, final DEEP gate
axiom --micro validate                     # prints the plan fingerprint F (data.micro.fingerprint)
axiom --micro approve --by you --summary "plan ok" --fingerprint F --expect-revision N   # mandatory; after your approval of plan F
axiom --micro status                       # resume after a closed session
```

Your approval authorizes every microtask: the agents then work through them and the final gate without asking again. Microtasks with no dependency between them can run at the same time, each agent on its own branch or worktree (`axiom --micro claim MT-001 --owner agent-1 --worktree DIR --root PRIMARY --expect-revision N`): the tracker lock, `--expect-revision` and `--claim` keep the shared state consistent. As in Macro, every write needs `--expect-revision`; `submit`, `block` and `release` also need `--claim`. Uncommitted evidence is accepted only under `.axiom/evidence/` and checked by SHA-256. Full rules: `docs/DEVELOPMENT-PROTOCOL.md` (Micro mode) generated by `axiom init`; `axiom init --apply` on an already initialized project updates the managed instructions it has not customized and proposes the others under `.axiom/proposals/`.

### Updating an already initialized project

`axiom.py init` never overwrites files, so existing projects keep their old tracker. Micro mode is provided by the `axiom` CLI (see above); to update an Axiom Lite project to the current protocol:

```bash
cd /path/to/project
git status --short                                   # start clean
python3 -c 'import sys; sys.path.insert(0, "/path/to/axiom"); import axiom; open("scripts/tasks.py", "w", encoding="utf-8").write(axiom.generic_tasks_py())'
python3 scripts/tasks.py validate && python3 scripts/verify.py
```

Then copy the "Autonomy", "Findings and review closure (D007)" and "Micro mode" sections of the generated `docs/DEVELOPMENT-PROTOCOL.md`, the generated `docs/DEFINITION-OF-DONE.md`, `AGENTS.md` and `CLAUDE.md` (run `axiom.py init` in an empty directory to obtain them) into your files, keeping your project-specific rules. Review the diff and commit explicitly. The `tasks.json` format is unchanged, but the new tracker is stricter: every write needs `--expect-revision` and `submit`, `block` and `release` need `--claim` (shown by `status` as `claim=`, also for claims made before the update), so update any script that calls it.

## Working with AI agents

Open your project in your preferred coding agent and instruct it to follow the repository's governance rules. For example:

> Read AGENTS.md and the development protocol. Work through the ready tasks of the authorized milestones one after another, as the protocol's Autonomy section describes: implement each against its acceptance criteria, record verification evidence, have it independently reviewed when required, integrate it and close it, then continue with the next ready task until none remain.

The authorization is in `tasks.json` (`authorized_milestones`), so the agent does not ask again between tasks or after an interruption; it stops on its own only for decisions reserved to you.

When switching agents or starting a fresh session, the repository remains the source of truth.

Axiom is designed to work alongside tools such as Codex and Claude Code without depending on a specific model or inference provider. It does not launch or orchestrate agents itself.

## Design principles

- **Agent independence:** rules belong to the project, not the model.
- **Explicit state:** task progress and requirements are inspectable.
- **Traceability:** decisions and evidence should survive session boundaries.
- **Proportional rigor:** apply verification and review according to the risk of the work.
- **Human authority:** exceptions and changes to requirements must be explicit.
- **Simplicity first:** governance should help teams deliver software, not become a project of its own.

Axiom is a workflow tool, not a security sandbox. Repository instructions guide agents, but cannot prevent an agent with filesystem access from bypassing them.

## Project status

Axiom is in early development. The currently usable edition, **Axiom Lite**, provides the Python-based initializer and task tracker without external runtime packages.

The initializer has been smoke-tested on Linux, including backlog validation and repeated initialization. Full lifecycle coverage and native Windows/macOS compatibility have not yet been established for Axiom Lite.

The native Go CLI `axiom` 0.2.0 (Macro and Micro mode, per-user installers for Linux and Windows) is complete for internal use and validated on Linux and natively on Windows; macOS is not validated. Installation, adoption, daily use with Claude Code and Codex, updates and residual limitations: [docs/GUIDA-OPERATIVA.md](docs/GUIDA-OPERATIVA.md) (Italian). An interactive terminal interface and automatic updates are not available.

## Contributing

Issues and proposals are welcome. When reporting a problem, include your operating system, the command you ran, the expected behavior, and the actual result. Avoid including credentials or private project data.

---

**Axiom — Agents change. Rules remain.**
