//go:build !linux

package process

// PointerWarning is about WebKitGTK's private display, which only Linux has.
func PointerWarning() string { return "" }
