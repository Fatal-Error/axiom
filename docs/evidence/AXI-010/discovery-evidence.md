# AXI-010 — Repository discovery and configuration — evidence

Branch `axiom/m2-init` (base edc6ac0). Code: `internal/project/detect.go`, `internal/project/config.go`, `axiom detect` command in `cmd/axiom/main.go`. Contract: docs/CLI-CONTRACTS.md, section "Discovery, config and manifest".

## Commands (Linux x86_64, local Go 1.27.4, GOTOOLCHAIN=local GOFLAGS=-mod=readonly)

| Command | Result |
|---|---|
| `gofmt -l cmd internal` | no files |
| `go vet ./...` | exit 0 |
| `go test -race -count=1 ./...` | exit 0 (domain, lifecycle, project, store) |
| `python3 scripts/verify.py` | 2/2 PASS |
| `go run ./cmd/axiom detect` on the Axiom repository | exit 0: stack go@., integration branch main, adapters claude/copilot/gemini, no ambiguity, `open_fields` empty |

## AC01 — Go/Rust/Node/PHP/Python and mixed monorepo; explicit ambiguities

- `TestDetectPolyglotMonorepo`: go and compose at the root, rust, php, two node, python at depth 4; excluded `node_modules`, hidden folders, depth 5 and a symlinked `go.mod`; `monorepo=true`; explicit ambiguity for node+python in the same folder; adapters and documents detected; proposed config valid.
- `TestDetectIntegrationBranchAmbiguities`: main and master both present → no choice, ambiguity, `open_fields=[integration_branch]`; no conventional branch → ambiguity; repository without commits → current branch; detached HEAD reported; nested repository reported and not inspected; directory outside Git refused.
- `TestConfigRoundTrip`, `TestConfigParseRejects` (15 cases), `TestConfigValidate`, `TestManifestStrict` (11 cases): versioned config and manifest, deterministic rendering, strict parser and validation.

## AC02 — no reading of secrets nor execution of project code

- By construction: detection uses only `filepath.WalkDir` (names and types) and `os.Lstat`; no project file is opened. Git read-only through `store.GitOut` (`GIT_*` variables removed).
- `TestDetectReadsNoContentAndRunsNoCode`: `package.json`, `setup.py`, `.env` and `config/credentials.json` made unreadable (chmod 000) → the stacks are still detected by name and no error. `preinstall`/`postinstall` scripts, `setup.py`, `Makefile` and a `core.fsmonitor` hook write a sentinel file if executed; positive control: `git status` triggers the trap; after `Detect` the sentinel does not exist.

## Limitations

- Unreadability test skipped if run as root (permissions do not constrain root).
- Detection does not distinguish declared workspaces (e.g. `workspaces` in package.json) because that would require reading the files: folders with markers are reported individually.
- Windows/macOS not verified (AXI-024).
