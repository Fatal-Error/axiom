# MT-002 — evidence at 154b39e5a652cbab365b88fce76d9216efbbc2bc (round 2)

- `python3 tests/test_guides.py -v`: exit 0, 5 tests; commands and exit codes in mt002-guides.log
- 17 mutations of the README, each caught: 8 on map, links, contents, command table and options; 9 on the order of the blocks (no run start, a Micro line in the Macro block, validate in Micro only, no plan before approve, no branch before claim, no merge before done, milestone not authorized, no worktree, no revision)

| Criterion | Result | How |
|---|---|---|
| AC01 | PASS | every `sh` line and inline command of the README is run to the letter; each block is also run in order from its first line on a project of its own (test_blocks_of_the_readme_from_the_first_line). The table of commands equals the list printed by the binary |
| AC02 | PASS | test_readme_is_complete_and_its_links_lead_somewhere: entries of docs/, relative links, anchors |
| AC03 | PASS | read against CLI-CONTRACTS, SKILLS-GUIDE, OPERATING-GUIDE and the code |

Round 1. Class of F2 and F3: a block that fails when it is followed as a reader finds it, because the test ran its lines in projects already prepared for them. Other places with the same defect, found and corrected: Macro (authorization, branch, merge), Micro (writing the plan, worktree), retrospective (closing the gate). F1: table corrected from internal/lifecycle/decision.go. F4-F7 corrected. F8 is left as a follow-up: bash fences, second column of the command table and HTML links are not checked; the README has no such fence or link.

Limits: PowerShell blocks are not run here; external links are not followed.
