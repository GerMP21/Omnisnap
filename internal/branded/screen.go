package branded

// ScreenSwitches are the switches that make a browser show pages the screen
// that Omnisnap gives every engine (SPEC-process.md; OpenSpec change
// align-browser-environment, design decision 4). Only Brave needs one: its
// protection against fingerprinting shows pages a screen near the window's
// size instead (1440x900 for a 1280x800 window, Brave 158). The switch turns
// off that one protection. Omnisnap sets a screen on Linux only, so on any
// other system Brave keeps it.
func ScreenSwitches(goos, browserID string) []string {
	if goos == "linux" && browserID == "brave" {
		return []string{"--disable-features=BraveBlockScreenFingerprinting"}
	}
	return nil
}
