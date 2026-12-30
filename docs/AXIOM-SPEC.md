# Axiom — Functional specification v0.1
Agents change. Rules remain.

Axiom is an independent, offline product for governing agentic development in Git repositories. It is not a coding agent, scheduler, server, SaaS or mandatory component of Gatling. Gatling is suspended until the MVP gate M3. No dependency on AI providers, frameworks or external runtimes in the final distribution. Git is a prerequisite. The Python bootstrap is transitional.

## Functions
- `axiom init` detects root, stack (including multiple stacks), integration branch and existing files; proposes a plan and asks only for missing information. `--plan` does not write; `--apply` is explicit. Non-interactive mode with explicit config; no assumptions to resolve ambiguity.
- Generates `.axiom/config.toml`, versioned manifest, AGENTS.md and CLAUDE/GEMINI/Copilot adapters if selected, tasks.json, protocol, DoD, decisions, progress, handoff and evidence. Does not overwrite unmanaged files; proposes a merge or a separate file. Does not touch application code.
- `import` / `export`: versioned JSON plan, Memento v2 adapter, state migration separate from importing new tasks; dry-run, explicit collisions, history preservation. Markdown is the requirements source, not live state. Importing arbitrary Markdown is not guaranteed: a declared format or a verified conversion is required.
- Tracker: validate/status/ready/brief/claim/submit/review/done/block/unblock/release/reopen. Dependencies, milestones, review blocks, revision CAS, claim ID, history, Git SHAs and evidence. No DONE with missing tests. FAST/STANDARD/DEEP. One coordinator per project initially.
- `verify`, `doctor`, `configure`, `upgrade`, `uninstall`: configurable deterministic checks, diagnosis, non-destructive updates, backup and restore. Go/Rust/Node/PHP/Python/generic/Compose profiles. No execution of commands from an untrusted repository without authorization.
- Headless CLI with JSON and stable exit codes; modern TUI after the MVP. Windows/Linux/macOS installers, native Go binary, no mandatory Docker.
- Skills (M7): instructions for the roles implement, review and retrospective, built in or of the project, with inheritance, typed contracts and evidence, compiled as ordinary `SKILL.md` files. Resolution by role, stack and review level; explicit fallback, or a refusal with the reason. An optional lock binds the approved plan to exact versions and hashes. A skill never decides a transition.
- Retrospective (M7): at every closed milestone gate, from measured data, missing data included; no new plan starts until each proposal has a decision of the owner or, in an autopilot run, of a team of agents that votes.
- Runs (M7): SUPERVISED, AUTOPILOT, ADAPTIVE_AUTOPILOT, with separate development and process authorizations, approved by fingerprint, recorded and revocable. Axiom starts no agent. Guide: `docs/SKILLS-GUIDE.md`.

## Boundaries
Agents handle Git and implementation; Axiom verifies and records state, and does not perform autonomous merge/push in the MVP. The reviewer's identity is declared and auditable, not a cryptographic proof of independence. No network, telemetry or paid API by default. No database or web dashboard. Future integration via JSON CLI; no dual Gatling/Axiom writer.

## MVP acceptance
Installation in a copy of Gatling, import of the 49 tasks without losing state, claim→submit→review→done cycle with commits and evidence, native Windows/Linux tests, agent startup independent of the product. The native macOS test remains mandatory before the multiplatform release. No release or push without approval.
