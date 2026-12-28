package drivers

import "strings"

// OnlyFragmentDiffers reports whether a tab at from only scrolls when it is
// sent to to: a browser that is told to go there does not load the page again,
// and no load event comes. A driver whose protocol works that way goes through
// a blank page first (capture-through-dialogs-and-csp, design decision 4).
func OnlyFragmentDiffers(from, to string) bool {
	page, _, fragment := strings.Cut(to, "#")
	at, _, _ := strings.Cut(from, "#")
	return fragment && page == at
}
