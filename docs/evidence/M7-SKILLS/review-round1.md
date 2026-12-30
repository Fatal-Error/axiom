# M7-SKILLS — review round 1

Reviewer: block-reviewer-m7-skills-1 (fresh context, level DEEP). Range `426812c086f8..2e18d4580c67`.
Verdict: AXI-029 CHANGES_REQUESTED (F1), AXI-030 CHANGES_REQUESTED (F2), AXI-031 APPROVED, to be re-evaluated after the fixes.

| Id | Sev | Blocking | Category | Task | Finding |
|---|---|---|---|---|---|
| F1 | P2 | yes | correctness | 029 | A child can hide or counterfeit `final` sections in the compiled file: unclosed HTML comment, mismatched fence, line breaks in `purpose`, other heading forms, forged title |
| F2 | P2 | yes | security | 030 | The skills manifest accepts paths outside the repository; doctor then suggests deleting them |
| F3 | P2 | reclassified yes | contract | 031 | A project skill without `extends` wins over the built-in one and carries none of the base rules |
| F4 | P2 | reclassified yes | correctness | 031 | Capabilities and review levels of required skills are ignored |
| F5 | P2 | no | portability | 030 | A CRLF checkout makes every compiled file look customized |
| F6 | P3 | no | correctness | 029 | Invalid UTF-8 accepted: different files, same resolved hash |
| F7 | P3 | no | contract | 029 | Duplicate and differently cased JSON keys accepted |
| F8 | P3 | no | correctness | 030 | Doctor ignores an altered manifest |
| F9 | P3 | no | usability | 030 | `--adapters` can contradict the config |
| F10 | P3 | no | usability | 030 | `compile` from a subdirectory writes there |
| F11 | P3 | no | usability | 029 | A stray file such as `.DS_Store` blocks the compilation |
| F12 | P3 | no | usability | 031 | `--stack Go` silently means an unknown stack |
| F13 | P3 | no | correctness | 029 | Validation time grows exponentially with `requires` depth |
| F14 | P3 | no | docs | 031 | Skill text does not mention `--micro` |
| F15 | P3 | no | tests | all | Seven mutations survive the tests |

The reviewer reran gofmt, vet (linux, windows, darwin), `go test -race ./...`, `scripts/verify.py`: all exit 0. `axiom init` output identical before and after (464 lines). Not checked: native Windows and macOS, concurrent `compile --apply`, how a specific agent loads the file.

The coordinator reclassifies F3 and F4 as blocking: both let a skill escape mandatory rules. All findings are fixed in round 2.

Measured by the coordinator's harness: 286 s, 163843 tokens (reviewer agent).
