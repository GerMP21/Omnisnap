//go:build linux && browsers

package process

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/discovery"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/drivers/bidi"
	"github.com/GerMP21/Omnisnap/internal/drivers/cdp"
	"github.com/GerMP21/Omnisnap/internal/drivers/classic"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Change cap-live-browsers, task 2.4: with real browsers open on a page, every
// process of every launched tree (renderers, content and web processes, the
// drivers, the private Weston) reads oom_score_adj 1000 after ApplyOOMScore;
// the test process and a process Omnisnap did not start keep theirs.
func TestOOMScoreOnRealBrowsers(t *testing.T) {
	orig := oomScore(t, os.Getpid())
	other := exec.Command("sleep", "120")
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Process.Kill(); _ = other.Wait() }()
	otherBefore := oomScore(t, other.Process.Pid)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><title>oom</title><p>A page, so the browsers start their renderers.</p>`)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	var opened []string
	open := func(name string, s drivers.Session, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: session: %v", name, err)
		}
		if err := s.Navigate(ctx, srv.URL); err != nil {
			t.Fatalf("%s: navigate: %v", name, err)
		}
		opened = append(opened, name)
		t.Cleanup(func() { _ = s.Close(context.Background()) })
	}
	if exe := lookFor("OMNISNAP_CHROME", "google-chrome-stable", "google-chrome", "chromium", "chrome"); exe != "" {
		b, err := StartBlink(ctx, exe, "")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = b.Close(context.Background()) })
		c, err := cdp.Dial(ctx, b.WSURL)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close() })
		s, err := c.NewSession(ctx)
		open("chrome", s, err)
	}
	if exe := lookFor("OMNISNAP_FIREFOX", "firefox", "firefox-esr"); exe != "" {
		g, err := StartGecko(ctx, exe, "")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = g.Close(context.Background()) })
		c, err := bidi.Dial(ctx, g.WSURL)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.Close(context.Background()) })
		s, err := c.NewSession(ctx)
		open("firefox", s, err)
	}
	if found, err := discovery.Find(ctx, discovery.Options{}); err == nil {
		for _, b := range found {
			if b.Family != schema.FamilyWebKit || b.ID == "wpe" || b.Driver == "" {
				continue
			}
			w, err := StartWebKit(ctx, WebKitOptions{Driver: b.Driver, Browser: b.Executable})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = w.Close(context.Background()) })
			c := classic.New(w.URL)
			c.Capabilities = w.Capabilities
			s, err := c.NewSession(ctx)
			open(b.ID, s, err)
			break
		}
	}
	if os.Getenv("CI") != "" && len(opened) < 3 {
		// The Linux CI driver job has all three: a skip there would be green
		// and prove nothing.
		t.Fatalf("opened %v; CI must open Chrome, Firefox and a WebKit", opened)
	}
	if len(opened) == 0 {
		t.Skip("no browser installed")
	}

	if err := ApplyOOMScore(); err != nil {
		t.Fatalf("ApplyOOMScore: %v", err)
	}
	// A process below the maximum is re-applied and read again 200 ms later
	// before the test fails (backlog B30): a fork after the scan inherits the
	// score or is caught by the second scan, so only a process whose score is
	// lowered again, by the browser or something else, fails. The failure
	// says who it is, so a CI run names the writer.
	type low struct {
		pid, root, first int
	}
	scan := func() (checked int, lows []low) {
		liveHandles.Range(func(k, _ any) bool {
			h := k.(*Handle)
			for _, pid := range append([]int{h.PID()}, descendants(t, h.PID())...) {
				got, ok := readScore(pid)
				if !ok {
					continue // exited since the scan
				}
				checked++
				if got != oomScoreMax {
					lows = append(lows, low{pid: pid, root: h.PID(), first: got})
				}
			}
			return true
		})
		return checked, lows
	}
	checked, lows := scan()
	if len(lows) > 0 {
		for _, l := range lows {
			t.Logf("%s (pid %d, tree of %s): oom_score_adj %d after the first apply; re-applying", comm(l.pid), l.pid, comm(l.root), l.first)
		}
		if err := ApplyOOMScore(); err != nil {
			t.Fatalf("ApplyOOMScore again: %v", err)
		}
		time.Sleep(200 * time.Millisecond)
		for _, l := range lows {
			got, ok := readScore(l.pid)
			if !ok || got == oomScoreMax {
				continue
			}
			t.Errorf("%s (pid %d, parent %s, tree of %s): oom_score_adj %d, then %d after re-applying; want %d\n  cmdline: %s\n  status: %s",
				comm(l.pid), l.pid, comm(parent(l.pid)), comm(l.root), l.first, got, oomScoreMax, cmdline(l.pid), procStatus(l.pid))
		}
	}
	t.Logf("%s open: %d processes checked, %d below %d at the first read", strings.Join(opened, ", "), checked, len(lows), oomScoreMax)
	if got := oomScore(t, os.Getpid()); got != orig {
		t.Errorf("the test process: %d; want %d", got, orig)
	}
	if got := oomScore(t, other.Process.Pid); got != otherBefore {
		t.Errorf("a process Omnisnap did not start: %d; want %d", got, otherBefore)
	}
}

func lookFor(env string, names ...string) string {
	if p := os.Getenv(env); p != "" {
		return p
	}
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

func readScore(pid int) (int, bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/oom_score_adj")
	if err != nil {
		return 0, false
	}
	v, err := strconv.Atoi(strings.TrimSpace(string(b)))
	return v, err == nil
}

func comm(pid int) string {
	b, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/comm")
	return strings.TrimSpace(string(b))
}

func parent(pid int) int {
	for _, l := range strings.Split(procStatus(pid), "; ") {
		if v, ok := strings.CutPrefix(l, "PPid:"); ok {
			n, _ := strconv.Atoi(strings.TrimSpace(v))
			return n
		}
	}
	return 0
}

// cmdline is the process's command line, cut to 300 bytes.
func cmdline(pid int) string {
	b, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	s := strings.TrimSpace(strings.ReplaceAll(string(b), "\x00", " "))
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

// procStatus is the lines of /proc/<pid>/status that say who a process is.
func procStatus(pid int) string {
	b, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status")
	var keep []string
	for _, l := range strings.Split(string(b), "\n") {
		for _, k := range []string{"Name:", "PPid:", "Uid:", "CapEff:"} {
			if strings.HasPrefix(l, k) {
				keep = append(keep, strings.Join(strings.Fields(l), " "))
			}
		}
	}
	return strings.Join(keep, "; ")
}
