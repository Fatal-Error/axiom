# M2-DIST — follow-ups from the final STANDARD review (standard-reviewer-axi012-2, head e85970b, APPROVED)

Range 0d04853..e85970b. No P0/P1.

- **P2 (non-blocking, owner decision):** the copy of the first Windows run (`docs/evidence/AXI-012/windows-20261209/`, added at 73a5de1) contains the Windows user name in the paths. The same applies to `docs/evidence/AXI-024/windows-20261209/`, already on main. The copy of the second run is redacted. The name is already in the local history (never published). Redacting it in the working tree is possible with a dedicated commit; removing it from the history requires a rewrite, and therefore the owner's approval, before any push.
- P3: `install.ps1` (lines 49 and 83) drops empty entries of the user PATH when rewriting it. After installation and uninstallation a trailing `;` may be lost: the entries stay identical, the raw value does not.
- P3: if the prefix was the only entry of the user PATH, uninstallation leaves the `Path` value empty (REG_EXPAND_SZ) instead of removing it. Harmless.
- P3: in the validation package, `steps/91-summary.ps1` writes the statuses as literals. Future packages should compute them from the evidence files. The reviewer rechecked the 18 checks on the raw files.
- P3 still open from previous reviews, listed in `docs/evidence/AXI-012/dist-evidence.md`:
  - the EXIT trap is not run by dash on SIGINT;
  - `%VAR%` entries equivalent to the prefix are not recognized;
  - there is no Go test of `axiom version`;
  - `test_dist.py` is not in `verify.py`;
  - the static check also analyzes `docs/evidence/**/*.ps1`;
  - an explicit relative `-Dist` was never tried natively.
