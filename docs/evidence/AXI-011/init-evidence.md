# AXI-011 — Safe init and templates — evidence

Branch `axiom/m2-init`, provisional claim (AXI-010 in REVIEW, same M2-INIT block). Code: `internal/project/init.go`, `templates/` (embedded files, version 0.1.0), `axiom init` command in `cmd/axiom/main.go`, `store.SyncDir` exported. Contract and backup/recovery procedure: docs/CLI-CONTRACTS.md, section "Init".

## Commands (Linux x86_64, local Go 1.27.4, GOTOOLCHAIN=local GOFLAGS=-mod=readonly)

| Command | Result |
|---|---|
| `gofmt -l cmd internal templates` | no files |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, lifecycle, project, store, templates) |
| `python3 scripts/verify.py` | 2/2 PASS |
| Smoke on a temporary repository with a pre-existing `AGENTS.md`: `axiom init --plan --adapters claude`, `--apply`, new `--apply` | plan: AGENTS.md keep-foreign with proposal, 10 create; apply: 12 files written and backup; second apply: nothing written, no backup; `tasks.py validate` and `axiom validate` on the generated tracker: OK |

## AC01 — idempotent second run; customizations and tasks intact

- `TestInitIdempotentAndPreservesCustomizations`: `--plan` does not write; the generated tracker is valid for the Go domain; the second apply does not write, creates no backup and leaves the tree identical; after customizing `AGENTS.md`, modifying `tasks.json` (authorized milestone) and `docs/PROGRESS.md`, the apply leaves them intact (keep-customized with proposal, keep-project) and the next one is again a no-op.
- `TestInitUpdatesUnmodifiedManagedFilesWithBackup`: an unmodified managed file written by a previous template is updated, with the original in the backup's `files/`, journal `complete` and `.axiom/backup/.gitignore`.
- `TestInitNeedsExplicitInputForAmbiguities`: ambiguous integration branch, invalid branch and unknown adapter refused (input); the written config becomes authoritative and a contradictory option is refused; the templates report the configured branch.
- `templates`: `TestAutonomySectionMatchesProtocol` (Autonomy section identical to docs/DEVELOPMENT-PROTOCOL.md, D010), `TestRenderReplacesEveryPlaceholder`.

## AC02 — collisions, symlinks, path traversal and partial failure; backup and recovery documented

- `TestInitCollisionsAndForeignFiles`: foreign `CLAUDE.md` kept with proposal and not recorded in the manifest; `GEMINI.md` identical to the template adopted without rewriting; files created only once are not in the manifest.
- `TestInitRefusesSymlinksAndUnsafePaths`: symlink on the file, symlink on a parent directory (`docs`), `.axiom` symlink, `.axiom/proposals` symlink, directory in place of a file and file in place of a directory → conflict, `--apply` refuses, repository and external directory identical byte for byte. Traversal: manifest with `../victim.md` and config with `tracker = "../tasks.json"` refused as input; `unsafePath` refuses `../x`, absolute paths, `a/../../x`, backslash and empty.
- `TestInitPartialFailureRollsBack`: scenario with update (backup), proposal, re-creation and manifest; the failure is injected before **each** write in turn; each time the project stays identical to the initial state, the journal is `rolled-back` and the next apply completes.
- Automatic and manual backup and recovery documented in docs/CLI-CONTRACTS.md.

## Round 2 (DEEP review M2-INIT, CHANGES_REQUESTED)

- P2-1 (blocking): `templates.Render` used `strings.ReplaceAll` in map order; now `strings.NewReplacer` in a single pass. Tests: `TestRenderIsDeterministic` (placeholder-like values inserted literally, 50 identical renders) and `TestInitIdempotentWithPlaceholderLikeValues` (project `P{{integration_branch}}{{project}}`: 10 successive applies without writes, identical tree).
- P2-2 (non-blocking, fixed): `data.plan.ambiguities` reports the discovery ambiguities; test `TestInitPlanReportsDiscoveryAmbiguities`.
- Remaining P3: docs/evidence/M2-INIT/followups.md.

## Limitations

- Replacement of a directory with a symlink between the check and the write (concurrent local attack) is not excluded; paths are rechecked right before each write and the rename never writes through a final symlink.
- An interruption of the process during apply leaves the journal `in-progress`: recovery is manual (documented procedure), not automatic.
- Micro mode is not in the Go CLI: the templates state it (Axiom Lite `scripts/tasks.py --micro`).
- Windows/macOS not verified (AXI-024).
