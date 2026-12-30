# M7-RETRO — review round 5

Reviewer: block-reviewer-m7-retro-5 (fresh context, level DEEP). Corrections `4f6ba20cbf65..89bb14a057f9`, block from `9b27a0c7ff5d`.
Verdict: AXI-034 (`89bb14a057f9`) CHANGES_REQUESTED, 1 blocking finding. The approval of AXI-033 stands with this round's change to `lastDraft`.

I1-I4 are resolved; no return of F1-F12, G1-G5, H1 was seen (suite and diff; the original reproductions were not all repeated).

| Id | Task | Sev | Blocking | Category | Phase | Finding |
|---|---|---|---|---|---|---|
| K1 | 034 | P2 | yes | contract | implementation | A due retrospective also stops a later milestone that is already running, against D014 and "plans already running go on" in AC04. The hold is older than this round; the rewording of AC04 in this round made the contradiction explicit |
| K2 | 034 | P3 | no | documentation | implementation | `handoff` and a comment still describe the old rule ("later milestones wait") |
| K3 | 034 | P3 | no | integrity | design | Introduced by this round: an approved Micro plan can be replaced in place by a different one and approved again while a retrospective is due. It still needs the user's approval of the new fingerprint |

The reviewer ran every check (exit 0) and 17 mutations: 16 killed, the survivor is the correction of K1. Not checked: native Windows and macOS, shallow clones, merged journals, a real kill.

## Outcome

The product owner authorized the rounds after the fifth unless a correction introduces a blocking defect, a resolved one returns, or an owner's choice is needed. K1 is older than the corrections, nothing returned, and D014 already decides it: round 6 follows. K2 is corrected with it, K3 is a follow-up.
