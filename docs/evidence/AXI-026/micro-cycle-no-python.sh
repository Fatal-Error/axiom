#!/bin/sh
# AXI-026 AC02: a project initialized with `axiom init` completes a Micro cycle
# with the axiom CLI only. Run with a PATH holding axiom, git and POSIX tools,
# no Python: env -i HOME=$HOME PATH=<dir> sh micro-cycle-no-python.sh <empty dir>
# (the project is <dir>/repo, the agents' worktrees <dir>/wt-a and <dir>/wt-b)
set -eu
mkdir "$1/repo" && cd "$1/repo"
command -v python3 >/dev/null 2>&1 && { echo "python3 on PATH: not a valid run"; exit 1; }
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
field() { grep -o "\"$1\": *\"[^\"]*\"\|\"$1\": *[0-9a-z]*" | head -1 | sed 's/^[^:]*: *//; s/"//g'; }
rev() { axiom --micro status | field revision; }
git init -q -b main && echo x > README.md && git add README.md && git commit -qm base
axiom init --root . --apply --integration-branch main --adapters claude >/dev/null
git add AGENTS.md CLAUDE.md docs .axiom/config.toml .axiom/manifest.json tasks.json && git commit -qm adopt
axiom --micro new | field message
cat >> .axiom/request.md <<'R'
PROJ-1: add a.txt and b.txt.
<a id="mt-001"></a>
a.txt
<a id="mt-002"></a>
b.txt
<a id="mt-003"></a>
final validation against the request
R
t() { printf '{"id":"%s","milestone":"MICRO","title":"%s","priority":"P0","dependencies":[%s],"specification":".axiom/request.md#%s","deliverable":"x","acceptance_criteria":[{"id":"%s-AC01","description":"x"}],"execution_mode":"%s","mode_rationale":"x","review_block":"%s","status":"TODO","attempt":0,"evidence":[],"owner":null,"claim_id":null,"branch":null,"worktree":null,"base_sha":null,"head_sha":null,"integrated_sha":null,"claimed_at":null,"updated_at":null,"review":null,"blocker":null}' "$1" "$1" "$2" "$(echo $1 | tr A-Z a-z)" "$1" "$3" "$4"; }
TASKS="[$(t MT-001 '' STANDARD A),$(t MT-002 '' STANDARD B),$(t MT-003 '"MT-001","MT-002"' DEEP FINAL)]"
sed -e "s|\"tasks\": \[\]|\"tasks\": $TASKS|" -e 's/"task_count": 0/"task_count": 3/' -e 's/"gates": {}/"gates": {"MICRO": "MT-003"}/' -e 's/"max_open_blocks": 1/"max_open_blocks": 2/' .axiom/tasks.json > .axiom/plan && cat .axiom/plan > .axiom/tasks.json && rm .axiom/plan
FP=$(axiom --micro validate | field fingerprint | cut -c1-12); echo "fingerprint $FP"
axiom --micro approve --by owner --summary "plan ok" --fingerprint "$FP" --expect-revision "$(rev)" | field command
git branch mt-001 && git branch mt-002 && git worktree add -q ../wt-a mt-001 && git worktree add -q ../wt-b mt-002
C1=$(axiom --micro claim MT-001 --owner agent-a --worktree ../wt-a --expect-revision "$(rev)" | field claim_id)
C2=$(axiom --micro claim MT-002 --owner agent-b --worktree ../wt-b --expect-revision "$(rev)" | field claim_id)
ROOT=$(pwd)
(cd ../wt-a && echo a > a.txt && git add a.txt && git commit -qm a && echo ok > "$ROOT/.axiom/evidence/a.md" &&
  axiom --micro submit MT-001 --root "$ROOT" --claim "$C1" --head mt-001 --evidence MT-001-AC01:.axiom/evidence/a.md:PASS --expect-revision "$(axiom --micro status --root "$ROOT" | field revision)" >/dev/null)
(cd ../wt-b && echo b > b.txt && git add b.txt && git commit -qm b && echo ok > "$ROOT/.axiom/evidence/b.md" &&
  axiom --micro submit MT-002 --root "$ROOT" --claim "$C2" --head mt-002 --evidence MT-002-AC01:.axiom/evidence/b.md:PASS --expect-revision "$(axiom --micro status --root "$ROOT" | field revision)" >/dev/null)
axiom --micro review MT-001 --reviewer rev-a --result APPROVED --summary ok --expect-revision "$(rev)" >/dev/null
axiom --micro review MT-002 --reviewer rev-b --result APPROVED --summary ok --expect-revision "$(rev)" >/dev/null
git merge -q --no-edit mt-001 && git merge -q --no-edit mt-002
axiom --micro done MT-001 MT-002 --expect-revision "$(rev)" >/dev/null
C3=$(axiom --micro claim MT-003 --owner coordinator --expect-revision "$(rev)" | field claim_id)
echo validated > .axiom/evidence/gate.md
axiom --micro submit MT-003 --claim "$C3" --evidence MT-003-AC01:.axiom/evidence/gate.md:PASS --expect-revision "$(rev)" >/dev/null
axiom --micro review MT-003 --reviewer rev-gate --result APPROVED --summary "matches request" --expect-revision "$(rev)" >/dev/null
axiom --micro done MT-003 --expect-revision "$(rev)" >/dev/null
echo "micro state: $(axiom --micro status | field state)"
echo "macro valid: $(axiom validate | field valid)"
echo "events: $(wc -l < .axiom/events.jsonl)"
echo "git status: $(git status --porcelain | wc -l) changes"
