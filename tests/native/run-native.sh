#!/bin/sh
# AXI-024 native validation runner (macOS; also Linux for self-test).
#
#   sh run-native.sh /path/to/axiom-checkout
#
# Checks that the checkout is clean and at the package's source commit and that
# every test binary matches its SHA-256, then runs each package's tests from its
# own directory in the checkout. Writes results/ next to this script (one log per
# package and report.json); nothing else is written outside the system temp dir.
# Exit: 0 all PASS, 2 PARTIAL (skips), 1 failures or hash mismatch, 3 prerequisites.
set -eu

here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
[ $# -eq 1 ] || { echo "usage: sh run-native.sh /path/to/axiom-checkout" >&2; exit 3; }
repo=$(CDPATH= cd -- "$1" && pwd) || exit 3
command -v git >/dev/null 2>&1 || { echo "ERROR: git not found on PATH" >&2; exit 3; }
if command -v sha256sum >/dev/null 2>&1; then sha256_of() { sha256sum < "$1" | cut -d' ' -f1; }
else sha256_of() { shasum -a 256 < "$1" | cut -d' ' -f1; }; fi

list=$here/binaries.tsv
[ -f "$list" ] || { echo "ERROR: $list missing: incomplete package" >&2; exit 3; }
want=$(awk -F '\t' '$1 == "source_commit" { print $2 }' "$list")
have=$(git -C "$repo" rev-parse HEAD 2>/dev/null) || { echo "ERROR: $repo is not a Git checkout" >&2; exit 3; }
[ "$have" = "$want" ] || { echo "ERROR: checkout is at $have, package is for $want: git -C '$repo' checkout $want" >&2; exit 3; }
[ -z "$(git -C "$repo" status --porcelain --untracked-files=no)" ] || { echo "ERROR: checkout has tracked changes" >&2; exit 3; }

results=$here/results
[ ! -e "$results" ] || { echo "ERROR: $results exists: move it away before a new run" >&2; exit 3; }
mkdir "$results"
pass=0 fail=0 skip=0 status=0 entries=""
tab=$(printf '\t')
while IFS="$tab" read -r dir bin sum; do
  [ "$dir" = source_commit ] && continue
  name=$(basename "$bin")
  log=$results/$name.log
  if [ "$(sha256_of "$here/$bin")" != "$sum" ]; then
    echo "hash mismatch" > "$log"; pkg_exit=hash-mismatch; status=1
  else
    chmod +x "$here/$bin"
    set +e
    (cd "$repo/$dir" && "$here/$bin" -test.v -test.count=1 -test.timeout 15m) > "$log" 2>&1 < /dev/null
    pkg_exit=$?
    set -e
    [ "$pkg_exit" -eq 0 ] || status=1
  fi
  p=$(grep -c -- '--- PASS:' "$log" || true); f=$(grep -c -- '--- FAIL:' "$log" || true); s=$(grep -c -- '--- SKIP:' "$log" || true)
  pass=$((pass + p)); fail=$((fail + f)); skip=$((skip + s))
  echo "$dir: exit=$pkg_exit pass=$p fail=$f skip=$s"
  entries="$entries${entries:+,}
    {\"dir\": \"$dir\", \"binary\": \"$bin\", \"exit\": \"$pkg_exit\", \"pass\": $p, \"fail\": $f, \"skip\": $s}"
done < "$list"

overall=PASS
if [ "$status" -ne 0 ] || [ "$fail" -ne 0 ]; then overall=FAIL; status=1
elif [ "$skip" -ne 0 ]; then overall=PARTIAL; status=2; fi
cat > "$results/report.json" <<EOF
{
  "task": "AXI-024",
  "source_commit": "$want",
  "os": "$(uname -s) $(uname -r) $(uname -m)",
  "git": "$(git --version)",
  "generated_at": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "overall": "$overall",
  "totals": {"pass": $pass, "fail": $fail, "skip": $skip},
  "packages": [$entries
  ]
}
EOF
echo "$overall: pass=$pass fail=$fail skip=$skip (results in $results)"
exit "$status"
