package cdp

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

// A Blink browser without a window calls itself HeadlessChrome in its user
// agent, and some sites answer that with another page (backlog B56). Each
// session sends the user agent the browser sends with a window. Nothing else
// that shows the automation is changed: navigator.webdriver stays true
// (OpenSpec change send-regular-chrome-user-agent).

const headlessName = "HeadlessChrome/"

// identityTimeout bounds reading the client hints.
const identityTimeout = 10 * time.Second

// hintsPage is a page every Blink browser has without a network and treats as
// secure: client hints exist only there, and about:blank is not one.
const hintsPage = "chrome://version/"

// readHints gives the browser's own client hints as the metadata that
// Emulation.setUserAgentOverride takes, or null while the page is not loaded.
// An override without them would remove them from every request.
const readHints = `(async () => {
  if (!navigator.userAgentData) return null;
  const h = await navigator.userAgentData.getHighEntropyValues(
    ['architecture', 'bitness', 'formFactors', 'fullVersionList', 'model', 'platformVersion', 'wow64']);
  if (!h.brands || !h.brands.length || !h.fullVersionList || !h.fullVersionList.length) return null;
  const m = {};
  for (const k of ['brands', 'fullVersionList', 'platform', 'platformVersion', 'architecture', 'model', 'mobile', 'bitness', 'wow64', 'formFactors']) {
    if (h[k] !== undefined) m[k] = h[k];
  }
  return m;
})()`

// userAgentOverride is the parameters of Emulation.setUserAgentOverride for
// this browser, read once. nil leaves the browser as it is: it does not call
// itself headless, or its hints could not be read. A capture then records the
// user agent that was sent.
func (b *Browser) userAgentOverride(ctx context.Context) (map[string]any, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.identified {
		return b.override, nil
	}
	var v struct {
		UserAgent string `json:"userAgent"`
	}
	if err := b.call(ctx, "Browser.getVersion", nil, &v); err != nil {
		return nil, err
	}
	if strings.Contains(v.UserAgent, headlessName) {
		hints := b.clientHints(ctx)
		if err := ctx.Err(); err != nil {
			return nil, err // the caller gave up: the next session tries again
		}
		if hints != nil {
			b.override = map[string]any{
				"userAgent":         strings.ReplaceAll(v.UserAgent, headlessName, "Chrome/"),
				"userAgentMetadata": hints,
			}
		}
	}
	b.identified = true
	return b.override, nil
}

// clientHints reads the hints in a tab of its own, so the captured page's
// history starts at about:blank as before. nil when the browser gives none.
func (b *Browser) clientHints(ctx context.Context) json.RawMessage {
	ctx, cancel := context.WithTimeout(ctx, identityTimeout)
	defer cancel()
	var target struct {
		TargetID string `json:"targetId"`
	}
	if b.call(ctx, "Target.createTarget", map[string]any{"url": hintsPage}, &target) != nil {
		return nil
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), identityTimeout)
		defer cancel()
		_ = b.call(ctx, "Target.closeTarget", map[string]any{"targetId": target.TargetID}, nil)
	}()
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if b.call(ctx, "Target.attachToTarget", map[string]any{"targetId": target.TargetID, "flatten": true}, &attached) != nil {
		return nil
	}
	for {
		var out struct {
			Result struct {
				Value json.RawMessage `json:"value"`
			} `json:"result"`
		}
		// An error here is the page being replaced while it loads: ask again.
		res, err := b.c.Call(ctx, attached.SessionID, "Runtime.evaluate",
			map[string]any{"expression": readHints, "awaitPromise": true, "returnByValue": true}, nil, nil)
		if err == nil && json.Unmarshal(res, &out) == nil && len(out.Result.Value) > 0 && string(out.Result.Value) != "null" {
			return out.Result.Value
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(50 * time.Millisecond):
		}
	}
}
