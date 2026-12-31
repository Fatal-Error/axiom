# MT-003 — reviews of the gate (independent, fresh context, DEEP)

| Round | Head | Result | Findings |
|---|---|---|---|
| 1 | `e11cd27` | CHANGES_REQUESTED | G1 P2: on Windows the tests of the old tracker fail with a working Axiom. G2, G3 P3. README approved |
| 2 | `add54d9` | CHANGES_REQUESTED | G1-G3 resolved. H1 P2, not caused by the correction: on Windows four Go tests of the commands wait forever on a full pipe. H2 P3, suspected |
| 3 | `1643de1` | APPROVED | H1 resolved. H2 P3 stays open. I1 P3, suspected: `core.fsmonitor=true` for the whole system may keep temporary folders in use |

The reviewer judged the two test files changed in `cmd/axiom` to be within the request: they do not touch the behaviour of Axiom, and both `axiom.exe` keep the same bytes. The reviewer also ran the Go tests, e2e and Lite with `autocrlf=true` and `symlinks=false`, as Git for Windows may set them: all pass.

Not verified by the reviewer: anything on native Windows, arm64, macOS.
