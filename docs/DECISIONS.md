# Decisions
- D001 Accepted by project owner: Axiom name; independent kit; Gatling paused until MVP.
- D002 Proposed technical baseline confirmed in conversation: Go, native executable, offline, Windows/Linux/macOS, headless + later TUI; Cobra/Bubble Tea/Huh/Lip Gloss subject to dependency verification.
- D003 Proposed bootstrap: adapted Python reference, single coordinator, main integration branch, v2 protocol, M0–M3 priority. Windows native validation pending.
- D004 Open: license and upstream attribution/distribution policy; do not publish until approved. Reference scripts supplied by owner; retain provenance. No implied relicensing.
- D005 Open: native installer formats, minimum OS versions, JSON schema/exit code contract and lock strategy (AXI-001/002/005).
- D006 Toolchain Go 1.27.4 (stable, verificato 2026-11-29) installata in locale `.build/toolchain/` (gitignored); nessun install globale; GOTOOLCHAIN=local + GOFLAGS=-mod=readonly per build riproducibile. Zero dipendenze esterne nel bootstrap M0 (stdlib only); Cobra/TUI da pinare in M1.
