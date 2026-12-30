# M7-RETRO — review round 1

Reviewer: block-reviewer-m7-retro-1 (fresh context, level DEEP). Range `9b27a0c7ff5d..a9b3c4bf38a6`.
Verdict: AXI-033 (`af5ce2f674e6`) APPROVED; AXI-034 (`a9b3c4bf38a6`) CHANGES_REQUESTED, 4 blocking findings. Changes to `internal/process/history.go` made for F3 must be covered by round 2.

| Id | Task | Sev | Blocking | Category | Phase | Finding |
|---|---|---|---|---|---|---|
| F1 | 034 | P2 | yes | integrity | implementation | `check` and `record` accept altered metrics hidden behind duplicate or case-variant JSON keys |
| F2 | 034 | P2 | yes | correctness | design | A milestone id such as `v1.0` cannot name the plan file: its retrospective is due forever and later claims are refused |
| F3 | 034 | P2 | yes | correctness | implementation | A gap of revisions counts only for the task changed right after it: other tasks show unobserved changes as complete zeros |
| F4 | 034 | P2 | yes | correctness | implementation | `time.elapsed` is complete even when the first claim was not observed |
| F5 | 034 | P2 | no | correctness | design | Partial times are compared, and may trigger the restore proposal |
| F6 | 034 | P3 | no | accuracy | documentation | M6.json: the package was prepared at 18:51, before the approval; the saving is at most 38 minutes; a wrong commit reference |
| F7 | 034 | P3 | no | correctness | implementation | Honest plans fail after a measure in the same second, a malformed journal line or an unreadable commit added later |
| F8 | 034 | P3 | no | correctness | implementation | One event with the clock ahead hides every later event from the draft |
| F9 | 034 | P3 | no | correctness | implementation | Two verdicts of one reviewer in the same second count as one |
| F10 | 034 | P3 | no | correctness | implementation | Findings of a joint review on one task leave the others "without structured findings" |
| F11 | 034 | P3 | no | security | implementation | `check` and `record` follow a symlinked `.axiom/retrospectives` |
| F12 | 034 | P3 | no | documentation | documentation | `tasks.delayed_by_dependencies` counts provisional starts: not stated |
| F13 | 034 | P3 | no | integrity | design | The recorded SHA-256 is never verified again |

The reviewer recomputed the metrics of M2 and M6 and the counts of AXI-033-AC02 from Git (all match), ran every check (exit 0) and 10 mutations (all killed). Not checked: native Windows and macOS, a real kill, divergent branches with the same revision, shallow clones.
