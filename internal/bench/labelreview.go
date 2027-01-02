package bench

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed labelreview.html
var reviewPage []byte

// Review serves the owner's review of the sampled causes (`omnisnap-lab label
// review`): a local page, never part of the product. In blind mode it serves
// only the blind sample and never sends a model's label.
type Review struct {
	labels  string
	packets string
	blind   bool
	now     func() time.Time

	mu    sync.Mutex
	file  *LabelsFile
	index map[string]int
	byID  map[string]Packet
	order []string
}

// reviewItem is one cause as the page gets it.
type reviewItem struct {
	Packet
	Half string `json:"half"`
	// Model is left out in blind mode; OwnerBlind is the owner's own earlier
	// label, shown in the normal review.
	Model      *ModelLabel `json:"model,omitempty"`
	OwnerBlind string      `json:"ownerBlind,omitempty"`
	Decision   string      `json:"decision,omitempty"`
}

// NewReview opens a review. The normal one refuses to start before the blind
// sample is finished, because a label seen first cannot be blind;
// withoutBlind starts it anyway, and the report then has no agreement.
func NewReview(labels, packets string, blind, withoutBlind bool) (*Review, error) {
	f, err := LoadLabels(labels)
	if err != nil {
		return nil, err
	}
	ps, err := ReadPackets(packets)
	if err != nil {
		return nil, err
	}
	r := &Review{labels: labels, packets: packets, blind: blind, now: time.Now, file: f, index: map[string]int{}, byID: map[string]Packet{}}
	for _, p := range ps {
		r.byID[p.ID] = p
	}
	noModel, noPacket, blindLeft := 0, 0, 0
	var ids []string
	for i, l := range f.Labels {
		r.index[l.ID] = i
		if !l.Sampled {
			continue
		}
		if l.Blind && l.OwnerBlind == nil && l.Owner == nil {
			blindLeft++
		}
		if blind && !l.Blind {
			continue
		}
		if _, ok := r.byID[l.ID]; !ok {
			if !l.done() {
				noPacket++
			}
			continue // carried over: nothing to review
		}
		if !blind && l.Model == nil {
			noModel++
		}
		ids = append(ids, l.ID)
	}
	switch {
	case noPacket > 0:
		return nil, fmt.Errorf("bench: %d causes to label have no packet in %s; export them again", noPacket, packets)
	case noModel > 0:
		return nil, fmt.Errorf("bench: %d causes have no model label; import them before the review", noModel)
	case !blind && blindLeft > 0 && !withoutBlind:
		return nil, fmt.Errorf("bench: %d causes of the blind sample are not labelled yet; run the review with --blind first", blindLeft)
	}
	// Random within each half, the development half first.
	sortByHash(ids, func(id string) string {
		half := "1"
		if f.Labels[r.index[id]].Split == SplitDevelopment {
			half = "0"
		}
		return half + hashHex("review", f.Seed, id)
	})
	r.order = ids
	return r, nil
}

// Left is how many causes still need a decision, and Total how many there are.
func (r *Review) Left() (left, total int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range r.order {
		if r.item(id).Decision == "" {
			left++
		}
	}
	return left, len(r.order)
}

func (r *Review) item(id string) reviewItem {
	l := r.file.Labels[r.index[id]]
	it := reviewItem{Packet: r.byID[id], Half: l.Split}
	if r.blind {
		if l.OwnerBlind != nil {
			it.Decision = l.OwnerBlind.Label
		}
		return it
	}
	it.Model = l.Model
	if l.OwnerBlind != nil {
		it.OwnerBlind = l.OwnerBlind.Label
	}
	if l.Owner != nil {
		it.Decision = l.Owner.Label
	}
	return it
}

var errDecided = errors.New("the cause already has a final label, so it can no longer be labelled blind")

// decide records one decision and writes labels.json before returning.
func (r *Review) decide(id, label string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byID[id]; !ok {
		return fmt.Errorf("unknown cause %q", id)
	}
	i, ok := r.index[id]
	if !ok || !validCategory(label) {
		return fmt.Errorf("unknown cause or category")
	}
	l := &r.file.Labels[i]
	dec := &OwnerLabel{Label: label, Date: day(r.now())}
	old := *l
	if r.blind {
		if !l.Blind {
			return fmt.Errorf("cause %s is not in the blind sample", id)
		}
		if l.Owner != nil {
			return errDecided
		}
		l.OwnerBlind = dec
	} else {
		l.Owner = dec
	}
	if err := r.file.Save(r.labels); err != nil {
		*l = old
		return err
	}
	return nil
}

// Handler serves the page. It answers only requests addressed to a loopback
// host, so a web page the owner visits cannot reach it through DNS.
func (r *Review) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(reviewPage)
	})
	mux.HandleFunc("GET /items", func(w http.ResponseWriter, _ *http.Request) {
		r.mu.Lock()
		items := make([]reviewItem, 0, len(r.order))
		for _, id := range r.order {
			items = append(items, r.item(id))
		}
		r.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"blind": r.blind, "categories": LabelCategories, "items": items})
	})
	mux.HandleFunc("GET /crops/{name}", func(w http.ResponseWriter, q *http.Request) {
		name := q.PathValue("name")
		if name != filepath.Base(name) || !strings.HasSuffix(name, ".png") {
			http.NotFound(w, q)
			return
		}
		b, err := os.ReadFile(filepath.Join(r.packets, CropsDir, name))
		if err != nil {
			http.NotFound(w, q)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("POST /decision", func(w http.ResponseWriter, q *http.Request) {
		// A form on another site cannot send this content type.
		if q.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "want application/json", http.StatusUnsupportedMediaType)
			return
		}
		var d struct{ ID, Label string }
		if err := json.NewDecoder(http.MaxBytesReader(w, q.Body, 4096)).Decode(&d); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := r.decide(d.ID, d.Label); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		if host, _, err := net.SplitHostPort(q.Host); err != nil || !loopbackHost(host) {
			http.Error(w, "local only", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, q)
	})
}

func loopbackHost(h string) bool { return h == "127.0.0.1" || h == "localhost" }

// ListenReview listens on 127.0.0.1 only: the crops are third-party pages.
func ListenReview(port int) (net.Listener, error) {
	return net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
}
