package capture

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/GerMP21/Omnisnap/assets/inject"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/fsutil"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Evidence measures what the pixels and the probes say about the page as it is
// right now, and writes <base>.png and <base>.probes.json.gz:
//
//   - the full-page screenshot, capped at maxShotW/maxShotH;
//   - a re-measure, to detect a page that moved while it was captured;
//   - the causal probes (skipped with NoProbes), each a re-extract under one
//     neutralization.
//
// It fills the capture's Shot, Post, Probes and (when the window could not be
// sized) ShotNote. Page calls it for a clean capture; the mutation lab calls it
// while a bug is injected, so a mutant carries the same evidence as the clean
// run it will be compared against (SPEC-ground-truth.md §2).
func Evidence(ctx context.Context, s drivers.Session, o Options, c *schema.Capture, base string) error {
	w := min(int(math.Ceil(math.Max(float64(c.Meta.VW), float64(c.Meta.DocW)))), maxShotW)
	h := min(c.Meta.DocH, maxShotH)
	// A browser that laid the page out but painted none of its text made no
	// evidence (backlog B17): fail before the re-measure and the probes.
	png, shotNote, err := shoot(ctx, s, o, c.Root, drivers.Rect{Width: float64(w), Height: float64(h)})
	if err != nil {
		return err
	}
	var post schema.Capture
	if err := evaluateJSON(ctx, s, o, inject.Extract, &post); err != nil {
		return fmt.Errorf("re-measure: %w", err)
	}
	probes := schema.ProbesMeta{IDs: []string{}}
	if !o.NoProbes {
		probeCtx, cancelProbes := context.WithTimeout(ctx, o.scriptTimeout())
		probes, err = runProbes(probeCtx, s, o, base)
		cancelProbes()
		if err != nil {
			return err
		}
	}
	m := &c.Meta
	var notes []string
	if shotNote != "" {
		notes = append(notes, shotNote)
	}
	// Assert the viewport the page really got (Task 24): a window that could
	// not be sized changes every vh unit and vw line break, so it is recorded
	// in the capture instead of being silently measured.
	if vp := o.viewport(); m.VW != vp.Width || m.VH != vp.Height {
		notes = append(notes, fmt.Sprintf("viewport could only be sized to %dx%d", m.VW, m.VH))
	}
	if len(notes) > 0 {
		m.ShotNote = strings.Join(notes, "; ")
	}
	m.Post = schema.Post{DocH: post.Meta.DocH, Nodes: post.Meta.Nodes}
	m.Probes = probes
	m.Shot = schema.Shot{W: w, H: h}
	return fsutil.WriteAtomic(base+".png", func(f io.Writer) error {
		_, err := f.Write(png)
		return err
	})
}

// elementShotNote is the capture's shotNote when its screenshot came from
// element screenshots.
const elementShotNote = "the window screenshot held none of the page's text: taken with element screenshots of <html>"

// shoot takes the screenshot of clip and applies the not-painted rule. A
// screenshot that holds none of the page's text is taken again through
// element screenshots when the session has them (backlog B17, ZANZIBAR-67):
// on macOS runner VMs Safari's window drew no text while its element
// screenshots of <html> did. note is elementShotNote when the retake was
// used; a retake that is still unpainted fails the capture as before.
func shoot(ctx context.Context, s drivers.Session, o Options, root schema.Node, clip drivers.Rect) (shot []byte, note string, err error) {
	stepCtx, cancel := context.WithTimeout(ctx, o.scriptTimeout())
	shot, err = s.Screenshot(stepCtx, clip)
	cancel()
	if err != nil {
		return nil, "", fmt.Errorf("screenshot: %w", err)
	}
	unpainted := checkPainted(shot, root)
	if unpainted == nil {
		return shot, "", nil
	}
	es, ok := s.(drivers.ElementScreenshotter)
	if !ok || !errors.Is(unpainted, ErrUnpainted) {
		return nil, "", fmt.Errorf("screenshot: %w", unpainted)
	}
	stepCtx, cancel = context.WithTimeout(ctx, o.scriptTimeout())
	retake, err := es.ElementScreenshot(stepCtx, clip)
	cancel()
	if err == nil {
		err = checkPainted(retake, root)
	}
	switch {
	case err == nil:
		return retake, elementShotNote, nil
	case errors.Is(err, ErrUnpainted):
		return nil, "", fmt.Errorf("screenshot: %w, and none in its element screenshots", unpainted)
	default:
		return nil, "", fmt.Errorf("screenshot: %w; element screenshot: %v", unpainted, err)
	}
}
