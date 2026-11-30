//go:build !windows

package install

// transientRename is false on Linux and macOS: nothing there holds a file
// against a rename, so a failed move fails at once.
func transientRename(error) bool { return false }
