---
{
  "id": "review-go",
  "version": "1.0.0",
  "description": "Independently review Axiom tasks in a Go module. Use when `axiom skills resolve` selects it for a task in review.",
  "stack": "go",
  "extends": "review-task",
  "capabilities": ["git", "go"]
}
---
## default: What to look for {#focus}

- Errors ignored, shadowed or returned without context; `defer` that hides a failed close or release.
- Data races, locks not released on every path, read-check-write outside the lock, goroutines without an end.
- Nil maps and pointers, slices sharing memory through `append`, typed nil in interfaces.
- Output that depends on map order, local time, line endings or path separators.
- Files written without temporary file, sync and rename; symlinks and paths outside the root; shell strings.
- JSON decoding that accepts unknown fields or trailing data where the format is strict; new fields that change existing output or hashes.
- Code that does not compile or behaves differently on Windows.
- New dependencies, exported names without a user, abstractions with one implementation.

## default: Checks {#checks}

At the submitted head, with the toolchain of the project, `GOTOOLCHAIN=local` and `GOFLAGS=-mod=readonly`:

1. `gofmt -l`, `go vet ./...`, also with `GOOS` set to each supported platform.
2. `go test -race` on the changed packages; for DEEP `go test -race ./...` and the project's other suites.
3. Small throwaway tests or mutations outside the repository, to confirm that the new tests fail when the protected behaviour is removed.
