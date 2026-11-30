package install

import (
	"errors"

	"golang.org/x/sys/windows"
)

// transientRename reports whether a failed move into the cache may succeed
// if tried again: an antivirus scan, or a browser closed a moment ago, holds a
// file in the tree, and the move fails with "Access is denied" or a sharing
// violation until it lets go (B9).
func transientRename(err error) bool {
	return errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SHARING_VIOLATION)
}
