# M6-WIN — follow-ups from the DEEP review of AXI-027 (APPROVED, deep-reviewer-axi027)

No blocking findings. Per decision D011 the P3s are not fixed.

- **P2, non-blocking debt (preexisting, not worsened).** `internal/store/save.go`, `PublishNew`: on Windows, if a scanner holds the new file open without `FILE_SHARE_DELETE`, `os.Link` succeeds but the subsequent `os.Remove(tmp)` fails. `PublishNew` therefore reports an error even though the file was published.
  - In `init` the created file remains, while the journal reports "rolled-back".
  - In `store.Create` an error is reported, but `tasks.json` already exists: the next command answers ErrExists and no data is lost.
  - Possible fix: ignore the `Remove` error after a successful link, because the callers already have `defer os.Remove`.
- **P3.** `internal/store/replace.go`: the growth of `delay` is not capped. With `ReplaceTimeout` beyond ~3.8 s the loop spins without waits; with the default value of 2 s the problem does not occur.
- **P3.** The AXI-027 evidence cites the AXI-017 log, which is on the branch `axiom/m3-gate` (commit c218fd6).
- **P3.** The retry lengthens the interval between `init`'s plan and the replacement by up to 2 s. The `os.Remove` rollback of created files is not retried: if it fails, the result is nonetheless recorded truthfully as "rollback-failed". The same limit on Windows applies to `scripts/tasks.py` (`os.replace`), the temporary tool, which stays out of scope.
