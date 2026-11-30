package install

import (
	"errors"
	"testing"
)

// The retry loop of the move into the cache, on every OS, with a fake rename
// and a fake transient test (B9; the Windows error test is in
// rename_windows.go, the held file in finalize_windows_test.go).
func TestRetryRename(t *testing.T) {
	held := errors.New("held")
	other := errors.New("missing source")
	transient := func(err error) bool { return errors.Is(err, held) }
	for _, c := range []struct {
		name      string
		fails     []error // what each call returns; nil once they run out
		wantCalls int
		wantErr   error
	}{
		{"two held, then moved", []error{held, held}, 3, nil},
		{"not transient", []error{other, nil}, 1, other},
		{"held throughout", []error{held, held, held, held, held, held}, 4, held},
	} {
		t.Run(c.name, func(t *testing.T) {
			calls := 0
			rename := func(_, _ string) error {
				calls++
				if calls <= len(c.fails) {
					return c.fails[calls-1]
				}
				return nil
			}
			err := retryRename(rename, transient, 4, 0)("a", "b")
			if calls != c.wantCalls {
				t.Errorf("rename called %d times; want %d", calls, c.wantCalls)
			}
			if !errors.Is(err, c.wantErr) || (c.wantErr == nil && err != nil) {
				t.Errorf("err = %v; want %v", err, c.wantErr)
			}
		})
	}
}
