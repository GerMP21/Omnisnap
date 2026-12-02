package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

// settle-public-surface-questions group 9 (backlog B7 row 9): a job captures
// every page at each of its viewports. With one viewport nothing changes; with
// several, each (page, viewport) is its own page in the bundle, under the slug
// <slug>--<width>x<height> (plus -<scale>x), and each result carries its
// viewport.

// maxViewports is job.schema.json's maxItems for viewports.
const maxViewports = 8

// pageAt is one page of the job at one of its viewports: the slug is the
// bundle directory, Several says whether the job has more than one viewport.
type pageAt struct {
	schema.PageRef
	Viewport schema.Viewport
	Several  bool
}

// viewportName is a viewport as the slug suffix writes it, without the
// leading "--": 390x844, or 390x844-3x when the scale is not 1.
func viewportName(vp schema.Viewport) string {
	s := fmt.Sprintf("%dx%d", vp.Width, vp.Height)
	if vp.DeviceScaleFactor != 0 && vp.DeviceScaleFactor != 1 {
		s += "-" + strconv.FormatFloat(vp.DeviceScaleFactor, 'f', -1, 64) + "x"
	}
	return s
}

// slugAt is a page's slug at a viewport of a job with several: the base is
// trimmed so the slug stays within the published pattern's 100 characters.
func slugAt(slug string, vp schema.Viewport) string {
	suffix := "--" + viewportName(vp)
	if len(slug)+len(suffix) > 100 {
		slug = strings.TrimRight(slug[:100-len(suffix)], "-.")
	}
	return slug + suffix
}

// pagesOf lists the pages a resolved job captures, in order: every page at
// the first viewport, then at the next, so a job of one viewport is its pages
// as they are.
func pagesOf(j *schema.Job) []pageAt {
	if len(j.Viewports) < 2 {
		vp := schema.DefaultViewport
		if j.Viewport != nil {
			vp = *j.Viewport
		}
		out := make([]pageAt, len(j.Pages))
		for i, p := range j.Pages {
			out[i] = pageAt{PageRef: p, Viewport: vp}
		}
		return out
	}
	var out []pageAt
	for _, p := range j.Pages {
		for _, vp := range j.Viewports {
			out = append(out, pageAt{PageRef: schema.PageRef{URL: p.URL, Slug: slugAt(p.Slug, vp)}, Viewport: vp, Several: true})
		}
	}
	return out
}

// parseViewport reads --viewport's WIDTHxHEIGHT.
func parseViewport(s string) (schema.Viewport, error) {
	w, h, ok := strings.Cut(s, "x")
	width, err1 := strconv.Atoi(w)
	height, err2 := strconv.Atoi(h)
	if !ok || err1 != nil || err2 != nil {
		return schema.Viewport{}, usageErr("--viewport %q: want WIDTHxHEIGHT, e.g. 1280x800", s)
	}
	return schema.Viewport{Width: width, Height: height, DeviceScaleFactor: 1}, nil
}

// resolveViewports checks the job's viewports and settles them: Viewport is
// always the first, and Viewports is set only when there are several. It
// accepts a resolved job again unchanged.
func resolveViewports(j *schema.Job) error {
	list := append([]schema.Viewport(nil), j.Viewports...)
	if len(list) == 0 {
		vp := schema.DefaultViewport
		if j.Viewport != nil {
			vp = *j.Viewport
		}
		list = []schema.Viewport{vp}
	}
	if len(list) > maxViewports {
		return usageErr("viewports: %d given; want 1 to %d", len(list), maxViewports)
	}
	seen := map[schema.Viewport]bool{}
	for i := range list {
		vp := &list[i]
		if vp.Width < 200 || vp.Width > 2560 || vp.Height < 200 || vp.Height > 16000 || vp.DeviceScaleFactor < 0 || vp.DeviceScaleFactor > 4 {
			return usageErr("viewport %dx%d at %v: width 200-2560, height 200-16000, scale up to 4", vp.Width, vp.Height, vp.DeviceScaleFactor)
		}
		if vp.DeviceScaleFactor == 0 {
			vp.DeviceScaleFactor = 1
		}
		if seen[*vp] {
			return usageErr("viewport %s listed twice", viewportName(*vp))
		}
		seen[*vp] = true
	}
	first := list[0]
	j.Viewport = &first
	j.Viewports = nil
	if len(list) > 1 {
		j.Viewports = list
		// Two pages whose slugs meet once the viewport is added (or trimmed to
		// 100 characters) would share a directory.
		urls := map[string]string{}
		for _, p := range pagesOf(j) {
			if other, dup := urls[p.Slug]; dup && other != p.URL {
				return usageErr("%s and %s both get the slug %q at viewport %s: give one of them a slug", other, p.URL, p.Slug, viewportName(p.Viewport))
			}
			urls[p.Slug] = p.URL
		}
	}
	return nil
}

// eitherViewport rejects a job file or config file that gives both viewport
// and viewports (job-configuration delta: they are mutually exclusive).
func eitherViewport(file string, vp *schema.Viewport, vps []schema.Viewport) error {
	if vp != nil && len(vps) > 0 {
		return usageErr("%s: viewport and viewports: give one", file)
	}
	return nil
}
