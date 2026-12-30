# M7-SKILLS — review round 3

Reviewer: block-reviewer-m7-skills-3 (fresh context, level DEEP). Range `426812c086f8..6b3c05c34c91`.
Verdict: CHANGES_REQUESTED for AXI-029 (H1), AXI-030 (H1), AXI-031 (H2).

G2, G5, G6 resolved; G1 and G3 resolved for the reported cases only; G4 partly resolved. F1 has been open since round 1.

| Id | Sev | Blocking | Category | Task | Finding |
|---|---|---|---|---|---|
| H1 | P2 | yes | correctness | 029, 030 | A child can fill a base `abstract` or `default` section as `final`: its text keeps the base's position and precedes base rules; with a code-span form the scanner misses, rendered HTML can hide them |
| H2 | P2 | yes | correctness | 031 | Without `--root`, `skills resolve` moves to the Git top level while the tracker commands use the current directory: another tracker's review level may be read |
| H3 | P3 | no | correctness | 029 | Entity-encoded "mandatory" accepted in a title |
| H4 | P3 | no | contract | 029 | Repeated titles within one child, or equal after rendering, accepted |

The reviewer reran gofmt, vet (three systems), `go test -race ./...`, `scripts/verify.py` (all exit 0) and seven mutations (all killed). `axiom init` unchanged. Not checked: native Windows and macOS, concurrent `compile --apply`, real browser.

## Why the block stops here (D007)

Blocking findings by round: 4 (F1-F4), 2 root causes (F1 through G1/G2; G3), 2 (F1 through H1; H2). F2, F3 and F4 are closed, but round 3 did not lower the count: F1 is still open and H2 is the remaining half of G3, a regression of the F10 fix. The protocol asks for fewer open blocking findings at every round, so the tasks are blocked until the owner decides on round 4.

## Fix ready for round 4 (not applied)

1. `compile.go`, `Render`: order `final` sections by their author's position in the inheritance chain (`From`), not by slot. The introduction names only the rules of the base; a child's own `final` sections follow them.
2. `parse.go`, `visible`: with a run of two or more backticks, or an odd number of them, drop nothing before looking for HTML.
3. `cmd/axiom/skills.go`: only `compile` and `validate` move to the repository root; `resolve` uses the directory as given, like `status` and `claim`.
4. H3, H4: refuse `&` and trailing `#` in titles, compare titles within the same source, reserve `Purpose` and `Contract`.
5. Tests: a child that fills `conventions` as `final`, with order checked by author, on every built-in base; `resolve` from a subdirectory with its own tracker; a mutation for each.

Measured by the coordinator's harness: 151 s, 144111 tokens (reviewer agent).

Owner's decision, 2026-12-30: round 4 authorized ("autorizzo il round 4, procedi").
