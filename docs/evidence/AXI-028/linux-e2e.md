# AXI-028 — Final Macro and Micro acceptance test: Linux (AC01) and Windows package (AC02)

Commit under test: `bb7cec5cff9790b120c5dfe936dabea4e7bb3df8` (branch `axiom/m6-gate`, base `dd7d557` with AXI-026 and AXI-027 DONE). Toolchain `go1.27.4`, Linux amd64.

## AC01 — Linux, distribution binary: PASS

1. **Distribution:** `python3 scripts/dist.py --out <dir>` → `0.0.0-dev+bb7cec5cff97`, 6 targets; distribution `SHA256SUMS` `a7622eb8cd62cbb623d14a9c921431beb015309e02ea4fc90ecb32e7e7aee86b`.
2. **Installation:** `sh install.sh --dist <dir> --prefix <isolated prefix>` → exit 0, `installed …/axiom (0.0.0-dev+bb7cec5cff97)`. Installed hash `e1fd2707df0b835669fef50f733ae4f2eb5c82168207aaef953038b92480e323` = `linux-amd64/axiom` of the distribution. `axiom version` → `go1.27.4 linux amd64`.
3. **E2E acceptance test (`e2e/e2e_test.go`):** uses only the installed binary, each command in a distinct process. Command:
   `AXIOM_E2E_BIN=<prefix>/axiom AXIOM_E2E_EXISTING=<clone of gatling.bundle at 96c7632> go test -count=1 -v ./e2e`
   Run 3 times, exit 0 each time: `TestE2ENewProject` PASS, `TestE2EExistingProjects/gatling` PASS. The existing project is a clone of the source and is cloned again inside the test: the snapshot of the source before and after matches, never the real repository.

   For each project (new: `git init`; existing: Gatling, Lite tracker with 49 tasks and GAT-001 BLOCKED):
   - **Adoption:** `init --plan`, `init --apply --adapters claude`, `validate`. The Micro rules are in `AGENTS.md` or, if `AGENTS.md` belongs to the project, in the proposal `.axiom/proposals/AGENTS.md`.
   - **Macro:** the owner authorizes milestone `E2E` (commit). E2E-001 STANDARD and gate E2E-002 DEEP: claim on a branch, commit, submit with committed evidence, owner review rejected, independent review, merge, `done --integrated`. Then `validate` and `doctor` exit 0.
   - **Micro** (4 micro-tasks on the new one, 3 on the existing one, plus the DEEP gate):
     - `new`; the draft cannot be claimed; `validate` gives the fingerprint; `approve --fingerprint`.
     - One worktree per agent. Each agent claims its micro-task in a **distinct, concurrent process**, while 3 processes contend for MT-001: **a single winner**.
     - All commit in the worktree and **submit concurrently** with local SHA-256 evidence. Final revision = initial + 2·n: **no lost writes**; n+1 `claim` events.
     - Review, merge, `done`, gate claim/submit/review deep/done → `completed`.
     - Macro `tasks.json` byte-identical before and after; no Micro file visible to Git; `validate` exit 0.
4. **Regressions:**
   - `go vet ./...` exit 0;
   - `GOOS=windows go vet ./...` exit 0;
   - `go test -race -count=1 ./...` exit 0 (10 packages, including `e2e`, the AXI-026 Micro tests and the Macro suite);
   - `python3 scripts/verify.py` `2/2 PASS`.
5. **Existing project initialized with the previous CLI:**
   - Initialized with distribution `0.0.0-dev+01b5d8293f65`, whose protocol says "Micro mode … not yet available".
   - `axiom init --apply` of the new distribution gives `update` on `AGENTS.md` and `docs/DEVELOPMENT-PROTOCOL.md`, both managed and not customized, and leaves the other files unchanged.
   - The protocol contains `axiom --micro new`, `validate` is OK and `--micro new` starts.
6. **Uninstallation:** `install.sh --uninstall --prefix …` exit 0, binary removed.

Limitations: a single real existing project (copy of Gatling); the Axiom repository is not used as an existing project because its open milestone would take up the only allowed review block. macOS: BLOCKED, no machine available.

Dry run of the native runner on Linux (`tests/native_package.py --goos linux`, `run-native.sh` on the clean checkout of `bb7cec5`, with `AXIOM_E2E_BIN` and `AXIOM_E2E_EXISTING` as in the Windows package): exit 0, `pass=138 fail=0 skip=0`, `TestE2EExistingProjects/gatling` PASS, checkout clean after the run.

AC02 (single Windows package): `windows-package.md`.
