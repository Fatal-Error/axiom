# Release 0.3.0: what was built and published

Published by the coordinator on 2027-01-01 (22:12 UTC), on the owner's approval of the Micro plan `5ecb26707f65` (`request.md`).

| What | Value |
|---|---|
| Commit | `ec8b53028ecceccc44f728a3e98a8eb00dc06a8a`, reviewed in MT-001 round 2 |
| `origin/main` | fast-forward from `698486535fd71379354f002486252d0f53fae490`, 225 commits |
| Tag | `v0.3.0`, annotated (`15b920abd1f917ee2a685b46da79cc2cb35e5eaf`), on that commit |
| Release | https://github.com/Fatal-Error/axiom/releases/tag/v0.3.0, the latest |
| `axiom-0.3.0.tar.gz` | `d311961e55234e9e04957f6b0adf723403d751d9999ed3ade8dbb212bceb7d1a` |
| `axiom-0.3.0.zip` | `6268769135b9f3b6cbc57bd5ef90c532770adec9937d6b54ae74886bd6d43ac6` |

## Before the publication

- Archives built twice with the same bytes, and a third time by the reviewer. `windows-amd64/axiom.exe` is `9cd3face9b8444bbad9203af7aa63ac7e8ffc4f8c3b80bef5f84f39810ee02ff`, the one run natively on 2026-12-31.
- The installed Linux archive: e2e with the released 0.2.2 and a clone of Gatling, 7 PASS, 0 SKIP. Every check of the project, `go test -race` and the 7 tests of the Windows package: exit 0.
- Everything that became public was searched for secrets and personal data: none, apart from the author of the commits, already public.
- What 0.2.2 cannot read was tried field by field with the released 0.2.2 (finding T1 in `review.md`).

## Publication

- **Not in the planned order.** The plan says `main` first, then the tag. The push of `main` failed for a mistake in the command (zsh read `$H:r` as a modifier), the output filter hid the exit code, and the tag was pushed first. Both were on the reviewed commit, so nothing was undone; `main` followed at once, with a script that stops at the first error.
- The draft had the four files with the hashes of the reviewed ones, and the final notes, before it was published.
- Downloaded again without credentials: the same bytes as the local files. The Linux archive installs in a temporary folder and answers 0.3.0. The links to the release, the guides and the evidence answer 200.
- No other branch or tag on GitHub changed.
- The published notes differ from `notes.md` at the tag in the two checksums and in two sentences suggested by the review (U1, U2): `notes-published.md`.

NOT_RUN: native Windows with these archives (same `axiom.exe`), arm64, macOS.

## Recipe of the archives

From a clean checkout of the tag, saved as `recipe.sh`, with `OUT` an absolute path that does not exist yet: `bash recipe.sh OUT`.

```sh
#!/bin/bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"; V=0.3.0; N=axiom-$V; O=$1
[ -z "$(git status --porcelain)" ]; [ ! -e "$O" ]; mkdir -p "$O"; umask 002; export TZ=UTC LC_ALL=C
T=$(git log -1 --format=%ct)
python3 scripts/dist.py --version $V --targets linux/amd64,linux/arm64,windows/amd64,windows/arm64 --out "$O/$N" >&2
cp docs/OPERATING-GUIDE.md "$O/$N/"
cd "$O"; find $N -type d -exec chmod 775 {} +; find $N -type f -exec chmod 664 {} +; chmod 775 $N/install.sh $N/*/axiom*
find $N -exec touch -h -d @$T {} +
tar --sort=name --format=gnu --mtime=@$T --owner=0 --group=0 --numeric-owner -cf - $N | gzip -9n > $N.tar.gz
find $N | sort | zip -X -q -9 $N.zip -@
for f in $N.tar.gz $N.zip; do sha256sum $f > $f.sha256; done
```
