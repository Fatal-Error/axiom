# Axiom
Agents change. Rules remain.

Independent agentic development governance kit. This archive is a development scaffold, not a working Go release. See docs/AXIOM-SPEC.md, docs/AXIOM-ARCHITECTURE.md and docs/AXIOM-ROADMAP.md.

## Bootstrap
Git and Python 3 are required temporarily; final CLI will not require Python. Extract into an empty dedicated repository (not Gatling or Memento). On Windows use `py -3` if available, on Linux/macOS `python3`. Run `scripts/tasks.py validate`, `scripts/test_tasks.py -q`, `scripts/verify.py` with that interpreter. If Python is absent, do not install without permission; use an already equipped machine or request approval. Initialize `git init -b main` if needed; explicitly stage scaffold paths and commit before claiming AXI-001. Read AGENTS.md. Do not install Go or change the system until authorized.

## MVP
M0 audit → M1 Go tracker → M2 installer → M3 import/verify and Gatling adoption. M4 TUI and M5 distribution follow after authorization. No push or release before explicit permission.
