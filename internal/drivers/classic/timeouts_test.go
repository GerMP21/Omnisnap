package classic

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/GerMP21/Omnisnap/internal/drivers"
)

// A job can give pages and scripts longer than the driver's default timeouts;
// the driver must not end them first.
func TestLongerDeadlinesReachTheDriver(t *testing.T) {
	type limits struct{ Script, PageLoad int }
	var sent []limits
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value := "null"
		switch r.URL.Path {
		case "/session":
			value = `{"sessionId":"s1","capabilities":{}}`
		case "/session/s1/timeouts":
			var l limits
			if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
				t.Error(err)
			}
			sent = append(sent, l)
		case "/session/s1/execute/async":
			value = "[1]"
		case "/session/s1/alert/dismiss":
			w.WriteHeader(http.StatusNotFound)
			value = `{"error":"no such alert","message":""}`
		}
		_, _ = w.Write([]byte(`{"value":` + value + `}`))
	}))
	defer srv.Close()
	s, err := New(srv.URL).NewSession(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	within := func(d time.Duration, f func(context.Context) error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), d)
		defer cancel()
		if err := f(ctx); err != nil {
			t.Fatal(err)
		}
	}
	load := func(ctx context.Context) error { return s.Navigate(ctx, "https://example.com/") }
	eval := func(ctx context.Context) error { _, err := s.Evaluate(ctx, "1"); return err }

	within(30*time.Second, load)
	within(60*time.Second, eval)
	if len(sent) != 1 || sent[0] != (limits{60000, 30000}) {
		t.Fatalf("timeouts sent with the default deadlines: %v; want only 60000/30000 at the start", sent)
	}
	within(90*time.Second, load)
	if len(sent) != 2 || sent[1].Script != 60000 || sent[1].PageLoad < 85000 {
		t.Fatalf("timeouts sent: %v; want pageLoad raised to about 90000", sent)
	}
	within(100*time.Second, eval)
	if len(sent) != 3 || sent[2].Script < 95000 || sent[2].PageLoad < 85000 {
		t.Fatalf("timeouts sent: %v; want script raised to about 100000, pageLoad kept", sent)
	}
}

// The caller's deadline decides how long a command may take; the client's own
// limit is for a caller that gave none.
func TestTheCallersDeadlineLimitsACall(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte(`{"value":{"ready":true}}`))
	}))
	defer srv.Close()
	c := New(srv.URL)
	c.limit = 50 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := c.Status(ctx); err != nil {
		t.Errorf("a slow answer within the caller's deadline: %v", err)
	}
	if err := c.Status(context.Background()); !errors.Is(err, drivers.ErrTimeout) {
		t.Errorf("without a deadline: %v; want ErrTimeout", err)
	}
}

// The session dismisses the dialogs itself, and the requested capabilities stay as they were.
func TestSessionsDismissDialogs(t *testing.T) {
	requested := map[string]any{"alwaysMatch": map[string]any{"browserName": "MiniBrowser"}}
	got := withPrompts(requested)
	want := map[string]any{"alwaysMatch": map[string]any{"browserName": "MiniBrowser", "unhandledPromptBehavior": "ignore"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("withPrompts = %v; want %v", got, want)
	}
	if len(requested["alwaysMatch"].(map[string]any)) != 1 {
		t.Errorf("the caller's capabilities changed: %v", requested)
	}
}
