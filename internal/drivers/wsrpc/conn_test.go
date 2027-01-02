package wsrpc

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/GerMP21/Omnisnap/internal/drivers"
)

type testCodec struct{}

type message struct {
	ID     int64  `json:"id"`
	Method string `json:"method"`
}

func (testCodec) Name() string { return "test" }

func (testCodec) Encode(id int64, _, method string, _ any) ([]byte, error) {
	return json.Marshal(message{ID: id, Method: method})
}

func (testCodec) Decode(b []byte) (int64, Reply, Event, bool) {
	var m message
	if json.Unmarshal(b, &m) != nil {
		return 0, Reply{}, Event{}, false
	}
	return m.ID, Reply{Result: b}, Event{}, true
}

// answering dials a browser that answers every call but "ignored".
func answering(t *testing.T) *Conn {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = ws.CloseNow() }()
		for {
			_, b, err := ws.Read(r.Context())
			if err != nil {
				return
			}
			if strings.Contains(string(b), "ignored") {
				continue
			}
			if ws.Write(r.Context(), websocket.MessageText, b) != nil {
				return
			}
		}
	}))
	t.Cleanup(srv.Close)
	c, err := Dial(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http"), testCodec{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// One call that runs out of time fails alone: the connection, shared by every
// page and frame of the browser, stays open. An iframe that vanished before it
// was set up used to take the whole browser with it.
func TestALateCallKeepsTheConnection(t *testing.T) {
	c := answering(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := c.Call(ctx, "", "ignored", nil, nil, nil); !errors.Is(err, drivers.ErrTimeout) {
		t.Fatalf("unanswered call: %v; want ErrTimeout", err)
	}
	for range 20 { // the library picks at random between a free lock and an expired context
		if _, err := c.Call(ctx, "", "late", nil, nil, nil); !errors.Is(err, drivers.ErrTimeout) {
			t.Fatalf("call with an expired context: %v; want ErrTimeout", err)
		}
	}
	if _, err := c.Call(context.Background(), "", "next", nil, nil, nil); err != nil {
		t.Errorf("the next call: %v; want an answer", err)
	}
}
