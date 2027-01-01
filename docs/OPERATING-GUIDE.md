# Axiom 0.3.0 — Operating guide (internal use)

Axiom keeps rules, backlog, task status and evidence inside the repository. Agents (Claude Code, Codex) work by following `AGENTS.md` and the `axiom` CLI. Only Git is required: no Go, no Python, no network.

Skills, milestone retrospectives and autonomous runs have their own guide: [SKILLS-GUIDE.md](SKILLS-GUIDE.md).

Two modes:
- **Macro** governs the project backlog: versioned `tasks.json`, milestones, gates.
- **Micro** handles a single request (an issue or a request of yours): plan in `.axiom/`, not versioned, run on the branch you are on. It has no integration branch and never merges or pushes. A project can use Micro only.

## 1. Installation

The `axiom-0.3.0` distribution contains:
- the `linux-{amd64,arm64}/axiom` and `windows-{amd64,arm64}/axiom.exe` binaries;
- `SHA256SUMS`, `VERSION`, `install.sh`, `install.ps1`.

Download it from the [release page](https://github.com/Fatal-Error/axiom/releases/tag/v0.3.0), or build it from source (below). `axiom-0.3.0.tar.gz` (Linux) and `axiom-0.3.0.zip` (Windows) have the same content, each with its `.sha256`. Verify the archive before extracting.

**Linux** (per user, without root):
```sh
sha256sum -c axiom-0.3.0.tar.gz.sha256
tar -xzf axiom-0.3.0.tar.gz
sh axiom-0.3.0/install.sh            # installs into ${XDG_BIN_HOME:-$HOME/.local/bin}; --prefix DIR to change it
axiom version                        # if "command not found": add the prefix to PATH
```

**Windows** (user PowerShell, not elevated):
```powershell
(Get-FileHash axiom-0.3.0.zip -Algorithm SHA256).Hash   # compare with axiom-0.3.0.zip.sha256
Expand-Archive axiom-0.3.0.zip -DestinationPath .
powershell -ExecutionPolicy Bypass -File .\axiom-0.3.0\install.ps1 -AddToPath   # %LOCALAPPDATA%\Programs\Axiom
# open a new terminal
axiom version
```

**From source** (Go 1.27.4 toolchain and Python 3; nothing is downloaded and the build is reproducible), then install from `dist/axiom-0.3.0/` as above:
```sh
python3 scripts/dist.py --version 0.3.0 --targets linux/amd64,linux/arm64,windows/amd64,windows/arm64 --out dist/axiom-0.3.0
```

The installer offers three guarantees:
- it verifies the binary's hash against `SHA256SUMS` before writing;
- before replacing the binary, it test-runs it;
- it never overwrites a file that is not Axiom.

Uninstall: `sh install.sh --uninstall` or `install.ps1 -Uninstall` (also removes the entry from the user PATH).

## 2. Initializing a new project

```sh
mkdir app && cd app && git init -b main
echo app > README.md && git add README.md && git commit -m init        # at least one commit is required
axiom init --plan  --integration-branch main --adapters claude         # preview, writes nothing
axiom init --apply --integration-branch main --adapters claude
axiom validate && axiom doctor
git add AGENTS.md CLAUDE.md .axiom docs tasks.json && git commit -m "adopt axiom"
```

`--adapters` accepts `claude`, `copilot` and `gemini`. Codex reads `AGENTS.md` directly.

The generated files are of two kinds:
- **managed by Axiom:** `AGENTS.md`, `CLAUDE.md`, `docs/DEVELOPMENT-PROTOCOL.md`, `docs/DEFINITION-OF-DONE.md`, `.axiom/config.toml`;
- **created once, then owned by the project:** `tasks.json`, `docs/TASKS.md`, `DECISIONS.md`, `PROGRESS.md`, `HANDOFF.md`.

Project checks (build and test):
```sh
axiom verify --approve      # you approve the commands of the detected profiles (local approval, not versioned)
axiom verify                # PASS/FAIL/TIMEOUT/ERROR per command; NOT_RUN if not approved
```

Commands are customized with the `[[verify]]` tables in `.axiom/config.toml`; see `docs/CLI-CONTRACTS.md`, section "Verify".

## 3. Adopting Axiom in an existing project

Start from a clean working tree and use the same command, always with `--plan` first:
```sh
git status --short
axiom init --plan --integration-branch main --adapters claude
```

Check the proposed actions:
- `create`: the file will be created.
- `keep-foreign` / `keep-customized`: an existing file of yours (for example `AGENTS.md` or `CLAUDE.md`) **is not touched**. The Axiom version goes into `.axiom/proposals/<file>` and you merge it by hand. Without the Micro rules in `AGENTS.md`, agents do not know about Micro mode.
- `conflict`: there is a symlink or a directory in place of a file. In this case nothing is written.

Then apply and verify:
```sh
axiom init --apply --integration-branch main --adapters claude
axiom validate && axiom doctor
```

Commit the created and merged files with explicit staging. Application code is never touched. Every `--apply` that writes makes a backup in `.axiom/backup/<UTC>/`; a write error rolls everything back.

**Micro only.** For a project that will only use Micro mode (for example a company repository with its own Git workflow), adopt it without integration branch and without Macro backlog:
```sh
axiom init --plan  --micro --adapters claude
axiom init --apply --micro --adapters claude
axiom doctor
```
This writes `.axiom/config.toml` without `integration_branch`, `AGENTS.md` with the Micro rules, the selected adapters, `docs/DEVELOPMENT-PROTOCOL.md` and `docs/DEFINITION-OF-DONE.md`. It writes no `tasks.json` and no backlog documents. An existing `AGENTS.md` or `CLAUDE.md` is kept: merge `.axiom/proposals/AGENTS.md` into it by hand, otherwise agents do not know the Micro rules. Later, `axiom init --apply --integration-branch <branch>` adds the Macro backlog. Micro also works with no `axiom init` at all; init only installs the agent instructions.

**Axiom Lite projects** (with `scripts/tasks.py`):
- `tasks.json` stays as it is, because the format is compatible;
- from here on, use `axiom` instead of `python3 scripts/tasks.py`;
- you can remove `scripts/tasks.py`;
- merge into `AGENTS.md` the proposal `.axiom/proposals/AGENTS.md`, which uses only the CLI.

**Memento/Lite state to migrate into a project without `tasks.json`:**
```sh
axiom import --format memento-v2 --from /path/to/old/tasks.json --integration-branch main            # dry-run
axiom import --format memento-v2 --from /path/to/old/tasks.json --integration-branch main --apply
```
`--integration-branch` is needed only when the old state does not declare its own. First copy into the project the requirements file the old state names (`requirements_source`), unchanged: without it nothing is written.

## 4. Macro use (project backlog)

**Defining the work** (you, or an agent at your request):

1. In `docs/TASKS.md` add a section for each task, with an anchor:
   ```markdown
   <a id="app-001"></a>
   ### APP-001 — Title
   Requirements and criteria.
   ```
2. Write a `plan.json` plan:
   ```json
   {"format": "axiom-plan", "version": 1, "requirements_sha256": "<sha256 of docs/TASKS.md>",
    "milestones": [{"id": "M1", "gate": "APP-002"}],
    "tasks": [{"id": "APP-001", "milestone": "M1", "title": "...", "priority": "P1", "dependencies": [],
               "specification": "docs/TASKS.md#app-001", "deliverable": "...",
               "acceptance_criteria": [{"id": "APP-001-AC01", "description": "..."}],
               "execution_mode": "STANDARD", "mode_rationale": "...", "review_block": "M1-A"},
              {"id": "APP-002", "milestone": "M1", "...": "DEEP gate that depends on APP-001"}]}
   ```
   - `execution_mode` is `FAST`, `STANDARD` or `DEEP`; the milestone gate is `DEEP`.
   - `requirements_sha256` is the output of `sha256sum docs/TASKS.md` (on Windows `Get-FileHash`).
3. Import the plan, first as a dry-run:
   ```sh
   axiom import --format plan --from plan.json
   axiom import --format plan --from plan.json --apply --expect-revision N    # N = "revision" from axiom status
   ```
4. **Authorize** the milestone: add `"M1"` to `authorized_milestones` in `tasks.json`. It is your decision: record it in `docs/DECISIONS.md`. Write your name in `authorized_people`, just below: only the people listed there approve runs, skill locks and Micro plans, or choose in a retrospective.
5. Run `axiom validate` and commit `docs/TASKS.md` and `tasks.json`.

**Task cycle.** The agent runs it; it is here for reference:
```sh
axiom status | ready | brief APP-001
git switch -c work/app-001
axiom claim APP-001 --owner agent --branch work/app-001 --expect-revision N        # returns claim_id
# ... work, commit, evidence in docs/evidence/ committed ...
axiom submit APP-001 --claim C --head <sha> --evidence APP-001-AC01:docs/evidence/APP-001.md:PASS --expect-revision N
axiom review APP-001 --reviewer reviewer-1 --result APPROVED --summary "..." --head <sha> --expect-revision N   # reviewer ≠ owner; gate: --type deep
git switch main && git merge --ff-only work/app-001
axiom done APP-001 --integrated <sha of main> --expect-revision N
git add tasks.json .axiom/journal.jsonl && git commit -m "tracker: APP-001 done"
```
Commit `.axiom/journal.jsonl` whenever you commit `tasks.json`, and `.axiom/retrospectives/` after a gate: the retrospectives are made from them.

Other commands:
- `block` / `unblock`, `release`, `reopen`;
- `doctor`: drift and prerequisite diagnostics;
- `handoff`: read-only summary for resuming.

Tracker rules:
- every write requires `--expect-revision`;
- `submit`, `block` and `release` also require `--claim`;
- exit 3 (CONFLICT): re-read `status` and retry;
- exit 5: an evidence, a review or a dependency is missing.

## 5. Micro use (a single request)

Each project has a single Micro work item, in `.axiom/`. It is ignored by Git and does not touch the Macro backlog.

**Branch.** The work runs on the branch checked out when you run `new`, recorded in the Micro state. Choose it as your Git workflow requires: a feature branch, a fix branch, anything. Micro never reads the Macro integration branch and never falls back to `main`; with a detached HEAD, `new` is refused. Microtasks and the final gate close only with that branch checked out, so an accidental `git checkout` elsewhere cannot close the work. Axiom never merges, pushes or opens pull requests: integrating the branch into main, develop or a release branch is up to you and your process.

```sh
git switch -c feature/PROJ-1          # or stay on the branch you are already on
axiom --micro new                     # draft; if a completed one exists: axiom --micro new --expect-revision N
# the agent writes the request in .axiom/request.md and the microtasks (with a final DEEP gate that depends on all of them) in .axiom/tasks.json
axiom --micro validate                # prints data.micro.fingerprint (F)
# you read the plan and approve fingerprint F: without approval nothing is executable
axiom --micro approve --by <you> --summary "plan ok" --fingerprint F --expect-revision N
axiom --micro status                  # resumes after a closed session
```

- **Approval.** It authorizes all microtasks. If you change the plan or the request after approval, the work stops until a new `approve`: only `release`, `block` and `unblock` pass. If you also work on a microtask yourself, give it back before approving. In a project with `authorized_people`, your name must be there, in the file checked out and in the one committed on the work's branch, and the approval is recorded in `.axiom/tasks.json`: one given before the list existed, or with Axiom 0.2.2, must be given again.
- **Execution.** The same commands as Macro are used, prefixed by `--micro`.
- **Parallel agents (optional).** Only when microtasks really run at the same time: each agent works in its own worktree, on a branch named `micro/<work branch>/<name>` started from the work's branch, and the coordinator merges it back only into the work's branch:
  ```sh
  git worktree add -b micro/feature/PROJ-1/mt-001 ../wt-mt-001 feature/PROJ-1
  axiom --micro claim MT-001 --owner agent-1 --worktree ../wt-mt-001 --root <main checkout> --expect-revision N
  ```
  Locks, CAS and exclusive claims guarantee a single winner per task and no lost writes. A claim is accepted only on the work's branch or on a secondary branch named `micro/<work branch>/<name>`: any other branch is refused, even one at the same commit. A claim whose branch does not contain the current tip of the work's branch is refused: after the work's branch advances, merge or rebase it into the secondary branch first.
- **Submit and evidence.** `submit` without `--head` uses the tip of the claim's branch. Uncommitted evidence is allowed only under `.axiom/evidence/` of the main checkout and is verified by SHA-256.
- **Closing.** `done` runs on the work's branch, with the integrated commit on it. The gate's `done` requires all integrated microtasks to be in the validated head.
- **New request.** `axiom --micro new --expect-revision N`; if there is open work, add `--cancel "reason"`.

## 6. Use with Claude Code and Codex

Claude Code reads `CLAUDE.md`, which imports `AGENTS.md`; Codex reads `AGENTS.md`. Authorization is in the tracker, so the agent does not ask for it between tasks or after an interruption.

Typical prompts:
- **Macro.** "Read AGENTS.md and the protocol. Work the ready tasks of the authorized milestones as the Autonomy section says: implement, record the evidence, have the independent review done when required, integrate, close and continue until nothing ready remains."
- **Micro.** "Micro mode for this request: <text or issue key>. Prepare the plan in .axiom/ and show me the fingerprint to approve." Then: "I approve the plan with fingerprint F. Proceed."

**Independent review.**
- *Claude Code* starts a fresh-context sub-agent on its own.
- *Codex*: if it cannot start a separate reviewer, it blocks the task. Then open a new session (Codex or Claude Code) with the prompt "Independent review of <ID>: `axiom brief <ID>`, verify at `<head>`, record the outcome with `axiom review`". The reviewer must have a name different from the owner.

**Multiple agents in Micro.** Open one session per worktree, each on a different microtask. Only one acts as coordinator and closes the gate.

**Changing agent or session.** Restart from `axiom status`, `axiom brief` and `docs/HANDOFF.md`.

## 7. Updating existing installations and projects

There is no automatic update command (M5 not implemented). Updating is done by hand.

1. **Binary.** Extract the new distribution and rerun `install.sh` or `install.ps1` with the same prefix. The installer safely replaces only a binary that identifies itself as Axiom. Check with `axiom version`. A binary so old that it lacks `version` is not recognized: remove it by hand.
2. **Projects.** In each project run `axiom init --plan`:
   - `update` updates the managed files you have not modified, with a backup;
   - `keep-customized` leaves customized files and puts the new version in `.axiom/proposals/`;
   - `tasks.json`, `TASKS.md` and the other project files are never rewritten.

   Then run `axiom init --apply && axiom validate` and commit the changed files.

   From 0.2.1 to 0.2.2 the managed instructions change (Micro branch rules): unmodified files are updated with a backup, customized ones get a proposal. A Micro work started with 0.2.1 keeps the branch it recorded then (the Macro integration branch or `main`) and closes there; to run it on another branch, cancel it (`axiom --micro new --cancel "reason" --expect-revision N` on that branch) and plan again.

   From 0.2.2 to 0.3.0 the managed instructions mention skills, retrospectives and runs. The first write to the backlog creates `.axiom/journal.jsonl`, to be committed with `tasks.json`. Nothing else changes until you ask for it. But 0.2.2 refuses to read a backlog, or a Micro plan, as soon as it has one field that is new in 0.3.0: `authorized_people` (even empty), a skill lock, `retrospective` in `execution_policy`, runs, the type of a criterion (`evidence_type`) or of evidence (`...:PASS:TYPE`), review findings (`review --findings`), `category` or `risk` of a task, the record of who approved a Micro plan. A project created with 0.3.0 has some of them from the start. So update everybody who works on a project before using any of these. With `authorized_people`, finish or approve again the open Micro work, and stop using 0.2.2 on it. See [SKILLS-GUIDE.md](SKILLS-GUIDE.md) to turn them on.
3. **Lite projects.** See §3.
4. **`verify` approvals.** If a profile's commands change, the approval lapses: rerun `axiom verify --approve`.

## 8. Residual limitations

They are known and documented, but will not be worked on.

**Platforms**
- **macOS** is not natively validated (no machine available) and is not included in the distribution.
- **Windows** amd64: 0.3.0 was run natively on 2026-12-31 at commit `de59a02`. The outcome is PARTIAL, with no failure: skipped are one Go test that relies on POSIX and three of the Lite tracker, among them the one with accented branches and folders, which Lite was therefore not tried with; not run is the end-to-end test on an existing project (`docs/evidence/WINDOWS-KIT/evidence-windows-20261231.md`). The native run before it was at `bb7cec5` (`176378e` after the history rewrite, see `docs/evidence/HISTORY-REWRITE-20261210.tsv`), before 0.2.1; 0.2.1 was not run natively, and 0.2.2 ran only as the starting point of the upgrade tests, without a validation of its own. Not tried: arm64, Smart App Control turned on, a machine without Developer Mode, `install.ps1 -AddToPath` with 0.3.0.
  - The binary is not signed: Smart App Control may block it.
  - Tests with symlinks require Developer Mode.
- **Robustness on Windows**
  - If an antivirus keeps a newly created file open, `init` may report an error even though the file was written; the journal remains truthful.
  - On the first creation of the lock file, a second concurrent process may receive exit 1 instead of 3.
  - Every lock error is reported as "another writer holds the lock".

**Features**
- Not available: interactive interface (M4), automatic update (M5), plugins.
- Skills, retrospectives and runs: see [SKILLS-GUIDE.md](SKILLS-GUIDE.md), section 11.
- Axiom neither starts nor orchestrates agents: the instructions in the repository guide them.
- It is not a security sandbox: an agent with filesystem access can ignore the rules.
- **Macro authorization:** done by editing `authorized_milestones` and `authorized_people` by hand; there is no dedicated command.

**Micro**
- An agent in a worktree must use `--root <main checkout>`, otherwise it sees "no Micro work".
- The claim's `--worktree` records the path exactly as it was written.
- The Lite tracker (`scripts/tasks.py`) checks that the primary checkout's HEAD starts from the work's branch, and only the name (work's branch or `micro/<work branch>/<name>`) of the current branch and of the `--branch` it records; the `axiom` CLI checks the claimed branch itself.
- The message for a missing `--expect-revision` suggests `axiom status` instead of `axiom --micro status`.

**`verify`**
- The approval binds the commands, not the code they execute.
- On Windows, `.cmd`/`.bat` files go through `cmd.exe`.
- Orphan processes may escape termination.

**Other**
- **Gatling:** the cutover (AXI-017, M3) has not been executed and is outside this release.

References: `docs/SKILLS-GUIDE.md`, `docs/CLI-CONTRACTS.md` (full contracts and exit codes) and the `docs/DEVELOPMENT-PROTOCOL.md` generated in the project.
