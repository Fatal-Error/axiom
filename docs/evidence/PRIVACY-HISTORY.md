# Personal data in the Git history

This file never contains the data itself.

## Inventory (2026-12-09)

The owner's Windows username appeared in `C:\Users\<user>\...` paths inside verbatim native-validation evidence. Three commits introduced it (original SHAs, then the final SHAs after both rewrites below):

| Original | Final | Date | Subject |
|---|---|---|---|
| e627c1e | f4b4c51 | 2026-12-09 | evidence(AXI-024): native Windows results at commit 18243be (verbatim) |
| 94d89d7 | f69a1be | 2026-12-09 | evidence(AXI-024): verbatim native logs and resume.json |
| 73a5de1 | 73b3c96 | 2026-12-09 | evidence(AXI-012): first native Windows run (FAIL), cause and fix |

The affected files were 16 files under `docs/evidence/AXI-024/windows-20261209/` and `docs/evidence/AXI-012/windows-20261209/`. The later copies, `AXI-012/windows-20261209T150703Z/` and `AXI-028/windows-20261209T212939Z/`, were redacted at acquisition time.

The full user PATH was never versioned. No IP address, share name, real name, e-mail address or Linux home path appears in any tracked file of any branch.

## First history rewrite: personal data (2026-12-10)

`main` had already been pushed to `origin` before the rewrite. The owner then decided to sanitize the history and force-push.

**Method.** `git fast-export --branches --reencode=no` was piped through a filter and into `git fast-import`, in a fresh repository.
- The filter replaced the username, case-insensitively, with `<user>` in blob contents only.
- Commit messages, authors, committers and dates are unchanged.
- 16 distinct blobs were rewritten. No other content changed.

**Verification.** Every commit pair was compared:
- The 96 commits before the first affected commit kept their SHA.
- For the 110 rewritten commits, the message and header are identical except `tree`/`parent`, and the parent structure maps one to one.
- Every differing blob (1603 tree entries) equals the original with only the substitution applied.
- After the rewrite, the username occurs in no commit of any branch.
- 12 of the 22 local branches were unaffected; 10 were rewritten.

**Old to new SHAs.** See the second rewrite below: `HISTORY-REWRITE-20261210.tsv` maps every commit through both rewrites.
- SHAs quoted in docs, evidence and free-text tracker fields are historical: resolve them through that table.
- Verbatim run outputs were left untouched on purpose.
- The structured SHA fields of `tasks.json` (`base_sha`, `head_sha`, `integrated_sha`, including those in evidence, reviews and previous attempts: 68 values) were remapped in one documented edit, revision 165 → 166.

**Backup.** A full bundle of the pre-rewrite repository is kept outside Git by the owner. It contains the data: keep it private.

## Second history rewrite: `reference/memento` removed (2026-12-10)

`reference/memento/` was a snapshot of the owner's Memento scripts and protocol, committed with the initial commit and used only as the audit baseline in M0 (AXI-001, compatibility matrix, bootstrap derivation). Nothing builds, tests or runs it. Its own README restricted it to audit use and warned against distribution, so the owner decided to remove it from the whole history and force-push.

**Method.** The same `fast-export`/`fast-import` pipeline, with a filter that drops every file change under `reference/memento/` (6 entries, all in the initial commit). Messages, authors, committers and dates are unchanged.

**Verification.** All 207 commits were compared with their rewritten pair: identical message and header except `tree`/`parent`, parents mapping one to one, and each tree equal to the original minus `reference/memento/`. Because the path was in the root commit, every SHA changed; all 22 branches were rewritten. No commit of any branch contains `reference/`.

**SHA map.** `HISTORY-REWRITE-20261210.tsv` has one line per commit: `original`, `after_first_rewrite`, `final` (the original column is empty for the commit created between the two rewrites). Documents that cite `reference/memento/...` (AXI-001 audit, compatibility matrix, BOOTSTRAP) keep the citation as a historical reference. The structured SHA fields of `tasks.json` were remapped again to the final SHAs (143 values, revision 166 → 167); all 43 recorded evidence artifacts resolve at their heads.

**Backup.** A bundle of the repository before this rewrite is kept outside Git by the owner.

## Residual exposure and other data

- Commits pushed before the rewrite may remain reachable on the hosting service by their old SHA (caches, forks, clones) until the provider purges unreachable objects. A complete purge needs a request to the provider's support.
- Git metadata (author and committer of each commit) contains the owner's name and e-mail address. The owner chose to keep it; only file contents were sanitized.

Repeatable check, without printing the data: `git log --branches -i -S"<username>"` and `git grep -il "<username>" $(git rev-list --branches)`.
