---
{
  "id": "implement-go",
  "version": "1.0.0",
  "description": "Implement one Axiom task in a Go module. Use when `axiom skills resolve` selects it for a claimed task.",
  "stack": "go",
  "extends": "implement-task",
  "capabilities": ["git", "go"]
}
---
## default: Conventions and tools {#conventions}

- Use the Go version of `go.mod` and the toolchain the project provides, with `GOTOOLCHAIN=local` and `GOFLAGS=-mod=readonly`. Do not install toolchains globally.
- Standard library first. A new dependency needs an explicit requirement in the task.
- Keep the package layout and the dependency direction. Export only what another package uses.
- Return errors with context (`%w`) and handle every one. No panic for expected conditions.
- Pass argv, never a shell string. Check paths that come from outside: relative, inside the root, no symlink.
- Write files that matter atomically (temporary file, sync, rename). Sort map keys before producing output that must be stable.
- Put platform code in files with build constraints and keep the other platforms compiling.
- Comment the reason the code cannot show, not what it does.

## default: Checks {#checks}

1. `gofmt -l` on the changed packages prints nothing.
2. `go vet ./...`, also with `GOOS` set to each supported platform.
3. `go test` on the changed packages while working, then `go test -race ./...` before submitting.
4. Tests are table-driven where cases repeat, use `t.TempDir()`, temporary Git repositories and no network, and check error kinds or codes as well as success.
5. Concurrent code needs a test with real contention; file formats need a round trip and a malformed input.
6. Other scripts and suites the project declares.
