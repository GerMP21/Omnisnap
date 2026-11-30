//go:build windows

package discovery

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// driveFS is discovery's default file system on Windows. Discovery names
// files by rel() of an absolute slash path, so on Windows a name starts with
// a drive letter ("C:/Program Files/..."), and os.DirFS rejects every name
// that holds a ':'. A name on a network share starts with "UNC:/" (winName)
// and is read from \\server\share, each call bounded by gate (B14). A name
// without either is read from the current drive's root, as os.DirFS("/")
// does.
type driveFS struct {
	gate *uncGate // nil: share calls are not bounded (tests of local)
}

var (
	_ fs.StatFS     = driveFS{}
	_ fs.ReadLinkFS = driveFS{}
)

// local is the Windows path for name, or an error for a name that is not a
// valid fs path or holds a ':' or '\' past the drive or share (an alternate
// data stream, or a second path syntax).
func (driveFS) local(op, name string) (string, error) {
	invalid := &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	root, rest := `\`, name
	if unc, ok := strings.CutPrefix(name, "UNC:/"); ok {
		server, tail, _ := strings.Cut(unc, "/")
		share, tail, _ := strings.Cut(tail, "/")
		for _, part := range []string{server, share} {
			if part == "" || part == "." || part == ".." || part == "?" || strings.ContainsAny(part, `:\`) {
				return "", invalid
			}
		}
		root, rest = `\\`+server+`\`+share+`\`, tail
		if rest == "" {
			rest = "."
		}
	} else if len(name) >= 2 && name[1] == ':' && isDriveLetter(name[0]) && (len(name) == 2 || name[2] == '/') {
		root, rest = name[:2]+`\`, strings.TrimPrefix(name[2:], "/")
		if rest == "" {
			rest = "."
		}
	}
	if !fs.ValidPath(rest) || strings.ContainsAny(rest, `:\`) {
		return "", invalid
	}
	if rest == "." {
		rest = ""
	}
	return root + filepath.FromSlash(rest), nil
}

func isDriveLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

// call runs a file call on name, through the gate when name is on a share.
func (d driveFS) call(name string, f func() error) error {
	if server := uncServer(name); server != "" {
		return d.gate.do(server, f)
	}
	return f()
}

func (d driveFS) Open(name string) (fs.File, error) {
	p, err := d.local("open", name)
	if err != nil {
		return nil, err
	}
	var f *os.File
	if err := d.call(name, func() (err error) { f, err = os.Open(p); return err }); err != nil {
		return nil, err
	}
	return f, nil
}

func (d driveFS) Stat(name string) (fs.FileInfo, error) {
	p, err := d.local("stat", name)
	if err != nil {
		return nil, err
	}
	var info fs.FileInfo
	if err := d.call(name, func() (err error) { info, err = os.Stat(p); return err }); err != nil {
		return nil, err
	}
	return info, nil
}

func (d driveFS) Lstat(name string) (fs.FileInfo, error) {
	p, err := d.local("lstat", name)
	if err != nil {
		return nil, err
	}
	var info fs.FileInfo
	if err := d.call(name, func() (err error) { info, err = os.Lstat(p); return err }); err != nil {
		return nil, err
	}
	return info, nil
}

// ReadLink returns a drive-letter or UNC target as an absolute slash name
// ("/C:/...", "/UNC:/server/share/..."), so resolve takes it from the root
// like any absolute target.
func (d driveFS) ReadLink(name string) (string, error) {
	p, err := d.local("readlink", name)
	if err != nil {
		return "", err
	}
	var target string
	if err := d.call(name, func() (err error) { target, err = os.Readlink(p); return err }); err != nil {
		return "", err
	}
	n := winName(target)
	if strings.HasPrefix(n, "UNC:/") || len(n) >= 2 && n[1] == ':' {
		return "/" + n, nil
	}
	return filepath.ToSlash(target), nil
}
