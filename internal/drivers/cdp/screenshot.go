package cdp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/GerMP21/Omnisnap/internal/drivers"
)

// Screenshot returns a PNG of clip (document coordinates).
//
// Chrome can render a clip beyond the viewport in one shot, but meanwhile it
// tells the page that its window is 1x1 px. A page that builds its content by
// window size answers by taking parts out, and the image shows that instead of
// what was measured. So a clip taller than the viewport is taken one screen at
// a time and joined, which the page's window size does not notice. The
// single shot stays for a clip wider than the viewport, because a joined image
// has no pixels past the right edge, and for a scaled screen, whose image is
// in device pixels.
func (s *Session) Screenshot(ctx context.Context, clip drivers.Rect) ([]byte, error) {
	var vp [3]float64 // width, height, scale
	raw, err := s.Evaluate(ctx, viewportProbe)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(raw), &vp); err != nil {
		return nil, fmt.Errorf("cdp: screenshot: viewport %q: %w", raw, err)
	}
	if clip.X == 0 && clip.Y == 0 && clip.Width <= vp[0] && clip.Height > vp[1] && vp[2] == 1 {
		return drivers.ScrollAndStitch(ctx, s.Evaluate, func(ctx context.Context) ([]byte, error) {
			return s.capture(ctx, map[string]any{"format": "png", "fromSurface": true})
		}, clip.Width, clip.Height, int(vp[1]))
	}
	return s.captureBeyond(ctx, clip)
}

func (s *Session) captureBeyond(ctx context.Context, clip drivers.Rect) ([]byte, error) {
	params := map[string]any{
		"format": "png",
		"clip": map[string]any{
			"x": clip.X, "y": clip.Y, "width": clip.Width, "height": clip.Height, "scale": 1,
		},
		"captureBeyondViewport": true,
		"fromSurface":           true,
	}
	return s.capture(ctx, params)
}

func (s *Session) capture(ctx context.Context, params map[string]any) ([]byte, error) {
	var res struct {
		Data string `json:"data"`
	}
	if err := s.call(ctx, "Page.captureScreenshot", params, &res); err != nil {
		return nil, err
	}
	png, err := base64.StdEncoding.DecodeString(res.Data)
	if err != nil {
		return nil, fmt.Errorf("cdp: screenshot: %w", err)
	}
	return png, nil
}
