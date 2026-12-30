# M7-RETRO — follow-ups (P3, not blocking)

- F13 (round 1, AXI-034): `validate` and `doctor` do not verify the recorded SHA-256 of a retrospective again. Later edits stay visible in Git.
- H2 (round 3, AXI-034): `random_test.go` has no oracle independent of the engine, and does not cover joint or half measures, releases, interrupted writes and equal seconds.
- H3 (round 3, AXI-034): two CHANGES_REQUESTED of one reviewer on one task in the same second count as one round.
- K3 (round 5, AXI-034): an approved Micro plan can be replaced in place by a different one and approved again while a retrospective is due (Go and Lite). Resolved in AXI-036: only a plan with a task already claimed counts as running.
- L1 (round 6, AXI-034): Lite `status` and `ready` do not show a due retrospective. It ends for this repository with AXI-037.
- L2 (round 6, AXI-034): no test has two due milestones.
