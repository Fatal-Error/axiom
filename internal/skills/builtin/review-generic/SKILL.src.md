---
{
  "id": "review-generic",
  "version": "1.0.0",
  "description": "Independently review Axiom tasks in a repository whose stack has no dedicated skill. Use when `axiom skills resolve` selects it for a task in review.",
  "extends": "review-task"
}
---
## default: What to look for {#focus}

First establish the project's own standards: instructions, CI, lint configuration, nearby code. Then look for:

- criteria not met, or met only on the main path;
- unhandled errors, silent failures, wrong boundaries, concurrency and resource leaks;
- input used without validation, secrets, injection, paths that leave the project;
- callers, configuration, documentation and tests the change should have updated;
- tests that would pass without the change.

## default: Checks {#checks}

Find the build, lint and test commands the project declares and run them at the submitted head. If you cannot establish or run them, say which verification is missing: it is a finding, not an approval.
