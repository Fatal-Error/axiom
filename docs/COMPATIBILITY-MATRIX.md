# Axiom — Tracker parity matrix (AXI-001)

Reference: `reference/memento/tasks.py` (original snapshot, unmodified) vs `scripts/tasks.py` (Axiom bootstrap).
Lines refer to `scripts/tasks.py`; reference equivalent in parentheses.
Note: the bootstrap is transitional (see `docs/BOOTSTRAP.md`); parity with the Go engine is verified by `tests/parity.py` (AXI-009, explicit deviations in docs/evidence/AXI-009/gate-evidence.md).

## Commands

| Command | Memento (reference) | Axiom bootstrap | Notes / difference |
|---|---|---|---|
| `validate` | `cmd_validate` (reference L251): schema errors, requirements sha256, milestone counts, anchor, dependencies, gates, blocks, cycles | identical (scripts L273) + additional invariants via pre-write check | Same contract; bootstrap adds validation before every write (`locked`/`write`, scripts L351-353) |
| `status` | `cmd_status` (reference L260): rev, counts per status, milestones, ACTIVE/BLOCKED, top-5 ready | identical | No functional difference |
| `ready` | `ready()` (reference L209): TODO + authorized milestone; provisional only same-block REVIEW deps; max_open_blocks | identical (scripts L231) | FAST never provisional? Note: the reference does not explicitly forbid provisional FAST in the code; the protocol forbids it — to be verified in Go |
| `brief` | `cmd_brief` (reference L282): task or review block; spec section, decision/compat mentions | identical + AXI-NNN refs | Reference uses MEM-NNN; bootstrap AXI-NNN (scripts L257) |
| `claim` | `do_claim` (reference L351): ready check, claim_id uuid4, attempt+1, base=HEAD, branch/worktree | identical | No functional difference |
| `submit` | `do_submit` (reference L363): IN_PROGRESS→REVIEW; head descends from base; artifacts exist | identical + artifact confined to the root, real file, committed at head, evidence reset before adding | Bootstrap adds: path confinement (scripts L400-405) and `t["evidence"] = []` reset (scripts L396) — the reference does not reset evidence on resubmit |
| `review` | `do_review` (reference L382): REVIEW→(APPROVED stays / CHANGES_REQUESTED→IN_PROGRESS); reviewer≠owner; type per mode; head match | identical | No functional difference |
| `done` | `do_done` (reference L407): deps DONE, PASS evidence, head⊆integrated, review APPROVED per head, gate busy check | identical + done requires the current integration branch (scripts L438-439); gate busy = status != DONE (scripts L456) instead of ACTIVE | Bootstrap: `done` only on main; the gate blocks if any task of the milestone is not DONE |
| `block` | `do_block` (reference L438): IN_PROGRESS/REVIEW→BLOCKED + blocker record | identical | No functional difference |
| `unblock` | `make_reset("BLOCKED")` (reference L448): reset to TODO, previous_attempts archived | identical | No functional difference |
| `release` | `make_reset("IN_PROGRESS")` | identical | No functional difference |
| `reopen` | `make_reset("DONE")` | identical | No functional difference |

## State transitions

| From → To | Command | Guard |
|---|---|---|
| TODO → IN_PROGRESS | `claim` | task ready (DONE deps or same-block REVIEW), authorized milestone |
| IN_PROGRESS → REVIEW | `submit` | head descends from base; artifacts valid and committed at head |
| REVIEW → REVIEW (review) | `review APPROVED` | reviewer ≠ owner; type per mode; head = submitted head |
| REVIEW → IN_PROGRESS | `review CHANGES_REQUESTED` | invalidates reviews of same-block dependents |
| REVIEW → DONE | `done` | deps DONE; PASS evidence per criterion; review approved on the exact head; gate only if milestone complete |
| IN_PROGRESS/REVIEW → BLOCKED | `block` | blocker record with owner and unblock condition |
| BLOCKED → TODO | `unblock` | dependents TODO/BLOCKED first |
| IN_PROGRESS → TODO | `release` | dependents TODO/BLOCKED first; previous_attempts archived |
| DONE → TODO | `reopen` | dependents TODO/BLOCKED first; previous_attempts archived |

## Domain invariants (validate, scripts L127-229)

- Schema: duplicate IDs rejected; milestone counts match; spec anchor for every task (`<a id="axi-NNN"></a>`).
- SHA-256 requirements baseline unchanged (coordinator must resync explicitly).
- Unauthorized milestones: only TODO allowed.
- FAST ⇒ no review_block; STANDARD/DEEP ⇒ review_block mandatory.
- TODO ⇒ claim_id null; ACTIVE/DONE ⇒ owner, claim_id, base_sha, claimed_at (+ head_sha if not IN_PROGRESS).
- BLOCKED ⇔ blocker set exactly.
- ACTIVE: deps DONE or same-block ACTIVE (provisional start).
- Review APPROVED + REVIEW + dep IN_PROGRESS ⇒ rework invalidates approval.
- REVIEW ⇒ evidence for every criterion (PASS/FAIL/NOT_RUN).
- DONE ⇒ integrated_sha; PASS evidence per criterion; deps DONE; review head = head_sha; reviewer ≠ owner; type per mode.
- Gate: DEEP, alone in review block, milestone match.
- Review block does not cross milestones.
- max_open_blocks (1) on ACTIVE blocks.
- Dependency graph acyclic.

## Key differences reference → bootstrap

| Aspect | Memento reference | Axiom bootstrap |
|---|---|---|
| Lock | `fcntl.flock` POSIX-only, file `memento-tasks.lock` in git-common-dir | `msvcrt`/`fcntl` per platform, `axiom-tasks.lock`, primary checkout only (git-dir == common-dir) |
| Evidence | file existence only | confined to the root, real file, committed at head (`git cat-file -e`) |
| Resubmit evidence | append without reset | `evidence=[]` before adding new evidence |
| Pre-write validation | validate in save() | validate also before every write (`write` → action → save) |
| done branch | any branch | only integration_branch (main) |
| Gate busy check | ACTIVE deps | any status != DONE |
| ID regex | MEM-NNN | AXI-NNN |

## legacy_done() — protocol v1 bypass

`legacy_done(task)` (scripts/tasks.py L117-119): DONE without `execution_mode` is treated as a v1 record and bypasses the review/mode checks in validate (L155, L195-209). No current impact (all tasks carry execution_mode); M1 must reject or migrate legacy records explicitly (R17).

## Known limits of the bootstrap (from M1, see BOOTSTRAP.md)

Windows lock untested; no native multi-process tests; no crash durability; claim fencing and CAS mandatory since 2026-12-08 (D010, Python Lite only; Go CLI read-only); no strict schema; no exact cumulative review range; no strong evidence provenance; no migration.
