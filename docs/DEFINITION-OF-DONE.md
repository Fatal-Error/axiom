# Definition of Done
Every task: dependencies DONE at closure, criteria matched to current SHA, evidence stored in repository, actual test commands/exit codes/limitations recorded, required checks rerun at integration, no unresolved mandatory failure, scope and security impact reviewed, documentation updated, independent review according to mode, integration SHA recorded and tracker DONE. No PASS based solely on inspection where execution is required. No fabricated evidence. Gate audits all tasks in milestone, FAST included; owner approvals only where explicitly required.

Go: targeted unit/integration tests, gofmt, go vet and go test when toolchain available; full suite at milestone gates, no arbitrary coverage target. Concurrency: subprocess tests on native Windows/Linux; atomicity and race evidence. Installer: temporary repos, paths with spaces/Unicode, existing docs, idempotency, backup, failure/recovery, no global installs. CLI: JSON contracts, exit codes, no prompts in headless. TUI: keyboard, resize, cancel, terminal restoration, no-color. Distribution: checksums, native smoke, dependency/license checks after license approval. Documentation: links, schema, examples. Required missing tool blocks closure, not silently skipped.

## Review closure and findings (D007)

A task is not closed with open P0/P1 findings, nor with P2 findings that compromise requirements, acceptance criteria, security, correctness or invariants. Non-blocking P3 findings are recorded as follow-ups (task/commit/review) and do not block closure; non-blocking P2 findings remain documented technical debt. Integrated code must match the commit actually approved: the merge integrates only the approved content.

## Micro mode (D009)
In Micro mode, evidence may stay uncommitted only under `.axiom/evidence/`, bound to the submitted head and to the SHA-256 recorded at submit and rechecked at review and done; this is the only exception to "evidence stored in repository". Micro work is complete when its final validation gate is DONE.
