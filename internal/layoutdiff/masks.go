package layoutdiff

// DynamicMask returns the uids of x that change by themselves (ads, carousels,
// timestamps): the regions to ignore when comparing engines. They are the ones
// that differ between two runs of the SAME engine (x2 may be nil: one run) and
// the ones either run saw moving while the page settled (schema.Node.MV).
// Elements are masked with their whole subtree, so a moving carousel does not
// report every child.
func DynamicMask(x, x2 *Tree) map[int]bool {
	mask := map[int]bool{}
	hide := func(n *Node) {
		// The whole page is never one moving region: what is under it can
		// still be compared.
		if n.N.T == "html" || n.N.T == "body" {
			mask[n.UID] = true
			return
		}
		for _, s := range Subtree(n) {
			mask[s.UID] = true
		}
	}
	for _, n := range Subtree(x.Root) {
		if n.N.MV {
			hide(n)
		}
	}
	if x2 == nil {
		return mask
	}
	m := MatchTrees(x, x2)
	for _, n := range Subtree(x2.Root) {
		if pa := m.RevPair[n.UID]; n.N.MV && pa != nil {
			hide(pa)
		}
	}
	res := Analyze(x, x2, m, map[int]bool{}, map[int]bool{})
	for _, c := range res.Causes {
		if c.Side == "A" {
			hide(c.Node)
			continue
		}
		if c.Node.Parent != nil {
			if pa := m.RevPair[c.Node.Parent.UID]; pa != nil {
				mask[pa.UID] = true
			}
		}
	}
	return mask
}
