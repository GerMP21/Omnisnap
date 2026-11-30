package branded

// NeutralLaunch returns the switches and the profile preferences that start a
// browser with its own blocking off, for --neutral (SPEC-branded.md,
// "--neutral"; OpenSpec change implement-neutral-profile, design decision 3).
// The preferences are written into a new profile's Default/Preferences before
// the first start (process.StartBlinkWith); a neutral launch never copies a
// warmed template. An entry is here only when the branded test page showed it
// turning the blocking off while the same browser, without it, blocked
// (implement-neutral-profile task 1.1; TestNeutralLaunchLoadsTrackers). Every
// other id gets nothing: a new profile with nothing turned on.
//
// Each call returns new values, so a caller may change them.
func NeutralLaunch(browserID string) (switches []string, prefs map[string]any) {
	switch browserID {
	case "brave":
		// What brave://settings/shields' "Trackers & ads blocking: Disabled"
		// writes: allow ads and trackers on every site ("*,*"; 1 = allow).
		// Measured 2026-11-30 on Brave 158.1.100.59 (Linux): from a warmed
		// template, 1 request blocked on testdata/branded/trackers.html
		// without these keys and 0 with them; a fresh profile with them still
		// blocked 0 after 90 s, when one without them had fetched its lists and
		// blocked 1. Not used: --disable-component-update (also 0, but it
		// stops every component, not only the lists) and the
		// cosmeticFilteringV2 exception (a new profile drops it on first
		// start, and its effect could not be observed).
		allow := func() map[string]any {
			return map[string]any{"*,*": map[string]any{"setting": 1}}
		}
		return nil, map[string]any{
			"profile": map[string]any{
				"content_settings": map[string]any{
					"exceptions": map[string]any{
						"shieldsAds": allow(),
						"trackers":   allow(),
					},
				},
			},
		}
	case "edge":
		// Empty until it can be shown to work. Edge 157.0.4341.60 blocked
		// nothing on the tracker page on Linux, headed or headless, as shipped
		// or warmed (2026-11-30), so no setting can be judged there. The
		// candidate is edge://settings/privacy's "Tracking prevention" switch,
		// the pref enhanced_tracking_prevention.enabled = false, which Edge
		// keeps from a seeded file; it is added once CI's Windows
		// branded-blocked artifact shows Edge blocking as shipped and not with
		// the pref (implement-neutral-profile, design Risks).
		return nil, nil
	default:
		return nil, nil
	}
}
