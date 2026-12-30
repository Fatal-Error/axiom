# M7-SKILLS — review round 2

Reviewer: block-reviewer-m7-skills-2 (fresh context, level DEEP). Range `426812c086f8..b8532fea1432`.
Verdict: AXI-029 CHANGES_REQUESTED (G1, G2); AXI-030 and AXI-031 APPROVED, heads to be refreshed because the fix touches shared code.

Round 1: F2-F15 resolved (F7 only for top-level keys). F1 still open through G1 and G2: it was never closed, so nothing reopened; open blocking findings went from four (F1-F4) to one root cause.

| Id | Sev | Blocking | Category | Task | Finding |
|---|---|---|---|---|---|
| G1 | P2 | yes | correctness | 029 | `final` sections can still be hidden: `purpose` as an open fence, no-break space before a fence, HTML inside a line |
| G2 | P2 | yes | correctness | 029 | A mandatory heading can still be forged with a no-break space |
| G3 | P2 | reclassified yes | correctness | 031 | Regression of F10: an explicit `--root` inside a larger repository is replaced by the outer one, so another tracker's level may be read |
| G4 | P3 | no | correctness | 029 | Lookalike titles |
| G5 | P3 | no | contract | 029 | Nested JSON keys not checked for repetition or case |
| G6 | P3 | no | usability | 029 | Autolinks and comments in inline code refused |

The coordinator reclassifies G3 as blocking: the level must always be the plan's. The reviewer reran gofmt, vet (three systems), `go test -race ./...`, `scripts/verify.py` (all exit 0) and ten mutations (all killed). `axiom init` identical before and after. Not checked: native Windows and macOS, concurrent `compile --apply`, browser rendering.

Fix by construction in round 3: the compiled file puts every `final` section, base first, before any text a child controls.

Measured by the coordinator's harness: 280 s, 134341 tokens (reviewer agent).
