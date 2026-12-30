# M7-SKILLS — review round 4

Reviewer: block-reviewer-m7-skills-4 (fresh context, level DEEP). Range `426812c086f8..d6afbea4bba1`.
Verdict: APPROVED for AXI-029, AXI-030 and AXI-031. No blocking findings.

F1, H1, H2, H3 resolved; H4 resolved except for whitespace variants (J1). The order of the mandatory rules was checked on 72 combinations of parents, chains and slots.

| Id | Sev | Blocking | Category | Task | Finding | Follow-up |
|---|---|---|---|---|---|---|
| J1 | P3 | no | contract | 029 | Titles compared without collapsing spaces; homoglyphs of "mandatory" accepted | open |
| J2 | P3 | no | hardening | 029 | A code span that starts inside an autolink lets a line with a live HTML tag pass; the rules stay first and intact in the text | open |

The reviewer ran gofmt, vet (three systems), `go test -race ./...` (e2e, lifecycle, project, store and verify from the Go test cache), `scripts/verify.py`, all exit 0, and 12 mutations, all killed. `axiom init` compared with the base on one Go repository: identical. Not checked: native Windows and macOS, concurrent `compile --apply`, real browser rendering.
