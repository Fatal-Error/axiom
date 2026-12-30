# MT-002 evidence, round 2 — head 0ab738650a68b263834b49a5d9b187a25dba2fa8 (branch micro/fix/m7-gate-followups/lite)

Linux. Real locales: UTF-8, ASCII, ISO-8859-1 and CP1252 (the last two compiled by the test with `localedef`, left out where it is missing). Native Windows: NOT_RUN; its names of files are UTF-8, so `git()` decodes UTF-8 there.

| Criterion | Result | How |
|---|---|---|
| AC01 | PASS | `test_a_legitimate_backlog_is_not_taken_for_a_governed_one` (project named `process`, a field `sub_process`, accents, quotes and `"process":` in a text, indented and compact, ASCII locale); `test_names_outside_ascii_do_not_hide_who_decides` (branch and folder with accents, four locales) |
| AC02 | PASS | `test_who_decides_is_checked_by_the_go_cli` (listed, empty list, runs, compact, space before the colon, conflict markers, older, damaged); committed backlog with a byte that is not UTF-8 and no file, four locales; `test_who_decides_in_a_project_of_a_subdirectory` |

Round 1, K1: the class is "output of Git read with one encoding and given back with another". The output of Git is names (branches, paths, commits) and one content. `git()` now decodes as `os.fsdecode` does: names go back unchanged, the keys looked for in the content are ASCII and are found in every encoding compatible with ASCII. The specification says "decoded as UTF-8": on Windows and with a UTF-8 locale it is; elsewhere the result for the keys is the same. K2: a case for each surviving mutation. K3, K4: follow-ups, not blocking. A branch with accents in an ASCII locale is still refused by `new` with an error, as before.

Mutations: 13 of 13 killed (five ways of decoding, path without `./`, seven patterns). `selftest` (validate and 33 tests): exit 0.
