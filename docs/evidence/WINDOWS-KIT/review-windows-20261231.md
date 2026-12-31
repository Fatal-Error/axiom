# Native Windows run of 0.3.0 — review of its record (independent, fresh context, DEEP)

| Round | Head | Result | Findings |
|---|---|---|---|
| 1 | `cfe03f1` | APPROVED | R1-R5 P3, about the wording of the documents (`findings-windows-20261231.json`) |

The reviewer compared the files with the zip, also in a clone with `autocrlf=true`, counted the results again, rebuilt `axiom.exe` from `de59a02` with the same bytes, and ran the checks of the project with `go test -race`.

Not verified by the reviewer: the run itself, known only from its logs, which are not signed.
