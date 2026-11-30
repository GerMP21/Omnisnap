//go:build windows

package discovery

import "time"

// uncTimeout and uncBudget bound how long discovery waits on network shares
// (B14, design decision 4 of OpenSpec change harden-install): a share that
// does not answer can block a file call for the SMB timeout, tens of seconds,
// and discovery's budget on Windows is 300 ms (SPEC-discovery.md).
const (
	uncTimeout = 100 * time.Millisecond // one call on a share
	uncBudget  = 200 * time.Millisecond // every wait on every share, per Find
)

// platformSources: the registry (App Paths and Uninstall) and $PATH.
func platformSources() []source { return windowsSources() }

// platformDefaults wires the real Windows lookups when the caller did not
// inject recorded ones.
func platformDefaults(o *Options) {
	if o.FS == nil {
		// os.DirFS("/") cannot open "C:/..."; each Find bounds its share
		// calls anew (B14).
		o.FS = driveFS{gate: newUNCGate(uncTimeout, uncBudget)}
	}
	if o.Registry == nil {
		o.Registry = regQuery
	}
	if o.FileVersion == nil {
		o.FileVersion = fileVersion
	}
}
