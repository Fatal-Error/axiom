# Axiom — CLI contracts and schema (AXI-002)

Contracts of the `axiom` CLI, version 0.3.0. How to use the commands: [OPERATING-GUIDE.md](OPERATING-GUIDE.md) and [SKILLS-GUIDE.md](SKILLS-GUIDE.md). Any change requires explicit review.

## Exit codes (stable, machine-readable)

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | generic runtime error (I/O, parsing, invalid state) |
| 2 | invalid input (arguments, flags, malformed JSON) |
| 3 | state not allowed (illegal transition, task not ready, CAS mismatch) |
| 4 | Git/integration failed (wrong branch, non-ancestor SHA, invalid repo) |
| 5 | review/gate not satisfied (missing evidence, review pending, incomplete gate) |
| 6 | toolchain/environment missing or not authorized |

Tracker Lite (`scripts/tasks.py`, D010): errors 1, arguments 2 (argparse), conflicts 3 — lock held, revision or claim no longer current — with `CONFLICT` on stderr; no automatic retry.

Codes 1–6 are stable for automation; human text on stderr, JSON data on stdout. No success code other than 0.

## JSON output (versioned envelope)

```json
{
  "schema_version": 1,
  "command": "status",
  "revision": 0,
  "data": { }
}
```

- `schema_version`: incremented on a breaking change of the payload; consumers must ignore unknown fields.
- `command`: name of the command that produced the output (e.g. `status`, `ready`, `brief`).
- `revision`: revision of tasks.json at the time of the read/write (CAS base).
- `data`: command-specific payload, documented below.
- Errors: empty stdout or an envelope with an `error` field? No — errors go to stderr as text + exit code; stdout stays JSON for success only. Do not promise parsing of human text.

## tasks.json schema

- `schema_version: 2`, the format of the Python bootstrap. The optional fields added by M7 are described below.
- Task fields: `id, milestone, title, priority, dependencies[], specification, deliverable, acceptance_criteria[{id, description}], execution_mode, mode_rationale, review_block, status, attempt, evidence[{acceptance_id, artifact, result, head_sha, sha256?}]` (`sha256` only for uncommitted Micro evidence), `owner, claim_id, branch, worktree, base_sha, head_sha, integrated_sha, claimed_at, updated_at, review, blocker`.
- `revision`: integer, incremented once per write; CAS via `--expect-revision`.
- Invariants (validate): see `docs/COMPATIBILITY-MATRIX.md` §"Domain invariants".

## Go toolchain (pinning)

- Go 1.27.4 (stable, verified on 2026-11-29 from go.dev; sha256 linux/amd64: `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840`).
- Local toolchain in `.build/toolchain/` (gitignored); no global install. `GOTOOLCHAIN=local` to avoid implicit downloads.
- `go.mod`: `module axiom`, `go 1.27.4`, no external dependencies (stdlib only).
- Reproducible build: `go build ./...` + `go vet ./...` with `GOFLAGS=-mod=readonly GOTOOLCHAIN=local`; no network at build time if the module is stdlib-only.

## License

Not chosen: left to the owner (D004 open in DECISIONS.md). No license applied in the bootstrap; do not publish until approved.

## JSON payload per command (AXI-006)

Common envelope: `{schema_version: 1, command: string, revision: int, data: object}`. On success stdout = envelope; on error stdout stays empty and stderr carries text + exit code (see Exit codes).

### `validate` — `data` (success)
```json
{"valid": true, "errors": []}
```
On failure: stdout stays empty, errors on stderr as text `ERROR [code] message`, exit 1.

### `status` — `data`
```json
{"revision": 0, "counts": {"TODO": 0, "IN_PROGRESS": 0, "REVIEW": 0, "BLOCKED": 0, "DONE": 0},
 "milestones": [{"id": "M1", "done": 0, "total": 6}],
 "active": [{"id": "AXI-001", "status": "REVIEW", "execution_mode": "STANDARD", "review_block": "M1-CORE", "owner": "coordinator"}],
 "ready": [{"kind": "ready|provisional", "id": "AXI-002", "milestone": "M1", "priority": "P0", "execution_mode": "STANDARD", "review_block": "M1-CORE", "title": "..."}]}
```
`counts` covers only the allowed statuses; `ready` is limited to 5 entries (kind ready/provisional, ranking P0→P1→P2, milestone, number). `blocker` in active entries is present only if not empty (omitempty); `mode_rationale` in the task brief is omitempty.

### `ready` — `data`
```json
{"items": [{"kind": "ready|provisional", "id": "AXI-002", "milestone": "M1", "priority": "P0", "execution_mode": "STANDARD", "review_block": "M1-CORE", "title": "..."}]}
```
`provisional` only for same-block REVIEW deps (FAST never provisional); unknown dependencies exclude the task.

### `brief` — `data` (task)
```json
{"kind": "task", "id": "AXI-004", "milestone": "M1", "priority": "P0", "title": "...", "status": "REVIEW",
 "execution_mode": "STANDARD", "review_block": "M1-CORE", "mode_rationale": "...", // omitempty: absent if absent
 "dependencies": [{"id": "AXI-003", "status": "DONE"}],
 "spec": "### AXI-004 — ...", "mentions": [{"label": "decision|compat", "line": "..."}]}
```
### `brief` — `data` (review block)
```json
{"kind": "block", "id": "M1-CORE", "range": "<base_sha>..<head_sha>",
 "members": [{"id": "AXI-004", "title": "...", "status": "REVIEW", "execution_mode": "STANDARD", "head_sha": "...", "owner": "coordinator",
              "acceptance_criteria": [{"id": "AXI-004-AC01", "description": "..."}],
              "evidence": [{"acceptance_id": "AXI-004-AC01", "artifact": "...", "result": "PASS", "head_sha": "..."}]}]}
```
Unknown key → exit 2 (invalid input). Spec extracted from the anchor `<a id="axi-NNN"></a>`; requirements files confined to the root (symlink escape rejected).

## Go transition commands (AXI-007, AXI-008)

`claim <id> --owner O [--branch B]` (Macro; for Micro see below. `--worktree` rejected with exit 2: secondary worktrees do not write and a registered worktree would not be verifiable), `block <id> --claim C --reason R --unblock U [--owner O] [--continue-with T]`, `unblock <id> --reason R`, `release <id> --claim C --reason R`, `reopen <id> --reason R`. Every write requires `--expect-revision N` (D010). Success: envelope with `data: {id, status}`. Exit: 2 missing arguments or unknown task; 3 illegal transition, task not ready, CAS not current, lock held, stale or missing claim, dependents that cannot be reset; 4 branch different from the current one, detached HEAD, secondary worktree, repository not resolvable. Git is only read (`rev-parse HEAD`, `branch --show-current`, `rev-parse --git-dir/--git-common-dir`). The Python bootstrap remains the operational tracker until the cutover (AXI-009).

`submit <id> --claim C [--head SHA] --evidence AC_ID:ARTIFACT:PASS|FAIL|NOT_RUN[:TYPE] ...`, `review <id>... --reviewer R --result APPROVED|CHANGES_REQUESTED --summary S [--type block|deep] [--head SHA] [--findings FILE]`, `done <id>... [--integrated SHA] [--summary S]`, always with `--expect-revision N`. Success: `data: {items: [{id, status}], ...}` (`submit`: `head_sha`, `reviews_cleared`; `review`: `result`, `reviews_cleared`). Exit 5: evidence missing or not committed at the head, owner as reviewer, reviewed head different from the submitted one, review type not allowed, review absent or not APPROVED for the head, missing PASS, dependencies not DONE, gate with incomplete milestone. Exit 4: head not a descendant of the claim base, branch different from the integration branch, integrated SHA not on the branch or without the head. Exit 2: malformed or duplicate evidence for the same criterion, unknown criterion, artifact absolute or outside the repository, or not a regular file at the head (symlink, directory, submodule). The artifact is verified in the tree committed at the head (`git ls-tree`), never in the working tree, both at `submit` and at `done`.

## Micro mode (AXI-026)

`axiom --micro <command>`: the option precedes the command and selects the single Micro work item in `.axiom/` (`request.md`, `tasks.json` with the backlog schema, `events.jsonl`, `evidence/`) instead of `tasks.json`; allowed with `validate`, `status`, `ready`, `brief`, `claim`, `submit`, `review`, `done`, `block`, `unblock`, `release`, `reopen`, `new`, `approve` (otherwise exit 2; `new` and `approve` without `--micro`: exit 2). Same lock (`<git-common-dir>/axiom-tasks.lock`), same CAS, same fencing and same exit codes as Macro; every write appends an event (`{at, revision, command, message}`) to `events.jsonl`, replaced atomically before `tasks.json`. Formats compatible with the Lite tracker (AXI-025): same fingerprint, same files.

- Branch of the work (0.2.2): `new` records the current branch (`branch --show-current`) in `execution_policy.integration_branch` of `.axiom/tasks.json`, which is part of the fingerprint. In Micro this field is the work's own branch: the integration branch of the Macro `tasks.json` and `.axiom/config.toml` is never read, there is no fallback, a detached HEAD is refused (exit 4, state unchanged). Micro needs neither `axiom init` nor a Macro tracker. A Micro work started by 0.2.1 keeps the branch it recorded (the Macro integration branch or `main`): to move it to another branch, cancel it and run `new` there.
- `new [--cancel REASON] [--expect-revision N]`: under lock. Without a work item: no CAS. With a readable work item: `--expect-revision` mandatory (exit 2 if absent, 3 if not current); rejected (exit 3) if active without `--cancel` or with live claims (IN_PROGRESS, REVIEW, BLOCKED); malformed `tasks.json` only with `--cancel`; a non-regular or unreadable file is never reset, not even with `--cancel` (exit 3). Revision = max(highest revision in `tasks.json` and `events.jsonl` + 1, Unix time). Success: `data: {message}`.
- `validate`: even with errors it prints the envelope with `data.valid`, `data.errors` and `data.micro: {state, fingerprint, approved}` (exit 1 if invalid). `status`: `data.micro: {state, revision}`; in Macro `data.micro` reports a present Micro work item (even an unreadable one) without ever making the Macro status fail. `status` reports `claim_id` of the active tasks; `claim` returns `data: {id, status, claim_id, branch, worktree, base_sha}`.
- `approve --by U --summary S --fingerprint F --expect-revision N`: requires micro-tasks and, per milestone, a gate that depends (even transitively) on every other micro-task (exit 5); `F` (at least 12 characters) must be a prefix of the current fingerprint (exit 2); `U` must be an authorized person (exit 5, see `authorized_people` below; `data.identity` is `declared`). Sets `authorized_milestones` to all milestones and `requirements_sha256` to the fingerprint: sha256 of the bytes of `request.md` followed by the sorted JSON of `{policy, milestones, tasks}` (plan fields). A draft is not executable; a plan or a request modified after approval rejects the writes (`baseline.fingerprint_mismatch`) until a new `approve`. Only `release`, `block` and `unblock` still pass, because they end a claim and authorize nothing: who approves and also works on a task gives it back first, with `release`, or `block` and `unblock` when it is in REVIEW. When an edit leaves the plan invalid, these are refused too, and the error says how to go on: undo the edit, give the tasks back, edit again.
- Record of the approval: where a list of people counts (see `authorized_people` below) `approve` writes `approval: {by, at, fingerprint, identity: "declared"}` in `.axiom/tasks.json`. There, an approval without a complete record of the same fingerprint is worth nothing (`approval.missing`): `validate` says `approved: false`, `status` and `ready` show a draft and warn on stderr, and every write is refused except `release`, `block`, `unblock` and `skills lock --apply`, until one of those people approves. That is the case of a plan approved by Axiom 0.2.2 or by an older Lite, which approve for anybody, or before the list existed. Without a list no record is written or asked for, and 0.2.2 still reads the plan. Axiom 0.2.2 cannot read a plan with the record; its `new --cancel` wipes it, live claims included. Lite ignores the record. `.axiom/tasks.json` and `events.jsonl` are not in Git: a Micro approval leaves its trace only there. In the Macro backlog the field is refused (`approval.invalid`).
- `submit` in Micro without `--head` uses the tip of the claim's branch (`refs/heads/<branch>`), not the HEAD of the checkout being written from; in Macro `--head` defaults to `HEAD` as before.
- `claim` in Micro accepts `--branch B` (existing local branch, base = its tip) and `--worktree DIR` (registered in `git worktree list` on that branch); exit 4 otherwise. Without options it behaves as in Macro. The claimed branch must be the work's branch or a secondary branch named `micro/<work branch>/<name>` (exit 4 otherwise, even for a branch at the same commit: a shared commit does not prove that a branch belongs to the work; the Lite tracker checks the primary checkout's current branch and `--branch`). Every Micro claim also requires the current tip of the work's branch to be an ancestor of the claim base, i.e. the claimed branch starts from the work's branch (exit 4 otherwise: merge or rebase the work's branch first); the Lite tracker checks the primary checkout's HEAD. In Macro `--worktree` remains rejected.
- `done` in Micro requires the work's branch to be checked out (exit 4 on any other branch, even one with the same commits) and the integrated commit on it; secondary branches are integrated only into the work's branch. Axiom performs no Git write: no merge, no push.
- Evidence: an artifact under `.axiom/evidence/` may be uncommitted if it is a regular file actually inside that folder (no outgoing symlink, exit 2 otherwise); its SHA-256 is recorded in `evidence[].sha256` at `submit` and verified at the APPROVED review and at `done` (exit 5 if changed). Other artifacts as in Macro. `done` of the gate: every integrated micro-task must be an ancestor of the validated head (exit 5).

## Discovery, config and manifest (AXI-010)

`axiom detect [--root DIR] [--project NAME]`: read-only, exit 0, or 4 outside a Git repository. `data`: `discovery` (`root`, `current_branch` empty if HEAD is detached, `integration_branch` empty if ambiguous, `integration_candidates`, `stacks[{kind, path, markers}]`, `monorepo`, `documents`, `adapters`, `initialized`, `ambiguities[]`), `proposed_config`, `open_fields` (fields left empty because of ambiguity: no guessing). `revision` is 0 (no tracker read). Detection lists only file names (symlinks not followed; hidden folders, `node_modules`, `vendor`, `target`, `dist`, `build`, `venv`, `__pycache__` and nested repositories excluded; maximum depth 4), does not open project files and uses Git read-only (`rev-parse --show-toplevel`, `branch --show-current`, `for-each-ref`).

Stack: `go` (go.mod), `rust` (Cargo.toml), `node` (package.json), `php` (composer.json), `python` (pyproject.toml, setup.py, setup.cfg, requirements.txt, Pipfile), `compose` (compose.yaml/yml, docker-compose.yaml/yml), `generic` (config only). Integration branch: the only one among main, master, trunk; several candidates or none are ambiguities; a repository without commits uses the current branch.

`.axiom/config.toml` (schema 1, versioned, never secrets): `schema_version`, `project`, `integration_branch` (absent: Micro-only project, see Init), `tracker`, `adapters` (claude, copilot, gemini), `[[stacks]]` tables with `kind` and `path` (clean relative or `.`). TOML subset: comments, integers, basic strings with escapes `\"`, `\\`, `\uXXXX`, string arrays; unknown or duplicate keys rejected; unknown schema rejected (no silent migration).

`.axiom/manifest.json` (schema 1): `{schema_version, template_version, files[{path, sha256}]}`, strict decoding, clean, unique and sorted relative paths, lowercase hexadecimal SHA-256. Distinguishes managed files (hash unchanged), customized (different hash) and foreign (not listed); the Micro mode `.axiom/.gitignore` excludes only the Micro files, so config and manifest can be versioned.

## Init (AXI-011)

`axiom init [--root DIR] (--plan | --apply) [--project N] [--integration-branch B | --micro] [--adapters claude,copilot,gemini]`. Always headless, no prompt. `--plan` writes nothing; `--apply` writes. `data.plan`: `root`, `config`, `template_version`, `actions[{path, action, reason, proposal}]`, `conflicts[]`, `ambiguities[]` (those from discovery, to be checked in the proposed config: for example several stacks in one directory, nested repositories), `manifest_changed`; with `--apply` also `data.result` (`written[]`, `backup_dir`). Exit: 0; 2 missing or contradictory input (ambiguous integration branch without `--integration-branch`, invalid values, options different from an existing `.axiom/config.toml`, unreadable or invalid config or manifest); 3 conflicts (nothing is written); 4 outside Git; 1 write error (with rollback).

Micro only (0.2.2): `--micro` adopts the project without integration branch and without Macro backlog. The config has no `integration_branch` (that absence marks a Micro-only project and is authoritative on reruns); generated files are `AGENTS.md` (Micro instructions), the selected adapters, `docs/DEVELOPMENT-PROTOCOL.md`, `docs/DEFINITION-OF-DONE.md` and the config; `tasks.json`, `docs/TASKS.md`, `docs/DECISIONS.md`, `docs/PROGRESS.md`, `docs/HANDOFF.md` and `docs/evidence/README.md` are not. `--micro` with `--integration-branch`, or on a config that has an integration branch, exits 2. A later `axiom init --apply --integration-branch B` on a Micro-only project adds the integration branch and the Macro backlog. `axiom doctor` reports a Micro-only project without `tasks.json` as `tracker` ok.

Template values are inserted literally in a single pass (a name containing `{{...}}` is not expanded). Input: an existing `.axiom/config.toml` is authoritative (the options must match: to change, edit the file); otherwise discovery plus options. Adapters are generated only if selected with `--adapters`.

Generated files: `AGENTS.md`, selected adapters (`CLAUDE.md`, `GEMINI.md`, `.github/copilot-instructions.md`), `docs/DEVELOPMENT-PROTOCOL.md`, `docs/DEFINITION-OF-DONE.md` and `.axiom/config.toml` are **managed**; `docs/TASKS.md`, `docs/DECISIONS.md`, `docs/PROGRESS.md`, `docs/HANDOFF.md`, `docs/evidence/README.md` and `tasks.json` are **created only once** and then belong to the project (never rewritten, not recorded in the manifest). Actions: `create` (missing), `update` (managed, not modified by the project, template changed: original saved in backup), `unchanged`, `adopt` (foreign file identical to the template: recorded, not rewritten), `keep-customized` (managed but modified by the project) and `keep-foreign` (file not generated by Axiom, including a pre-existing `AGENTS.md`): kept, with the proposed content in `.axiom/proposals/<path>` for a manual merge; `keep-project` (project file already present); `conflict` (symlink in the path or on the file, directory in place of a file or vice versa, path leaving the repository): `--apply` rejects everything before writing. Never written through a symlink, never outside the root; application code is not touched.

Backup and recovery: every `--apply` that writes creates `.axiom/backup/<UTC>/` (ignored by Git via `.axiom/backup/.gitignore`) with `journal.json` (steps in order, state `in-progress` → `complete`) and `files/<path>`, a copy of every replaced file taken before the replacement. Every file is written atomically (temporary file in the same directory, fsync, rename, fsync of the directory); the manifest is written last. If a step fails, the replaced files are restored from the copy, the created ones removed (along with the empty directories created) and the journal moves to `rolled-back`; the next `--apply` starts over. Manual recovery (journal `in-progress` after a process interruption, or `rollback-failed`): for every journal entry, `update` → copy `files/<path>` back over `<path>`; `create` → remove `<path>`; then `axiom init --plan` to verify. A second run without changes writes nothing and creates no backup.

## Distribution and installer (AXI-012)

`axiom version` → `data`: `version` (set at build time, `dev` otherwise), `go`, `os`, `arch`; exit 0, 2 with arguments.

Build: `python3 scripts/dist.py [--out DIR] [--version V] [--targets os/arch,...]` (Windows `py -3`). Targets: linux, darwin and windows on amd64 and arm64; `CGO_ENABLED=0`, `-trimpath`, `-buildvcs=false`, local toolchain with `GOTOOLCHAIN=local` and `-mod=readonly` (no download). Default version `0.0.0-dev+<sha12>[.dirty]`. Rejects a non-empty `--out` (never overwrites or deletes previous builds). Self-contained, offline output: `<os>-<arch>/axiom[.exe]`, `SHA256SUMS` (`<sha256>  <os>-<arch>/axiom[.exe]`), `VERSION`, `install.sh`, `install.ps1`. Same version, same source, same toolchain and same Go environment (`GOAMD64`, `GOARM64`, `GOEXPERIMENT`, ...) produce identical binaries. `VERSION` and `SHA256SUMS` always have LF line endings; `install.sh` is LF even in a Windows checkout (`.gitattributes`), and reads `SHA256SUMS` even with CRLF.

Installer (per user, no privileges, no network):

- Linux/macOS: `sh install.sh [--dist DIR] [--prefix DIR] [--allow-root]`, `sh install.sh --uninstall [--prefix DIR]`. Default prefix `${XDG_BIN_HOME:-$HOME/.local/bin}`; it must be absolute. Does not modify shell profiles or PATH (warns if the prefix is not in PATH).
- Windows: `powershell -ExecutionPolicy Bypass -File install.ps1 [-Dist DIR] [-Prefix DIR] [-AddToPath] [-AllowAdmin]`, `-Uninstall [-Prefix DIR]`. Default prefix `%LOCALAPPDATA%\Programs\Axiom`. Default distribution (`--dist`/`-Dist` absent): the script's directory, whatever the current directory; an explicit relative path is resolved against the current directory. The user PATH (never the machine one) changes only with `-AddToPath`, read and written raw in `HKCU\Environment` as REG_EXPAND_SZ; uninstallation removes that entry and the directory if empty.

Common guarantees: binary verified against `SHA256SUMS` (missing or duplicate entry or different hash → rejection before any write); root/administrator rejected unless explicitly overridden (exit 2); write to a temporary file in the prefix, execution test (`axiom version`), then rename; an existing file in place of the binary is replaced or removed only if it is a regular file that identifies itself as Axiom (symlink, directory or another tool with the same name → rejection, exit 1). The current directory is never read or written (`cd /` at the start of install.sh), no repository is touched. The hash is computed on the temporary copy that will be installed (no window between verification and copy). Note: the "is Axiom" check executes the file already present in the user's prefix (from `/` or `%SystemRoot%`); an Axiom binary predating the `version` command is not recognized and must be removed by hand. `install.ps1 -Uninstall` removes the prefix directory if it is left empty; `install.sh` does not (the default prefix is shared).

## Import (AXI-014)

`axiom import [--root DIR] --format plan|memento-v2 --from FILE [--apply] [--expect-revision N] [--integration-branch B]`. Always headless. Without `--apply` it is a dry-run and writes nothing. `data.import` contains:
- `format` and `operation` (`add-tasks` | `migrate-state`);
- `source` and `source_sha256`;
- `tasks` and `milestones` (the imported IDs);
- `preserved` (migration only: number of evidence entries, reviews, `previous_attempts`, blockers, claims and DONE);
- `collisions`, `errors` (validation codes);
- `revision` (the one after the import, or that it would have);
- `current_revision`, the current revision of `tasks.json` (0 if absent): it is the CAS base, and it is also the envelope's `revision`;
- `applied`;
- for `plan` only: `in_authorized_milestones` (the new tasks that end up in already authorized milestones, hence executable by the autonomous loop as soon as their dependencies allow it) and `baseline_resync` (`before` and `after` when the plan moves the requirements baseline).

The report is printed even when the import is rejected after analyzing the source, as for `init` with conflicts. A rejection while reading or decoding prints only the diagnostics, which go to stderr in any case. Exit:
- 0;
- 2: invalid or non-preservable input (format, values the schema would lose, legacy records, invalid resulting state, missing or contradictory branch);
- 3: collision or revision not current (nothing is written);
- 4: Git;
- 1: write error.

The two operations are separate and do not combine:

- **`plan`, new tasks.** It is a versioned JSON plan: `{"format": "axiom-plan", "version": 1, "requirements_sha256", "milestones": [{"id", "gate"?}], "tasks": [definitions]}`.
  - The definitions have the fields `id`, `milestone`, `title`, `priority`, `dependencies`, `specification`, `deliverable`, `acceptance_criteria`, `execution_mode`, `mode_rationale` and `review_block`. No state field: a `status`, `evidence` or similar is an error, because state is migrated with `memento-v2`.
  - The tasks are added as TODO to the existing `tasks.json`, under lock and CAS (`--apply` requires `--expect-revision`). The milestone counts are updated and the previous version is saved in `tasks.json.bak`.
  - An ID already present, an already existing milestone or an already defined gate are collisions (exit 3): nothing is ever overwritten.
  - Every task must belong to a milestone already present or declared by the plan. A closed milestone (gate DONE) is rejected: new work goes into a new milestone.
  - `--expect-revision` is checked whenever it is present, even in dry-run: non-numeric → exit 2; not current → exit 3. `--apply` requires it. With `memento-v2` it does not apply (exit 2).
  - `requirements_sha256` is the fingerprint of the requirements file the plan is written for. It must match the current file and becomes the new baseline. It is the only case in which a `tasks.json` with an outdated baseline is accepted before writing; the written state is always fully valid (anchors, dependencies, gates).
- **`memento-v2`, state migration.** The source tracker has `schema_version` 2 (Memento or Axiom Lite) and is written as is (revision included) into a project **without** `tasks.json` (if it exists: exit 3).
  - `--integration-branch` fills in `execution_policy.integration_branch` only if the source lacks it, and never replaces it.
  - Every value must survive: IDs, dependencies, evidence, reviews, `previous_attempts` (history), blockers and claims. Otherwise the import is rejected with the list of affected paths (for example a field the Axiom schema does not have).
  - The only allowed equivalences are absent = `null` = empty list or object.
- **Concurrency:** the migration creates `tasks.json` exclusively (atomic hard link: never replaced). The same applies to every `create` file of `axiom init --apply`, which therefore does not replace a file that appeared after the plan (it fails and undoes its own writes). Of two concurrent `init`/`import` runs only one succeeds, and whoever reports success owns the file. Filesystems with hard links are required (POSIX, NTFS); elsewhere creation is rejected with an error, without replacing anything.
- **For both:** source in valid UTF-8, without unpaired UTF-16 surrogates in escapes (the decoder would alter them) and without data after the JSON object.
  - Legacy records (DONE without `execution_mode`) and an invalid state in the target project (baseline, anchors) are rejected with the validation codes.

Task IDs: `PREFIX-NNN[SUFFIX]` (`AXI-001`, `GAT-009W`, `MEM-113`), as in the Lite tracker.

## Verify (AXI-015)

`axiom verify [--root DIR] [--profile KIND@PATH]... [--approve]`.

**Profiles.** Every `[[stacks]]` in `.axiom/config.toml` is a profile with id `kind@path`. The default commands are:

| Profile | Commands |
|---|---|
| go | `go vet ./...`, `go test ./...` |
| rust | `cargo test` |
| node | `npm test` |
| php | `composer validate --strict`, `vendor/bin/phpunit` |
| python | `python3 -m pytest` (Windows: `py -3 -m pytest`) |
| compose | `docker compose config --quiet` |
| generic | none |

Custom commands are declared with `[[verify]]` tables (`stack`, `path`, `name` in `[a-z0-9][a-z0-9_-]*`, `argv` as a string array, optional `timeout_seconds` 1..86400, default 600). A profile with `[[verify]]` commands runs only those. An entry must match a declared stack; unknown keys or invalid values give exit 2.

**Execution.**
- Commands are run as argv, without a shell, one after the other, in the profile's directory. The directory must exist and must not leave the repository via a symlink, otherwise the command is `ERROR`.
- Stdin is closed.
- The environment is minimal: only PATH, HOME/USERPROFILE, TMP/TEMP/TMPDIR, LANG/LC_ALL and the Windows system variables are passed. Tokens and secrets in the environment are not passed.
- When the timeout expires the whole process tree is terminated: process group on POSIX, `taskkill /T` on Windows.
- On SIGINT or SIGTERM to axiom (Ctrl-C), axiom terminates the tree of the running command before exiting, because on POSIX the command is in its own process group and the terminal's Ctrl-C does not reach it. The interrupted command results in `ERROR` ("interrupted"). The following commands of the same profile do not start and are counted in `summary.not_started`; the profile becomes `FAIL` with the reason "interrupted: N of M commands not started". The remaining profiles result in `NOT_RUN`. An interrupted run never gives exit 0.
- Limits:
  - a SIGKILL to axiom cannot be handled;
  - a descendant that leaves the group (`setsid`) escapes termination;
  - on Windows, already orphaned grandchildren escape `taskkill /T`;
  - on POSIX, processes left in the background by a command that terminates normally are not killed: after 5 s of open pipes the command results in `ERROR`.
- "Without a shell" does not hold for Windows batch files: `npm` corresponds to `npm.cmd` and `vendor/bin/phpunit` to a `.bat`, run through cmd.exe, which interprets `&`, `|` and `%VAR%` in the arguments. The default argv are constant; custom ones must be checked before approving them.
- The full log of every command is in `<git-common-dir>/axiom/verify/<timestamp>/`. The report shows the last 20 lines (`tail`).

**Approval.**
- No command is run without explicit approval of the exact profile definition: `--approve` records the SHA-256 fingerprint of kind, path and commands in `<git-common-dir>/axiom/verify-approvals.json`.
- The file is local, outside the tree and not versioned. A cloned or imported repository therefore carries no approvals.
- Any change to the commands invalidates the approval.
- `--approve` runs nothing and prints the approved profiles, i.e. only those with commands.
- A repeated `--profile` runs the profile only once.
- **Scope:** the approval binds the argv, not the code they run. `package.json` scripts, `vendor/bin/phpunit`, local scripts and the tests themselves can change with a pull without a new approval, as happens for any test run.
- **Trust boundary:** approvals are worth as much as the Git directory that contains them. A tree copied or extracted from an archive together with its own Git metadata (not a `git clone`) can carry precompiled approvals. Such a tree can already run code with ordinary git commands via `.git/config`: it must be treated as untrusted and initialized with a clone.
- An agent does not approve profiles of untrusted repositories without the owner.

**Report.** `data.verify` contains:
- `profiles[{id, kind, path, builtin, commands, fingerprint, approved, status, reason, results[{name, argv, timeout_seconds, status, exit_code, duration_ms, log, tail, reason}]}]`;
- `summary` (commands per status, plus `not_run_profiles`);
- `log_dir`.

Command statuses: `PASS` (exit 0), `FAIL` (exit other than 0, reported), `TIMEOUT` (`exit_code` null; also a command that terminates exactly at the deadline), `ERROR` (missing program, unsafe directory, interruption, termination by signal, output left open by background processes; `reason` describes it). A profile that is not approved or has no commands is `NOT_RUN` and starts nothing. `NOT_RUN` is never `PASS`.

**Exit:**
- 0: everything `PASS`;
- 1: at least one `FAIL`, `TIMEOUT` or `ERROR`, or commands not started because of an interruption (`not_started`);
- 3: no failure but at least one `NOT_RUN` profile, or nothing run;
- 2: invalid config, approvals file or selected profile;
- 4: outside Git.

## Doctor and handoff (AXI-016)

Both commands only read. They do not write files, do not touch HANDOFF.md, PROGRESS.md or DECISIONS.md and do not update the Git index (`--no-optional-locks`).

**`axiom doctor [--root DIR]`.** `data.doctor` contains `root`, `checks[{id, level, message}]` and `counts`. The levels are `ok`, `warn` (drift or missing prerequisite: work can continue) and `fail` (invalid or unusable state).

| Check | ok | warn | fail |
|---|---|---|---|
| `env.git` | Git version | | |
| `git.head` | current branch | detached HEAD | |
| `config` | valid config | config absent | config unreadable or invalid |
| `manifest`, `manifest.file` | generated files unchanged | generated file missing or customized | invalid manifest |
| `tracker` | valid `tasks.json` | `tasks.json` absent | invalid `tasks.json` |
| `tracker.baseline` | | | requirements drift (different SHA-256) |
| `config.integration_branch` | | | config and tracker disagree |
| `git.integration_branch` | the branch exists | | the branch does not exist |
| `claim.branch` | | task IN_PROGRESS or REVIEW on a branch that does not exist locally | |
| `evidence`, `evidence.artifact` | artifacts present | | artifact not present as a file in the recorded commit |
| `verify.profile` | approved profile | profile without commands, not approved or modified after approval | |
| `env.program` | | program of a command not found | |

Exit: 0 without `fail`; 1 with at least one `fail`; 4 outside Git. Warnings also go to stderr.

**`axiom handoff [--root DIR] [--markdown]`.** Computes the resumption point from the real state, i.e. tracker and Git, on every request. It is not saved anywhere, so it cannot diverge from the state.

`data.handoff` contains:
- `project`, `revision`, `branch`, `head`, `integration_branch`;
- `dirty` (at most 20 lines of `git status --porcelain`) and `dirty_count`;
- `unmerged_branches` (not integrated into the integration branch);
- `status` (as `axiom status`);
- `claims[{id, status, owner, branch, claim_id}]`;
- `blocked[{id, reason, unblock_condition, continue_with, since}]`;
- `problems` (the doctor `warn` and `fail` checks).

`--markdown` prints the same content in brief. Exit: 0; 1 if `tasks.json` is missing or not readable (JSON or schema), because without state there is no resumption point; 4 outside Git. A `tasks.json` that can be read but does not pass validation (for example requirements drift) still produces the handoff with exit 0, and the errors appear in `problems` with level `fail`: it is exactly the state to resume from.

## Skills (M7)

### `axiom skills validate [--root DIR]` (AXI-029)

Reads the built-in skills and the project skills in `.axiom/skills/<id>/SKILL.src.md`. It writes nothing and does not need `axiom init` or a tracker. `data` contains `valid`, `skills[{id, version, origin, role, stack, extends, abstract, sha256}]` and `errors[{code, message}]`; `abstract: true` marks a base skill, usable only through a child. The report is printed on errors too. Exit: 0 valid; 1 at least one error, or unreadable or symlinked source directory; 2 invalid arguments.

**Source format.** A JSON object between `---` lines (unknown keys refused), then sections `## final|abstract|default: Title {#id}`. Headings of level 1-2, in any Markdown form, are reserved for sections; code fences start at column 1; HTML is refused outside fences and inline code; a title is plain text (letters, digits, spaces and `, . : ; ( ) ' / -`), cannot contain "mandatory", repeat another title or be `Purpose` or `Contract`; metadata is plain text on one line. The compiled file puts the `final` sections first, ordered by author from the base to the skill itself, whatever slot they fill; the introduction names only those of the base. No section or purpose of a child can therefore precede or hide a rule of its ancestors, and later text that contradicts one has no value. Only `name` and `description` in the front matter, required there by the format, come before. The source is UTF-8 without control, invisible or non-ASCII space characters; CRLF and LF give the same hash. Entries of `.axiom/skills/` starting with a dot are ignored.

| Key | Meaning |
|---|---|
| `id`, `version`, `description` | required; `id` equals the directory name; version `MAJOR.MINOR.PATCH` |
| `purpose` | free text |
| `role` | `implement`, `review` or `retrospective`; required without `extends` |
| `stack` | stack the skill specializes in |
| `extends`, `requires` | single parent; other skills it depends on |
| `inputs`, `outputs` | `[{"contract": "ChangeSet", "fields": ["head_sha"]}]` |
| `prerequisites`, `capabilities`, `evidence`, `review_levels` | lists; evidence types and levels are closed sets |

**Inheritance.** An omitted list is inherited; a declared list must contain everything the parent declares. A `final` section cannot be redefined; an `abstract` one must be filled; a `default` one can be replaced. A skill of role `implement` or `review` must descend from `implement-task` or `review-task`, which hold the mandatory rules.

**Contracts.** `TaskBrief`, `ChangeSet`, `EvidenceBundle`, `ReviewVerdict`, `ProcessData`, `ProcessImprovementPlan`; fields and types are in `internal/skills/contracts.go`. Validation checks every implementation/review pair: an input that nothing earlier supplies, or a missing output the core needs, is an error.

Error codes: `skill.*` (source and metadata, `base_required`), `section.*` (`title`, `html`, `final_override`, `abstract_unfilled`, `abstract_again`, `heading`, `outside`, `fence`, `duplicate`, `empty`), `inherit.*` (`dropped`, `role`, `stack`), `extends.cycle`, `requires.cycle`, `contract.*` (`unknown`, `fields`, `duplicate`, `input_unavailable`, `output_missing`, `evidence_type`).

### `axiom skills compile [--root DIR] [--adapters LIST] [--apply]` (AXI-030)

Without `--apply` it is a plan and writes nothing. Every usable skill (bases excluded) becomes a standard `SKILL.md` in `.agents/skills/<id>/`; the `claude` adapter adds an identical copy in `.claude/skills/<id>/`. Adapters come from `--adapters` (`none` for no copy), otherwise from `.axiom/config.toml`, otherwise from the last compilation; `--adapters` that contradicts the config is refused. Without `--root` the repository root is used, also from a subdirectory. If any skill is invalid nothing is compiled.

`data.plan` contains `root`, `adapters`, `skills[{id, version, origin, chain, source_sha256, sha256}]`, `actions` (as `axiom init`), `stale`, `conflicts`, `manifest_changed`; with `--apply` also `result{written, backup_dir}`. Same rules as `axiom init`: foreign and customized files are kept and the new version goes to `.axiom/proposals/`, replaced files are backed up, a failure is rolled back, symlinks are refused. Files whose skill or adapter is no longer selected are listed in `stale` and never deleted. Exit: 0; 1 write error (rolled back); 2 invalid input or skills; 3 conflicts.

`.axiom/skills.manifest.json` (to be versioned) holds `schema_version`, `adapters`, `skills` and `files[{path, skill, sha256}]`; it has no timestamps, so equal sources give equal bytes. It is validated as input: only paths this command generates are accepted. A checkout with CRLF is not treated as an edit. `axiom doctor` adds the checks `skills` and `skills.file` when the manifest exists.

### `axiom [--micro] skills resolve --task ID --role implement|review|retrospective` (AXI-031)

Options: `--root DIR`, `--stack S`, `--require-specialization`, `--capability NAME` (repeatable), `--markdown`. It writes nothing and does not need `axiom init`; in Micro it reads the Micro work. The directory is `--root` or the current one, as for every tracker command.

- **Stack:** `--stack`, otherwise the only code stack of `.axiom/config.toml`, otherwise the only detected one. `compose` and `generic` are not code stacks. With none or several, no stack is assumed.
- **Choice:** the skill specialized in that stack, otherwise the generic one with `fallback: true` and the `reason`. A project skill wins over the built-in one; two project skills for the same role and stack are ambiguous and refused.
- **Retrospective:** Macro only, and `--task` is the gate of the milestone.
- **Review level:** always `execution_mode` of the task. A skill that does not support it is refused; the level is never changed.
- **Capabilities:** each one must be a program on PATH with that name or be declared with `--capability`. Browser evidence also needs the capability `browser`. A declaration is not verified by Axiom. Capabilities and review levels of the required skills count too.

`data` contains `task`, `role`, `resolved` and `skill{id, version, origin, sha256, role, stack, stack_source, review_level, fallback, reason, capabilities, evidence, path, compiled}`; `compiled` is `current`, `outdated` or `missing`. `--markdown` prints the skill itself, for agents that do not read compiled files. Exit: 0; 5 not resolvable, with `errors[{code, message}]` (`resolve.specialization_missing`, `resolve.capability_missing`, `resolve.review_level`, `resolve.ambiguous`, `contract.*`, or the errors of invalid skills); 2 invalid arguments or unknown task; 1 unreadable tracker, config or skills directory.

### `axiom [--micro] skills lock` (AXI-032)

Binds the plan to the skills and the workflow its unfinished tasks use. Options: `--root DIR`, `--stack S` (`none` for no stack), `--task ID=[STACK][,required]` (repeatable; `ID=` removes the settings of that task). Settings not given are kept, those of deleted tasks are dropped; without a lock the stack is the project's only one. Without `--apply` nothing is written: `data` has `lock`, `fingerprint`, `current`.

- **Macro:** `--apply --expect-revision N --by OWNER --fingerprint PREFIX` (12+ characters) records the owner's approval of the fingerprint shown. The approver must be an authorized person (see `authorized_people` below). Axiom records a declared identity, it cannot prove it. A lock edited by hand is an invalid state, which a new lock repairs. Removing the whole lock by hand while no task is active is not detected: it is visible only in Git, like a manual change of `authorized_milestones`. An owner who holds a claim releases it before the skills change, or restores them.
- **Micro:** `--apply --expect-revision N` writes the lock into the plan, whose fingerprint covers it. Until `axiom --micro approve` only the writes of a changed plan pass (`release`, `block`, `unblock`).

`data` with `--apply`: `lock`, `fingerprint`, `needs_approval`, `reclaim` (active tasks claimed with other skills). Exit: 0; 2 invalid arguments or wrong fingerprint; 3 revision conflict, or a Micro lock already current; 5 a task that cannot be resolved, or approver not allowed.

**`execution_policy.skills`:** `workflow{version, sha256}`, `stack`, `skills{id: {version, sha256}}`, `tasks{id: {stack, required, implement, review}}` (settings, and the skills approved for each unfinished task), `approval{by, at, fingerprint}` (Macro only). `required` applies to implementation and review. A new version of Axiom that changes a built-in skill or the workflow needs a new lock.

**With a lock:**

- every transition, `--micro approve` and `import --format plan` are refused (exit 5; `import` exit 2, or 1 if the skills change during the write) while the workflow differs from the lock, or an unfinished task would use a skill other than the one approved for it, generic fallback included; `validate` and `doctor` report it. DONE tasks do not count. `import --format memento-v2` is not checked: it creates a tracker, and the first `claim` is refused if its lock is not current;
- tasks added after the lock (`import`, or a DONE task reopened after a new lock) do not block the others, but `claim` refuses them (`lock.task_not_locked`) until a new lock is approved. `--micro approve` refuses a plan with such tasks;
- `claim` resolves the skills of both roles and records them in `skills[{role, id, version, sha256, fallback, reason}]` of the task (`previous_attempts` keeps them). The capabilities of the implementation skill must be programs on PATH or declared with `claim --capability NAME`. Those of the review skill are checked by `skills resolve`, which the reviewer runs;
- `submit`, `review` and `done` are refused if the recorded skills are not the ones approved now: release the task, or block and unblock it, then claim it again;
- `skills resolve` uses the stack and the `required` flag of the lock; a different `--stack` is refused;
- `brief` of a task adds `skills`, or `skill_errors`.

Error codes: `lock.workflow_changed`, `lock.skill_changed`, `lock.task_not_locked`, `lock.claim_outdated`, `lock.not_approved`, `lock.invalid`, `lock.missing` (lock removed under a live claim).

**Typed evidence, with or without a lock.** A criterion may have `evidence_type` (`unit-test`, `integration-test`, `e2e`, `browser`, `static-analysis`, `build`, `inspection`, `document`). A PASS must then declare the same type (`AC_ID:ARTIFACT:PASS:browser`), otherwise exit 5; FAIL and NOT_RUN may omit it. The type is stored in `evidence[].type` and `brief` lists `required_evidence[{acceptance_id, type}]`. The type is a declaration: the committed artifact and the independent review stay mandatory.

**Findings.** `review --findings FILE` takes a JSON list of `{id, severity, blocking, category, phase, summary}`, plus `task` when several tasks are reviewed together. `severity` is P0-P3 (P0 and P1 always blocking, P3 never, D007); `blocking` is mandatory; `category` a lowercase word; `phase`, where the defect was introduced, is `requirements`, `design`, `implementation`, `verification` or `documentation`. A blocking finding excludes APPROVED. They are stored in `review.findings`. Exit 2 if malformed, also with repeated or differently cased keys.

**Compatibility.** All these fields are optional: without them `tasks.json`, fingerprints and output are those of 0.2.2. Axiom 0.2.2 and earlier refuse to read a tracker that has them; the Lite tracker reads it but refuses every write.

### Process journal and `axiom measure` (AXI-033)

Every Macro write by the Go CLI appends one line to `.axiom/journal.jsonl` before `tasks.json` is replaced, under the same lock; if the journal cannot be written, the write is refused. The file is to be versioned together with `tasks.json`. Micro keeps its own `events.jsonl`; the Lite tracker writes no journal.

- **Write event:** `{v: 1, kind: "write", at, revision, command, changed}`; `changed` holds the new state of each changed task: `id`, `milestone`, `execution_mode`, `review_block`, `status`, `attempt`, `head_sha`, `claimed_at`, `updated_at`, `evidence`, `review` (with findings), `blocker`. The command line is not recorded.
- **Interruption:** an event may exist for a write that never happened. `tasks.json` is authoritative: events beyond its revision are ignored, and of several events for one revision the last one counts.

`axiom measure start|end ID... --phase implementation|verification|review [--tokens N] [--root DIR]` appends `{v: 1, kind: "measure", at, revision, tasks, phase, mark, tokens}`. It changes neither tasks nor revision, so it takes no `--expect-revision`. An end needs an open start for the same tasks and phase (otherwise exit 3); a new start abandons an open one. Tokens are declared by the agent, on `end` only, for all the listed tasks together. `data` is the recorded event. Exit: 0; 2 invalid arguments or unknown task; 3 no open start, or lock held.

**Draft event:** `{v: 1, kind: "draft", at, revision, milestone, interim, sha256}`, added by `axiom retrospective plan` and by the automatic draft; `sha256` identifies the measured part (AXI-034).

**Reading the history.** `internal/process` merges journal, committed versions of `tasks.json` and the current file. Each step has its `source` (`journal` or `git`) and `exact: false` when unobserved revisions may have changed that task since its previous step: after a gap this holds for every task, until its next step or a version of `tasks.json` that confirms its state. Revisions that neither source shows are listed as `unobserved`, unreadable journal lines as `malformed`, measures without one end as `unmatched`.

### `axiom retrospective plan|check|record` (AXI-034), `choose|convene|vote|config|rollback` (AXI-036)

**Enabling.** `"retrospective": {}` in `execution_policy` of `tasks.json`: present in projects created by `axiom init`; existing projects add it in an explicit commit. Macro only. Without it nothing below happens by itself, but `plan` and `check` still work. Axiom 0.2.2 cannot read a tracker with this field. The Lite tracker does not close gates of such a tracker, and writes nothing while a retrospective is due.

**Automatic start.** When `done` closes a gate, the same write adds the milestone to `execution_policy.retrospective.due`; then the draft is written and `done` returns `retrospectives[{milestone, plan, next, error?}]`. If the draft fails, `error` says why, the exit code stays 0, the closure stands and the retrospective stays due. While it is due:

- `status` and `ready` have `retrospectives_due` and `handoff` a section for it;
- `ready` omits the tasks of every milestone with no task ever claimed, and `claim` refuses them (exit 5); a milestone already started goes on;
- `axiom --micro approve` refuses a new plan (exit 5; `tasks.py --micro approve` too). A plan with a task already claimed goes on and can be approved again after a change (D014).

Reopening a gate removes its milestone from `due` and `recorded`. If the retrospective was not concluded (due, or with a proposal without decision) the milestone goes in `reopened`, and new plans stay held until it closes again: `status`, `ready` and `handoff` show it in `gates_reopened`. Votes already cast on a change without a decision are recorded in a postponed decision; the team of the new retrospective votes again.

- `plan --milestone M [--replace]` writes `.axiom/retrospectives/M.json` (to be versioned), or `M.interim.json` while the gate is not DONE. In the file name, characters of the id other than letters, digits, `_` and `-` become `%XX` (`v1.0` gives `v1%2E0.json`). The draft is recorded in the journal, under the lock and before the file is written; the records of earlier drafts stay. A plan somebody worked on is replaced only with `--replace` (otherwise exit 2). `data`: `path`, `plan`.
- `check --milestone M [--interim]` computes the measured part again from what precedes the record of the last draft, and verifies the rest. `data`: `path`, `valid`, `errors`. Exit 0, or 5 when it is not acceptable: `retrospective.altered`, `retrospective.unrecorded` (no record of the draft in the journal), `retrospective.history_changed` (the history before the record is not the one of the draft, or a write or a measure that belongs before it comes after), `retrospective.outdated` (final plan only: a task of the milestone changed after the draft, as when the gate is reopened; start again with `plan --replace`), `retrospective.missing_data` (a cause based on a missing metric), `retrospective.unknown_metric`, `retrospective.incomplete`. Exit 2 if a key is repeated, or a field is not spelled exactly. Later events of other milestones do not change the result, whatever the clock does: the journal grows only at the end. Whoever rewrites both the journal and the plan by hand can still falsify them: that shows only in Git, where both are versioned. It needs the same history: a shallow clone, or revisions that were never committed, give a difference.
- `record --milestone M --by NAME [--person] --expect-revision N` repeats the check and moves the milestone to `recorded[{milestone, plan, sha256, by, at, changes[{id, current, options}], metrics, acceptance, team{run, rule, seats, votes}}]`: what is chosen does not need the file of the plan any more. If there are proposals, NAME becomes one of `process.agents`; `--person` says it is a person, who may also choose. Exit 3 if the gate is not DONE, the milestone is already recorded (its proposals are decided, not replaced) or retrospectives are not enabled, 5 if the check fails. It applies no proposal.
- `choose --milestone M --change ID (--option O | --new TEXT | --postpone) --by NAME --reason R --expect-revision N`: the choice of a person (D015). Every change has the options `keep` (the current rules), `proposed` and the ids of its `alternatives`; `--new` writes another one, a text or a `review_recalibration` as JSON. `keep` refuses the change; `--postpone` leaves the current rules for now, and a person may still choose later (any other choice is final for this retrospective, exit 3). Axiom carries out a recalibration; a person sees to anything else, and the reason says where. Only an authorized person chooses (exit 5).
- `convene --milestone M --agent NAME --expect-revision N`: the agent of the open AUTOPILOT or ADAPTIVE_AUTOPILOT run, whose scope includes M, convenes the team that votes in place of a person. `data.team`: `{run, rule, seats}`: `max_agents` ids that Axiom makes, one per agent. Exit 5 without such a run or when a person takes part, 3 when a team is there already.
- `vote --milestone M --change ID --agent ID --option O --reason R --expect-revision N`: one vote per agent and change, under the conditions of `convene` (exit 5). An option the team may not adopt cannot be voted (exit 5); `keep` always can. The last vote decides: the option that wins is adopted; without a winner, or if what won is no longer possible, the change is postponed. It is postponed too when `keep` wins on a change with an option that the team may not adopt: it holds nothing, and a person may still adopt it (D016). A team decides once for each recorded retrospective. An agent that stops working is replaced by another with the same id.
- `config [--max-agents X] [--rule plurality|majority|unanimity] --by NAME --expect-revision N`: settings of the teams convened from now on, in `execution_policy.retrospective` (`max_agents`, default 3; `rule`, default `plurality`). `plurality`: the most voted option, none on a tie; `majority`: more than half of the team; `unanimity`: all. Only an authorized person (exit 5).

**What a team may adopt.** Anything except changes to gates, mandatory checks, acceptance criteria and scope. An option says what it touches in `touches`, a list of `gates`, `checks`, `criteria` and `scope`, empty when none: with one of them, or without the field, only a person can choose it. A recalibration does not need the field, because Axiom checks what it does: the tasks must be in the scope of the run, and those of a milestone already started also need the process authorization of an adaptive run that is valid and covers the change, the class and the criteria, all measured completely. Without it, milestones already running keep their rules. While a `RESTORE-PREVIOUS-POLICY` has no decision, no team moves a task from DEEP to STANDARD.

**When a person takes part.** Without a run, or in a SUPERVISED one, a person chooses. In an autopilot run a person can step in until the last vote. From the first choice, or the rollback of a decision of the team, the changes left in the retrospective of that milestone are theirs, also if the gate is reopened and the retrospective made again. The retrospective of a later milestone starts from new data: its team may choose otherwise, also on the review level of the same tasks (D016).

- `rollback DECISION --by NAME --reason R --expect-revision N`: gives back the previous level to the tasks of the decision that have not started and were not changed since (`restored`, the others in `kept`). Who is not an authorized person, or works on a task, can only go back to the stricter level, and this does not count as a person taking part: the team goes on voting (`rollback.person` is false). Exit 3 when nothing can be restored.

**Recalibration.** `proposed` of a change that Axiom can carry out: `{"kind": "review_recalibration", "category": C, "risk": R, "from": "DEEP", "to": "STANDARD", "tasks": [ID...]}`, or from STANDARD to DEEP; never FAST. All the tasks must be of that class (`category` and `risk` of the task: optional, together, risk `low`, `medium` or `high`; `import --format plan` accepts them), at the level `from`, never claimed and not gates: otherwise nothing changes.

**Decisions** are in `process.decisions[]`: `{id, milestone, plan_sha256, change, outcome, option, by, reason, at, run, authorization, rule, votes[{agent, change, option, reason, at}], before, after, tasks[{id, from, to, rationale}], metrics[{id, value}], policy_version, rollback}`. `outcome` is `applied`, `refused` (`keep`) or `postponed`; for a team `by` is `team`, with run, authorization, rule and votes. `policy_version` grows with every change applied or rolled back. While a change of a recorded plan has no decision, no new plan starts, as while a retrospective is due, and `status`, `ready` and `handoff` list it in `decisions_due` with its options and, in an autopilot run, the agents that have not voted (D014). Votes cast before a person stepped in are in the decision of the person.

Other exit codes: 1 unreadable tracker or write error, 2 invalid arguments, unknown milestone or unreadable plan; for `plan` and `record`, 3 when another writer holds the lock and 4 in a secondary worktree.

**`ProcessImprovementPlan`, computed part:** `version`, `milestone`, `interim`, `as_of{revision, at}`, `coverage{revisions, observed, unobserved, malformed, unmatched_measures, notes}`, `configuration{milestone, review_policy, max_open_blocks, levels}`, `metrics`, `comparison{baseline, faster, slower, quality_worse, not_comparable}` with the milestone closed before (null if none; only metrics observed for all the tasks of both are compared, except that a lower bound is enough to call quality worse), `required_changes`. `tasks.delayed_by_dependencies` counts the tasks whose last dependency closed after the milestone began, provisional starts included; `time.start_delay` is zero for these. `time.elapsed` is missing if any first claim of the milestone was not observed. A task already begun when first seen (an imported backlog) has an unknown past: its times and counts are missing, not zero. A phase with a start and no end, or the opposite, is not complete.

**Written by the agent:** `summary`, `bottlenecks[{id, metrics, evidence, cause}]` (the draft proposes candidates without a cause), `changes[{id, bottlenecks, current, proposed, touches, alternatives[{id, description, proposed, touches}], rationale, risks, benefit, quality_impact}]`, `acceptance[{metric, op, value}]`, `rollback`. Acceptance and rollback are mandatory when there are changes.

**Metrics:** `{id, unit, value, by, sample, expected, source, reason}`. `value` is null, with a `reason`, when nothing was observed, and also when a partial count found none; a partial count above zero is a lower bound. Times are means over DONE tasks whose changes were all observed, with the mean per level in `by`.

| Id | Meaning |
|---|---|
| `time.implementation`, `time.verification`, `time.review` | phases declared with `axiom measure`; a phase of several tasks is shared evenly |
| `time.in_progress`, `time.in_review`, `time.blocked`, `time.integration` | elapsed time in the state, pauses included; integration is from the verdict to DONE |
| `time.start_delay` | from the closure of the last dependency, or the first claim of the milestone if later, to the first claim |
| `time.elapsed` | from the first claim of the milestone to the closure of the gate |
| `tasks.delayed_by_dependencies`, `tasks.blocked`, `tasks.reopened` | counts |
| `rounds.correction` | reviews that requested changes; one review of several tasks counts once |
| `findings.blocking`, `findings.gate_only` | blocking findings, all and at the gate, by severity, category and phase |
| `checks.missing` | mandatory checks not executed on DONE tasks: a PASS per criterion and the review of the mode |
| `levels.tasks`, `tokens.total` | tasks per level; declared tokens, with the total per level |

**Restoring the previous policy.** If a time improved and `tasks.reopened`, `checks.missing` or `findings.gate_only` increased, `required_changes` proposes the configuration of the previous milestone (`RESTORE-PREVIOUS-POLICY`). Removing it is an alteration.

### `axiom run authorize|revoke|start|stop|resume|status` (AXI-035)

Delegations and runs of the Macro backlog, in the optional object `process` of `tasks.json`: `{policy_version, agents[], authorizations[], runs[], decisions[]}`. Without it nothing changes. Axiom starts no agent. Axiom 0.2.2 cannot read a tracker with this object, and the Lite tracker refuses to write it.

- `authorize --kind development --agent NAME --milestone M... --mode MODE... [--expires TIME]`, or `--kind process ... --change review_recalibration --class CATEGORY/RISK... --criterion 'METRIC<=VALUE'...` (or `>=`): without `--by` and `--fingerprint` it records nothing and prints `proposal` with its `fingerprint` (id, kind, agent, milestones, modes, or changes with classes and criteria, expiry, requirements baseline). With `--by NAME --fingerprint FP --expect-revision N` it records that proposal. The milestones must be in `authorized_milestones` (exit 5), the approver must be an authorized person and not the agent (exit 5), another content or a fingerprint already used does not match (exit 2).
- `revoke ID --by NAME --reason R`: a run that works under this development authorization stops. Without its process authorization an adaptive run goes on, and its teams change no milestone already running.
- `start --agent NAME --mode SUPERVISED|AUTOPILOT|ADAPTIVE_AUTOPILOT --authorization ID [--process-authorization ID] [--milestone M...]`: the default scope is that of the authorization. Exit 5 without a valid authorization for this agent, mode and scope; `ADAPTIVE_AUTOPILOT` needs a process one too. Exit 3 while another run is active; a stopped run is ended by the new one.
- `stop --by NAME --reason R [--end]`: a stopped run can be resumed and still holds the claims. `--end` closes it for good and gives back the claims without a run, so only an authorized person can use it (exit 5). The agent may resume a stopped run, or replace it with a new one, while its authorization holds: to stop it for good, `revoke`.
- `resume --agent NAME`: only the agent of the run, and only if its authorizations still hold (exit 5).
- `status`: `run` (the open run, or null, with `problem` when nothing can be claimed and `process_problem` when no process change is possible), `authorized_milestones`, `authorized_people` and the whole `process` with the history. The other actions return the same data.

`agents` holds the names given as agents: whoever received an authorization, also revoked, or recorded a retrospective with proposals. They never act as a person. If the name of a person got there by mistake, the owner removes it in an explicit commit, like the other settings of `tasks.json`.

**Who decides as a person: `authorized_people`.** One check serves every decision reserved to a person: `run authorize`, `run stop --end`, `retrospective choose` and `config`, a `rollback` to lighter reviews, `skills lock --apply` in Macro and `--micro approve`. The name given with `--by`:

- must be in `authorized_people`, a list in `tasks.json` next to `authorized_milestones`. A name that is not known as an agent proves nothing: an alias nobody listed is refused;
- must not work here, even if listed: not in `process.agents`, not the `state_owner`, not the owner of a task that is not DONE (also of the Micro work, for its plan). Who works on a task releases it before deciding.

Names are compared without case and spacing; otherwise exit 5, and exit 2 for an empty one. Only the owner changes the list, by hand, in an explicit commit, like `authorized_milestones`: no command does. `axiom init` creates it empty, so nobody decides until the owner writes a name. A tracker made before 0.3.0 has no list: it stays valid, and what 0.3.0 adds is refused until there is one. Micro alone keeps working without a list, when there is no Macro backlog or it has no such field: then only who works here is refused. For a Micro plan the list is looked for in two places, the `tasks.json` checked out and the one committed on the work's branch, and the name must be in both when both have it. The committed one speaks alone when the other is missing, damaged or without a list. A list that is there but cannot be read (conflict markers, wrong type, null) has no names: the file must be repaired first. The error names the file that lacks the name. When neither place has a list, for example on a branch started before it, there is none. `validate` refuses empty or repeated names, and the list in a Micro plan (`people.invalid`). Axiom 0.2.2 cannot read a tracker with this field. The Lite tracker does not check who decides: it refuses every write of a backlog with this field, and the approval of a Micro plan next to a backlog that has it, or has `process`.

**Declared, not verified.** Axiom records the name it is given and cannot tell who runs the command. Authorizations, choices, rollbacks, ends of runs and approvals of a lock made by a person carry `identity: "declared"`; records made before have none. `validate` refuses any other value: nothing here verifies an identity, so nothing may claim it. An agent that signs with a listed name, or adds itself to the list, breaks the protocol and is visible only in Git.

With AUTOPILOT or ADAPTIVE_AUTOPILOT a development authorization includes the vote of a team on the retrospectives of its milestones; a process authorization is needed only to change milestones already running.

An authorization stops being valid when it is revoked, when it expires, and when `requirements_sha256` changes. While a run is open, `claim` refuses (exit 5) a milestone outside its scope, any claim when the run is stopped or its authorization is not valid, and the person who approved it as owner; `ready` omits those tasks, and `status`, `ready` and `handoff` show `run`. Work already claimed can be submitted, reviewed and closed. `validate` reports `run.invalid` when an authorization is not the one that was approved, or a run goes beyond it.

The names are declared: Axiom refuses an agent that approves itself, but cannot recognize one that uses the name of somebody else. The record stays in Git.
