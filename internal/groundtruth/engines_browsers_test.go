//go:build browsers && unix

package groundtruth

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/drivers/classic"
	"github.com/GerMP21/Omnisnap/internal/process"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// expand-planted-suite task 1.3: the planted-engines user-agent script sets
// the engine's own class in each real engine, and so the planted rule of
// pe-flex-gap applies on that engine's page only.
func TestPlantedEnginesClassInRealEngines(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	h, err := NewEnginesHandler("../../" + EnginesDir)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()

	want := map[schema.Family]string{schema.FamilyBlink: ClassBlink, schema.FamilyGecko: ClassGecko, schema.FamilyWebKit: ClassWebKit}
	engines := plantedEngineSessions(t, ctx)
	if len(engines) == 0 {
		t.Skip("no engines installed")
	}
	for _, e := range engines {
		t.Run(string(e.family), func(t *testing.T) {
			s, closeAll := e.start(t, ctx)
			defer closeAll()
			for _, page := range []string{"gk", "wk", "bl", "control"} {
				if err := s.Navigate(ctx, srv.URL+"/pe-flex-gap-"+page+".html"); err != nil {
					t.Fatalf("%s: %v", page, err)
				}
				got, err := s.Evaluate(ctx, `document.documentElement.className + "|" + getComputedStyle(document.getElementById("target")).columnGap`)
				if err != nil {
					t.Fatalf("%s: %v", page, err)
				}
				class, gap, _ := strings.Cut(got, "|")
				if class != want[e.family] {
					t.Errorf("%s (%s) on pe-flex-gap-%s: class %q; want %q", e.id, e.family, page, class, want[e.family])
				}
				planted := page == want[e.family]
				if planted != (gap == "0px") {
					t.Errorf("%s on pe-flex-gap-%s: gap %s; the planted rule should apply only on the %s page", e.id, page, gap, want[e.family])
				}
			}
		})
	}
}

// plantedEngineSessions finds one browser per engine family, WebKit
// included (StartWebKit brings up its own private display when weston is
// installed).
func plantedEngineSessions(t *testing.T, ctx context.Context) []mutateEngine {
	t.Helper()
	found, err := discovery.Find(ctx, discovery.Options{})
	if err != nil {
		t.Fatal(err)
	}
	out := mutateEngines(t, ctx)
	for _, b := range found {
		b := b
		if b.Family != schema.FamilyWebKit || b.Driver == "" || hasMutateFamily(out, schema.FamilyWebKit) {
			continue
		}
		out = append(out, mutateEngine{
			id: b.ID, family: b.Family, version: b.Version,
			start: func(t *testing.T, ctx context.Context) (drivers.Session, func()) {
				p, err := process.StartWebKit(ctx, process.WebKitOptions{Driver: b.Driver, Browser: b.Executable})
				if err != nil {
					t.Fatal(err)
				}
				c := classic.New(p.URL)
				c.Capabilities = p.Capabilities
				s, err := c.NewSession(ctx)
				if err != nil {
					_ = p.Close(context.Background())
					t.Fatal(err)
				}
				return s, func() { _ = s.Close(context.Background()); _ = p.Close(context.Background()) }
			},
		})
	}
	return out
}
