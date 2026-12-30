---
{
  "id": "milestone-retrospective",
  "version": "1.0.0",
  "description": "Retrospective of an Axiom milestone: turn measured process data into a ProcessImprovementPlan. Use it as soon as a milestone gate is DONE, or before the gate for an interim one.",
  "purpose": "Find what slowed the milestone down or let defects through, and propose changes that can be measured and undone.",
  "role": "retrospective",
  "inputs": [{"contract": "ProcessData", "fields": ["milestone", "metrics", "coverage"]}],
  "outputs": [{"contract": "ProcessImprovementPlan", "fields": ["milestone", "metrics", "bottlenecks", "changes", "acceptance", "rollback"]}],
  "prerequisites": ["the gate of the milestone is DONE, or an interim retrospective is wanted"],
  "capabilities": ["git"],
  "evidence": ["inspection", "document"],
  "review_levels": ["FAST", "STANDARD", "DEEP"]
}
---
## final: Start {#start}

- Run it at once when `axiom done` closes a gate or `axiom status` lists `retrospectives_due`, in every run mode and without asking. No new plan starts before it is concluded.
- `done` writes the draft in `.axiom/retrospectives/`. If it is missing or its data are old, run `axiom retrospective plan --milestone M`; add `--replace` when the plan there belongs to an earlier closure of the gate. Before the gate is closed the same command writes an interim plan, which is checked but never recorded.
- Commit the draft and `.axiom/journal.jsonl`, which records it, before you write in the plan: Git then shows what was added. Every new draft adds its own record, and only the last one counts.

## final: Data {#data}

- Do not change what the core computed: `coverage`, `configuration`, `metrics`, `comparison`, `required_changes`. `axiom retrospective check` computes them again and refuses any difference.
- A metric with `value` null is missing, not zero. Say so, and never base a cause on it. A metric with a `reason` is partial: read `sample` and `expected` before you conclude.
- Elapsed times include pauses. Before you call a time a bottleneck, look at what happened in it.

## final: Causes {#causes}

- For each bottleneck write the evidence and the cause. Check the cause in reviews, evidence files and commits, and name them. If the data do not show the cause, say which measurement is missing instead of guessing.
- Remove a candidate that is not a bottleneck. Add the ones the draft did not see.
- A short milestone or one with little data may have no bottleneck and no change: then the summary says why.

## final: Proposals {#proposals}

- Each change names its bottlenecks and gives current and proposed configuration, rationale, risks, benefit and impact on quality.
- To let Axiom carry out a change of review level, `proposed` is `{"kind": "review_recalibration", "category": ..., "risk": ..., "from": "DEEP", "to": "STANDARD", "tasks": [...]}` (or back), with tasks of that class never claimed. Any other change is adopted as a rule: say what to do.
- Make each change a real choice: `proposed` is what you recommend, `alternatives` are the other sensible options, each with `id`, `description` and `proposed`. Keeping the current rules is always an option: do not list it.
- Say in `touches` whether an option concerns `gates`, `checks` (mandatory ones), `criteria` (acceptance) or `scope`: `[]` when none. Without it, or with one of them, only a person can choose it. A `review_recalibration` does not need it.
- Never propose fewer mandatory checks, weaker acceptance criteria, a lighter gate, self-review, wider authorizations or edits to closed work.
- `acceptance` lists the metrics, with operator and value, that decide whether the changes stay. `rollback` says how to go back and when: at least if regressions, missing checks or blocking findings at the gate increase.
- When times improved and quality got worse, the core adds the change that restores the previous policy. Discuss it in the summary, do not remove it.

## default: Where to look {#focus}

Compare review rounds with the kind of defect found, waiting with the order of the tasks, the cost of each level with what its reviews found.

## final: Closing {#closing}

- Run `axiom retrospective check --milestone M` until it passes, commit the plan and the journal, then `axiom retrospective record --milestone M --by NAME --expect-revision N`.
- Recording approves nothing. No new plan starts before every change has a decision; plans already running go on with their rules.
- Without a run, or in a SUPERVISED one, the person chooses. For each change show the problem, the options with their effects and the one you recommend, keep included, and ask for one of them or another in the person's words. Record the answer with `axiom retrospective choose --by <person>`. Never choose in the name of a person.
- In an AUTOPILOT or ADAPTIVE_AUTOPILOT run convene the team at once: `axiom retrospective convene`, then start one independent agent with fresh context per id. Neither the coordinator nor who wrote the plan votes. Give each the plan, the evidence and its id, not the votes of the others or your preference.
- Whoever votes reads the evidence and chooses what is best for the project and its improvement, never what is easier for the agents or gets around a check, and gives the reason with `axiom retrospective vote`. When unsure, `keep`.
- If a person steps in, stop the vote: the choices left are theirs.
- At the end tell the person what was decided and which changes were postponed: those may still be adopted with `choose`.
