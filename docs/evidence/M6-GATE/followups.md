# M6-GATE — non-blocking follow-ups (DEEP review AXI-028, round 1)

P3s not fixed (owner decision: no optional P3s).

1. `e2e/e2e_test.go`: the retry on exit 3 also recognizes texts containing "lock" other than the busy lock (limited to 300 attempts: it fails, it does not pass); `revision()` unused; two expected refusals check an exit other than 0 without the reason; `OpenFile` error ignored.
2. `docs/AXI-028-linux-evidence.md` in the package is the draft preceding the last two paragraphs of `linux-e2e.md` (runner dry run and reference to AC02).
3. `linux-e2e.md` §4: in `go test -race ./...` the `e2e` package is compiled but skipped (variables not set); the real run is in §3.
4. Inherited from the AXI-017 package: the test binaries contain the local GOROOT path; the native manifests report `"task": "AXI-024"`.

## DEEP review round 2 (APPROVED, head `61c4b26`, Windows evidence)

5. `docs/evidence/AXI-012/windows-20261209/` (commit 73a5de1, preceding AXI-028) still contains the unredacted Windows user name: already inventoried in `docs/evidence/PRIVACY-HISTORY.md`, to be handled with the history cleanup before the push.
6. `tests/native_package.py`: `"task": "AXI-024"` is hard-coded, so `report.json` and the manifests of the AXI-028 package report that label (cosmetic only; the original runner output is preserved).
7. The original (unredacted) evidence zip stays untracked in the repository root and is not ignored: explicit staging protects it; it is better to move it out of the repository.
