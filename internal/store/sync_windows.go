//go:build windows

package store

import "fmt"

// syncDir is a no-op on Windows: os.File.Sync cannot fsync a directory handle
// (FlushFileBuffers rejects it). Durability of the rename/backup relies on
// the temp file's own fsync there; documented limitation, see AXI-005 evidence.
func syncDir(dir string) error {
	_ = fmt.Sprintf("%s", dir)
	return nil
}
