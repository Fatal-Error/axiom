---
{
  "id": "implement-generic",
  "version": "1.0.0",
  "description": "Implement one Axiom task in a repository whose stack has no dedicated skill. Use when `axiom skills resolve` selects it for a claimed task.",
  "extends": "implement-task"
}
---
## default: Conventions and tools {#conventions}

Study the repository before changing it, and write what you found in the evidence:

1. Languages, build system and package manager: manifests, lock files, CI workflows, container and make files.
2. Toolchain versions the project pins. Use those; do not install or upgrade anything globally.
3. Format, lint and type-check configuration, and the commands CI runs.
4. Test layout: framework, naming, fixtures, how one test and the whole suite are started.
5. Project instructions (`AGENTS.md`, `README`, contributing guide) and three or four files similar to the one you will change.

Follow what the repository does, even where you would choose differently. If two conventions conflict, follow the code nearest to the change. Add no dependency the task does not ask for.

## default: Checks {#checks}

1. Prefer the project's own verification: `axiom verify` when its profiles are approved, otherwise the commands CI runs.
2. In order: format, lint or type check, build, tests of the changed part, full suite.
3. If the project has no automated check for a criterion, add the smallest one that fits its tools. If that is impossible, state it and submit NOT_RUN.
4. If you cannot establish how to build or test the project, block the task: guessing is not verification.
