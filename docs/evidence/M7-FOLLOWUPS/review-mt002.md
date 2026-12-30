# MT-002 review — APPROVED at round 2

Summary of the reports by the coordinator; findings in `findings-mt002-round1.json` and `findings-mt002-round2.json`.

- **Round 1**, `reviewer-lite-1`, STANDARD, `ba9b133..82b1c47`: CHANGES_REQUESTED. K1 (P2, blocking): everything Git prints was decoded as UTF-8, names of branches included; with an 8-bit locale and a branch with accents the committed backlog was not found and a governed project was approved. Corrected in `0ab7386` with K2 (tests).
- **Round 2**, `reviewer-lite-2`, STANDARD, `ba9b133..0ab7386`: APPROVED. Both criteria met, in UTF-8, ASCII, ISO-8859-1, CP1252, GBK and EUC-JP; K1 reproduced before and closed after; 15 mutations killed.

## Follow-ups (D007: approved code is not changed)

- **L1, P3**: check that the branch can be written as UTF-8 before the wipe of `new`; encode before creating the temporary file. The evidence of the task says "refused as before": the error is, the wipe is not.
- **L2, P3, older**: refuse `approve` when the work's branch does not exist.
- **L3, P3**: remove the temporary repositories of two tests.
- **L4, P3**: difference between the words of the request and the code, recorded here.
- **K3, K4, P3, older**: keys written with escapes or in UTF-16; `scripts/dist.py`, `scripts/verify.py` and `axiom.py` decode with the code page.

Not checked: native Windows and macOS.
