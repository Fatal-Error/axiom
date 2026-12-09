//go:build !windows

package store

// POSIX rename replaces an open file: no transient failure to wait out.
func transientReplaceError(error) bool { return false }
