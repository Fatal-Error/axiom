# Micro request

Owner, 2027-01-01: "prepara il piano per il push e la release 0.3.0"

Work branch `docs/release-0.3.0`, from local `main` (`56df0eb`), 223 commits ahead of `origin/main` (`6984865`, tag `v0.2.2`).

Approving this plan authorizes, for this work only, these public actions on `github.com/Fatal-Error/axiom`, in this order and only after the independent review of MT-001 approves:

1. push of `main` by fast-forward, never forced, up to the reviewed commit;
2. push of one annotated tag, `v0.3.0`, on that same commit;
3. the GitHub release `v0.3.0`, made as a draft with its four files, checked, then published as the latest;
4. after the gate, a second fast-forward push of `main` with the record of the release.

No other branch or tag is pushed. Published commits and tags are never rewritten or removed: if something is wrong after the publication, the work stops and the owner chooses.

Out of scope: any change to code, tests or scripts; the open P3 follow-ups; installing 0.3.0 on any machine of the owner; signing the binaries; macOS; M4, M5, Gatling cutover; the license. Decision D004 stays open: 0.3.0 is published without a license file, as 0.2.1 and 0.2.2 were.

Approving this plan also authorizes the further review rounds of each block as rule 4 of D021 says: at most 6 for a block, and the work stops if a resolved finding returns, a correction brings a new blocking defect or a choice of the owner is needed.

<a id="mt-001"></a>
## MT-001 — Release candidate

- README, operating guide and the other current documents say that 0.3.0 is the last published release, with links to `v0.3.0`; 0.2.2 becomes the one before. Dated entries of HANDOFF and PROGRESS stay as they are. They become true when MT-002 publishes, and go public only then.
- Release notes in `docs/evidence/RELEASE-0.3.0/notes.md`: what is new since 0.2.2, how to upgrade and what does not go back (0.2.2 cannot read a backlog that uses the new fields), install, checksums, known limitations, what was tried on Windows and what was not.
- `axiom-0.3.0.tar.gz` and `axiom-0.3.0.zip`, each with its `.sha256`, in `.build/release/`, made from the commit to be tagged as the 0.2.2 ones were: linux and windows, amd64 and arm64, `SHA256SUMS`, `VERSION`, both installers, operating guide. Built twice with the same bytes. The recipe is in the evidence. The Windows amd64 binary is the one run natively on 2026-12-31 (`9cd3face…02ff`).
- The archive for Linux is installed in a temporary folder and used for the end-to-end tests, with the upgrade from the published 0.2.2.
- Everything that becomes public (commits, messages, files, archives, notes) is searched for personal data and secrets. The name and email of the commit author are already public in the 212 commits on GitHub and stay.
- All the checks of the project. Independent DEEP review before anything is pushed.

The checksums of the archives depend on the commit, so they are written in the published notes and in the record of MT-002, not in the tagged commit.

<a id="mt-002"></a>
## MT-002 — Gate: publication, and check of what was published

- The four actions above, each checked before the next one: `origin/main` still at `6984865` before the push; the tag on the reviewed commit; the draft with the right files and hashes before it is published.
- The published files are downloaded again, without the credentials of the owner, compared with the local ones, and the Linux one is installed in a temporary folder. The links of README and guide to the release answer.
- HANDOFF, PROGRESS and an evidence file record commit, tag, hashes and what is left. Independent DEEP review of the published result against the request.
