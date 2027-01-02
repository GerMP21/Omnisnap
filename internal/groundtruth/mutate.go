package groundtruth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/GerMP21/Omnisnap/assets/inject"
	"github.com/GerMP21/Omnisnap/internal/drivers"
	"github.com/GerMP21/Omnisnap/internal/fsutil"
	gtinject "github.com/GerMP21/Omnisnap/internal/groundtruth/inject"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Mutation capture (Task 70, SPEC-ground-truth.md): inject ONE realistic
// cross-engine bug into a settled real page, in one engine only, measure, then
// revert. Several mutants share one page load (stabilize.js has frozen the
// timers, so the page state stays comparable). The operator list, the seed
// hash and the class-wide scope are the spike's.

// MutateOps are the operators of inject/mutate.js, in rotation order.
var MutateOps = []string{
	"width-shrink", "padding", "padding-left", "margin-top", "nudge", "hide",
	"invisible", "gap", "wrap-narrow", "font-up", "nowrap", "align-self",
	"overlap", "clip", "order", "letter-spacing", "line-height", "border",
	"ellipsis-clip",
}

// DefaultMutantsPerEngine is the spike's MUT_PER_ENGINE.
const DefaultMutantsPerEngine = 4

// Mutant is one scheduled injection.
type Mutant struct {
	Slug   string // <base>~<engine>~<i>
	Base   string // the clean page's slug
	Engine string
	Index  int
	Seed   uint32
	Ops    []string // rotated: the seeded operator first, the rest as fallbacks
}

// FNV32 is the 32-bit FNV-1a hash the spike seeds mutants with.
func FNV32(s string) uint32 {
	var h uint32 = 2166136261
	for i := range len(s) {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

// ScheduleMutants builds a page's mutants: one per index, with the operator
// list rotated so a seed starts at a different operator each time.
func ScheduleMutants(baseSlug, engine string, perEngine int) []Mutant {
	if perEngine <= 0 {
		perEngine = DefaultMutantsPerEngine
	}
	out := make([]Mutant, 0, perEngine)
	for i := range perEngine {
		seed := FNV32(fmt.Sprintf("%s|%s|%d", baseSlug, engine, i))
		start := int(seed) % len(MutateOps)
		ops := append(append([]string{}, MutateOps[start:]...), MutateOps[:start]...)
		out = append(out, Mutant{
			Slug: fmt.Sprintf("%s~%s~%d", baseSlug, engine, i), Base: baseSlug,
			Engine: engine, Index: i, Seed: seed, Ops: ops,
		})
	}
	return out
}

// Eligible says whether two engines rendered the same page state: mutating a
// page they disagree about would label state differences as injected bugs
// (the spike requires >= 50 nodes and node counts within 20%).
func Eligible(a, b *schema.Capture) bool {
	if a == nil || b == nil || a.Meta.Nodes < 50 {
		return false
	}
	hi := max(a.Meta.Nodes, b.Meta.Nodes)
	if hi == 0 {
		return false
	}
	return float64(absInt(a.Meta.Nodes-b.Meta.Nodes))/float64(hi) <= 0.2
}

// MutateOptions configure a mutation capture.
type MutateOptions struct {
	Out       string
	BaseSlug  string
	Engine    string
	PerEngine int
	Timeouts  schema.Timeouts // of the scripts that inject and measure
	Logf      func(format string, args ...any)

	// Load is required; see BaselineOptions.
	Load func(ctx context.Context, s drivers.Session) error

	// RequireEffective retries the operator rotation until the label sees a
	// change and fails a mutant that never moves the page
	// (SPEC-ground-truth.md § 2). Off by default: the operator is
	// ops[seed % len(ops)], so the same page and seed always inject the same
	// bug and the dataset is reproducible.
	RequireEffective bool

	// Evidence, when set, runs while the mutation is applied and its geometry
	// is in hand. The lab uses it to write the screenshot and the probes, so
	// a mutant carries the same evidence as the clean capture it is compared
	// against; nil leaves the capture geometry-only.
	Evidence func(ctx context.Context, s drivers.Session, c *schema.Capture, base string) error
}

// MutantResult is one mutant's capture or failure.
type MutantResult struct {
	Mutant  Mutant
	Capture *schema.Capture
	Err     error
}

// BaselineOptions configure a clean measurement of a settled page.
type BaselineOptions struct {
	Engine   string
	Timeouts schema.Timeouts // of the script that measures

	// Load sizes the window, opens the page and settles it. It is required, and
	// the lab gives capture.Load, so the page is in the same state as in a
	// clean capture. This package cannot import capture, whose tests import it.
	Load func(ctx context.Context, s drivers.Session) error
}

// CaptureBaseline settles and measures the page with no mutation. The lab uses
// it as the clean reference the labels compare against; CaptureMutants uses it
// as the oracle for "this operator moved nothing".
func CaptureBaseline(ctx context.Context, s drivers.Session, o BaselineOptions) (*schema.Capture, error) {
	if o.Load == nil {
		return nil, fmt.Errorf("groundtruth: baseline: no loading step was given")
	}
	if err := o.Load(ctx, s); err != nil {
		return nil, fmt.Errorf("groundtruth: baseline: %w", err)
	}
	c, cancel := context.WithTimeout(ctx, scriptTimeout(o.Timeouts))
	raw, err := s.Evaluate(c, inject.Extract)
	cancel()
	if err != nil {
		return nil, fmt.Errorf("groundtruth: baseline: extract: %w", err)
	}
	capture := &schema.Capture{}
	if err := json.Unmarshal([]byte(raw), capture); err != nil {
		return nil, fmt.Errorf("groundtruth: baseline: extract: %w", err)
	}
	capture.Meta.Engine = o.Engine
	return capture, nil
}

// CaptureMutants settles the page once, then applies, measures and reverts
// each scheduled mutant, writing <out>/<mutant slug>/<engine>-a.json.
func CaptureMutants(ctx context.Context, s drivers.Session, o MutateOptions) ([]MutantResult, error) {
	if o.Logf == nil {
		o.Logf = func(string, ...any) {}
	}
	// The clean state of this page load is the retry oracle: a mutant that
	// moves nothing in its neighbourhood would teach the model a false
	// negative, so the next operator in the rotation is tried instead.
	baseline, err := CaptureBaseline(ctx, s, BaselineOptions{
		Engine: o.Engine, Timeouts: o.Timeouts, Load: o.Load,
	})
	if err != nil {
		return nil, err
	}
	timeout := scriptTimeout(o.Timeouts)
	c, cancel := context.WithTimeout(ctx, timeout)
	if _, err := s.Evaluate(c, gtinject.Mutate); err != nil {
		cancel()
		return nil, fmt.Errorf("groundtruth: mutate: install: %w", err)
	}
	cancel()

	mutants := ScheduleMutants(o.BaseSlug, o.Engine, o.PerEngine)
	results := make([]MutantResult, 0, len(mutants))
	for _, m := range mutants {
		if err := ctx.Err(); err != nil {
			return results, err
		}
		// The directory exists before the measurement: the Evidence hook (the
		// lab's screenshot and probes) writes into it while the bug is applied.
		if err := os.MkdirAll(filepath.Join(o.Out, m.Slug), 0o755); err != nil {
			return results, fmt.Errorf("groundtruth: %w", err)
		}
		capture, _, err := captureMutant(ctx, s, o, m, baseline, timeout)
		if err != nil {
			writeMutantError(o.Out, m, err)
			results = append(results, MutantResult{Mutant: m, Err: err})
			o.Logf("  %s: %v", m.Slug, err)
			continue
		}
		if err := writeMutantCapture(o.Out, m, capture); err != nil {
			return results, err
		}
		results = append(results, MutantResult{Mutant: m, Capture: capture})
	}
	return results, nil
}

// captureMutant applies one mutant and leaves the page as it found it. In the
// default mode it applies exactly the scheduled operator and records the result
// even when nothing moved; with requireEffective it rotates through the
// operators until one moves the target's neighbourhood.
func captureMutant(ctx context.Context, s drivers.Session, o MutateOptions, m Mutant, baseline *schema.Capture, timeout time.Duration) (*schema.Capture, *schema.Mutation, error) {
	tries := 1
	if o.RequireEffective {
		tries = len(m.Ops)
	}
	var last error
	for k := range tries {
		ops, _ := json.Marshal(rotateOps(m.Ops, k))
		c, cancel := context.WithTimeout(ctx, timeout)
		raw, err := s.Evaluate(c, fmt.Sprintf("window.__omnisnapMutate(%s, %d)", ops, m.Seed))
		cancel()
		if err != nil {
			return nil, nil, fmt.Errorf("mutation: apply: %w", err)
		}
		var res mutateResult
		if err := json.Unmarshal([]byte(raw), &res); err != nil {
			return nil, nil, fmt.Errorf("mutation: apply result: %w", err)
		}
		if !res.OK {
			return nil, nil, fmt.Errorf("mutation: no candidate for the %d operators", len(m.Ops))
		}
		c, cancel = context.WithTimeout(ctx, timeout)
		raw, err = s.Evaluate(c, inject.Extract)
		cancel()
		if err != nil {
			revert(ctx, s, timeout)
			return nil, nil, fmt.Errorf("mutation: extract: %w", err)
		}
		capture := &schema.Capture{}
		if err := json.Unmarshal([]byte(raw), capture); err != nil {
			revert(ctx, s, timeout)
			return nil, nil, fmt.Errorf("mutation: extract: %w", err)
		}
		capture.Meta.Engine = m.Engine
		mutation := &schema.Mutation{
			Op: res.Op, Rule: res.Rule, Tag: res.Tag, Scope: res.Scope,
			Candidates: res.Cands, Box: res.Box, Seed: m.Seed, Engine: m.Engine,
		}
		// Only the opt-in mode judges the mutation; the default mode records
		// it as it is and lets the dataset label it later. The check comes
		// before Evidence so a discarded attempt pays nothing for pixels.
		if o.RequireEffective {
			label, lerr := LabelMutant(baseline, capture, nil)
			if lerr != nil || !label.Effective {
				revert(ctx, s, timeout)
				last = fmt.Errorf("the %s mutant moved nothing near its target", res.Op)
				continue
			}
			mutation.Attempts = k + 1
		}
		capture.Meta.Mutation = mutation
		if o.Evidence != nil {
			base := filepath.Join(o.Out, m.Slug, m.Engine+"-a")
			if err := o.Evidence(ctx, s, capture, base); err != nil {
				revert(ctx, s, timeout)
				return nil, nil, fmt.Errorf("mutation: evidence: %w", err)
			}
		}
		revert(ctx, s, timeout)
		return capture, mutation, nil
	}
	return nil, nil, fmt.Errorf("mutation: no effective mutant in %d attempts (%v)", tries, last)
}

// mutateResult is what window.__omnisnapMutate returns.
type mutateResult struct {
	OK    bool       `json:"ok"`
	Op    string     `json:"op"`
	Rule  string     `json:"rule"`
	Tag   string     `json:"tag"`
	Scope int        `json:"scope"`
	Cands int        `json:"candidates"`
	Box   [4]float64 `json:"box"`
}

// rotateOps starts the operator list at k: a retry begins with the next
// operator instead of repeating the one that moved nothing.
func rotateOps(ops []string, k int) []string {
	if len(ops) == 0 {
		return ops
	}
	k %= len(ops)
	return append(append([]string{}, ops[k:]...), ops[:k]...)
}

func revert(ctx context.Context, s drivers.Session, timeout time.Duration) {
	c, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	_, _ = s.Evaluate(c, "window.__omnisnapMutateRevert()")
}

func writeMutantCapture(out string, m Mutant, c *schema.Capture) error {
	dir := filepath.Join(out, m.Slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("groundtruth: %w", err)
	}
	if err := fsutil.WriteAtomic(filepath.Join(dir, m.Engine+"-a.json"), func(w io.Writer) error {
		return json.NewEncoder(w).Encode(c)
	}); err != nil {
		return err
	}
	page := map[string]any{"slug": m.Slug, "base": m.Base, "url": c.Meta.URL, "group": "mut", "engine": m.Engine, "seed": m.Seed}
	return fsutil.WriteAtomic(filepath.Join(dir, "page.json"), func(w io.Writer) error {
		return json.NewEncoder(w).Encode(page)
	})
}

func writeMutantError(out string, m Mutant, err error) {
	dir := filepath.Join(out, m.Slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	_ = fsutil.WriteAtomic(filepath.Join(dir, m.Engine+"-a.error.txt"), func(w io.Writer) error {
		_, e := io.WriteString(w, err.Error()+"\n")
		return e
	})
}

func scriptTimeout(t schema.Timeouts) time.Duration {
	if t.ScriptMS > 0 {
		return time.Duration(t.ScriptMS) * time.Millisecond
	}
	return schema.DefaultScriptMS * time.Millisecond
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
