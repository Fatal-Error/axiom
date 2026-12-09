package store

import (
	"os"
	"time"
)

// ReplaceTimeout bounds the retries of Replace (variable for tests).
var ReplaceTimeout = 2 * time.Second

// Replace atomically renames tmp over path. On Windows another process
// (antivirus, indexer, backup) briefly holding path open without
// FILE_SHARE_DELETE makes the rename fail with "Access is denied" or a
// sharing violation: that error is retried for at most ReplaceTimeout. The
// rename is all-or-nothing, so a retry never leaves path partial or missing;
// on final failure path is unchanged and tmp is left to the caller.
func Replace(tmp, path string) error {
	deadline := time.Now().Add(ReplaceTimeout)
	for delay := time.Millisecond; ; delay *= 2 {
		err := os.Rename(tmp, path)
		if err == nil || !transientReplaceError(err) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(min(delay, 100*time.Millisecond))
	}
}
