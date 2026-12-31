# Micro request

Owner, 2026-12-31: "sì, prepara il pacchetto di prova per Windows ed aggiorna il readme di progetto con tutta la documentazione", answering: "Do you want me to prepare the test package for Windows, to be run by you, without push or publication?"

Work branch `docs/windows-kit-readme`, from local `main`.

Out of scope: any change to the behaviour of Axiom (`cmd`, `internal`, `templates`, `install`), the open P3 follow-ups, push, release, publication, running the package on Windows (the owner does it), M4, M5, Gatling cutover. The version stays 0.3.0, not published.

The rules of D021 apply. Approving this plan also authorizes the further review rounds of each block as rule 4 says: at most 6 for a block, and the work stops if a resolved finding returns, a correction brings a new blocking defect or a choice of the owner is needed. It also authorizes the download of a portable PowerShell 7 into a temporary folder, not installed, to try the script on Linux. After the gate the branch is merged into local `main` by fast-forward.

<a id="mt-001"></a>
## MT-001 — A Windows validation package that the owner runs with one command

A builder under `tests/` makes one zip from a clean commit, reusing `scripts/dist.py` and `tests/native_package.py`. The zip holds the distribution for Windows, the native test binaries for amd64 and arm64, the source of the commit as a Git bundle, the released 0.2.2 for the upgrade tests, `SHA256SUMS`, short instructions in Italian for the owner, and one script started by double click or by one command.

The script, for Windows PowerShell 5.1, without administrator rights:

1. checks the integrity of the package and the prerequisites (Git), and says what is missing;
2. installs into a folder of its own, never touching the PATH or an existing installation, and uninstalls at the end;
3. runs the native test binaries, the end-to-end tests with the installed binary and with 0.2.2, and, when Python is there, the tests of the Lite tracker, which depend on the code page of Windows;
4. tries by itself what changed since the last native run: `--micro approve` with a relative root in a project of a subdirectory, a worktree refused, a plan approved by 0.2.2 refused;
5. writes a report with PASS, FAIL, SKIP or NOT_RUN for each check, never a PASS for what was not run, and one zip of results to give back, without user name, computer name or PATH.

It writes only in its own folders and removes the temporary ones.

By the owner's choice the package holds no copy of Gatling: the end-to-end test on that existing project is reported NOT_RUN on Windows.

<a id="mt-002"></a>
## MT-002 — README with the whole documentation

- The README describes everything Axiom 0.3.0 does today: skills and lock, retrospectives and choices, runs and authorizations, who decides (`authorized_people`), the record of a Micro approval, process measurement, besides what is already there; each part short, with its commands, and a link to the document that has the details.
- A map of the documentation links every document in `docs/`, saying who it is for and what it contains; historical documents are marked as such.
- Every command shown is run by `tests/test_guides.py`; a test fails when a document in `docs/` is not in the map or a link of the README leads nowhere.
- What is not true yet is not said: 0.3.0 is not published and not run natively on Windows.
- English, no personal data.

<a id="mt-003"></a>
## MT-003 — Gate: the result against the request

- The package is built from the head, unpacked and checked as the owner will find it; the script is run with PowerShell 7 on Linux as far as it can, with failures provoked on purpose. What only Windows can show is NOT_RUN.
- README read from start to end by somebody who does not know the project, against the binary.
- All the checks of the project. Nothing out of scope changed. Independent DEEP review.
