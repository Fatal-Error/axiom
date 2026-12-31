# MT-001 — evidence at 84fdda729e0d7964df7e6acfb15748a467fd2c58 (round 3)

Commands, on Linux amd64, Go 1.27.4, portable PowerShell 7.7.1 (sha256 checked, temporary folder, not installed):

- `PWSH=... python3 tests/test_windows_kit.py -v`: exit 0, 7 tests, log in mt001-kit-test.log
- `python3 tests/test_dist.py`: exit 0
- 8 mutations of kit.ps1, each caught: no stand-in for Go, Git settings of the user, one code page only, computer name not hidden, exit code of Lite ignored, CLEAN that never fails, installed file not compared, exit code of a package ignored

| Criterion | Result | How |
|---|---|---|
| AC01 | PASS | the builder refuses a checkout that is not clean and a 0.2.2 zip that is not the published one; the test compares SHA256SUMS with every file and the manifests with the packages that have tests |
| AC02 | PASS | whole run in simulation, without Go on PATH and with hostile Git settings; then corrupted and missing file, no Git, failed, skipped and empty test programs, no Python, a failing tracker, a changed source, another file installed, 0.2.2 in place of the binary, the real installer failing because this is not Windows |
| AC03 | PASS | a user name with an accent (whole run) and with accent, space and apostrophe (short run), in a console of code page 850; the computer name printed by a test program; none is found in the results. Kit unchanged, temporary folder gone |

Round 1, by class:
- F1, F3: the outcome depended on the machine. The tests look up only `go` and `git` and start only Git, themselves and Windows' own taskkill and tasklist. Now a stand-in for Go comes first on the PATH of the run, the global Git configuration is an empty file, and the variables AXIOM*, GIT*, PYTHON* are removed. Git 2.32 is needed for that. The system configuration of Git still counts.
- F2, F5: forms of a name. Every pair of code pages (console, OEM, ANSI, UTF-8) for writing and reading, the escapes of JSON, the octal ones of Git; then any folder below X:\Users, whatever its form.
- F4: tests added. F6, F7: instructions.

Two Go tests that never run on Windows (TestVerifySignalKillsTheCommandTree, TestDetectReadsNoContentAndRunsNoCode) write a path without quotes in a shell command and fail here when the user name has a space: so the whole run uses a name with the accent only. They are outside this request.

Round 2, authorized by the owner after the stop of rule 4 (a correction had brought a blocking defect):
- F8: the empty Git configuration left Git without identity, and it made one up from user and host. The file now gives one. The whole run passes also in a namespace whose host is called DESKTOP-ABC, without domain; without the identity Lite fails there as the reviewer said. Host name hidden too.
- F3: XDG_CONFIG_HOME in the folder of the run; the test puts an ignore file of the user that would break everything.
- F5: the form of 5.1, accent as it is and apostrophe escaped.
- 5 more mutations, each caught: no identity (here, and on a host without domain), ignore file of the user, host name, accent and apostrophe.

Not verified, only Windows can show it: Windows PowerShell 5.1, RUN.cmd and double click, install.ps1, the Windows binaries, the user PATH in the registry, SmartScreen and Smart App Control, removal of the temporary folder there.

`-trimpath` in tests/native_package.py is one of the open P3 follow-ups of HANDOFF, made here only because AC03 needs it. No copy of Gatling, by the owner's choice: TestE2EExistingProjects is NOT_RUN.
