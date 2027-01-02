package bench

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/GerMP21/Omnisnap/internal/fsutil"
	"github.com/GerMP21/Omnisnap/internal/groundtruth"
	"github.com/GerMP21/Omnisnap/internal/schema"
)

// Packet is what a labeller is given about one cause (design decision 2 of
// measure-real-site-precision): what differs and two crops. It never holds the
// tier, the score or another label, which would tell the labeller what
// Omnisnap already thinks.
type Packet struct {
	ID       string `json:"id"`
	Finding  string `json:"finding"`
	URL      string `json:"url"`
	Baseline string `json:"baseline"`
	Engine   string `json:"engine"`
	// Runs are the captures the crops were cut from.
	Runs         LabelRuns `json:"runs"`
	Selector     string    `json:"selector"`
	Kinds        []string  `json:"kinds"`
	Title        string    `json:"title"`
	Explanation  string    `json:"explanation,omitempty"`
	BaselineCrop string    `json:"baselineCrop"`
	EngineCrop   string    `json:"engineCrop"`
	// Boxes and Delta are the element's geometry in document px; a box is
	// null where the element does not exist.
	Boxes schema.Boxes `json:"boxes"`
	Delta schema.Delta `json:"delta"`
	// Instances is how many elements of the page show the same difference.
	Instances int `json:"instances"`
	// Notes say what a crop cannot show.
	Notes        []string `json:"notes,omitempty"`
	PromptSHA256 string   `json:"promptSha256"`
}

// PacketsFile lists the packets of an export, one JSON object per line; the
// crops are in CropsDir next to it.
const (
	PacketsFile = "packets.jsonl"
	CropsDir    = "crops"
)

// Crop geometry in screenshot px: the margin around the element, the smallest
// window, the tallest one, and the tallest image written (a taller window is
// scaled down).
const (
	cropMargin    = 160
	cropMinW      = 640
	cropMinH      = 480
	cropMaxH      = 3000
	cropMaxImageH = 1500
	outlinePx     = 3
)

// ExportOptions are `omnisnap-lab label export`'s.
type ExportOptions struct {
	SetDir, Bundles, Out, Repo string
	Labels                     string // labels.json: read when it exists, and written
	Seed                       string // for a new file
	Sizes                      SampleSizes
	Workers                    int
	NewRound                   bool // labels already finished count as carried over
}

// ExportResult is what an export did.
type ExportResult struct {
	Labels  *LabelsFile
	Packets int
	Carried []string // causes whose finished labels stay
}

// ExportPackets scores a labelled set's pages, draws the sample, brings
// labels.json up to date and writes a packet for each sampled cause that still
// needs a label.
func ExportPackets(o ExportOptions) (*ExportResult, error) {
	set, err := Load(o.SetDir)
	if err != nil {
		return nil, err
	}
	if set.Source != "labelled" {
		return nil, fmt.Errorf("bench: set %s has source %q, not labelled", set.Name, set.Source)
	}
	if _, err := os.Stat(filepath.Join(o.Out, PacketsFile)); err == nil {
		return nil, fmt.Errorf("bench: %s already holds packets; use a new --out", o.Out)
	}
	prompt, err := PromptHash(o.Repo)
	if err != nil {
		return nil, err
	}
	f, err := loadLabelsIfAny(o.Labels)
	if err != nil {
		return nil, err
	}
	if f == nil {
		f = &LabelsFile{Seed: o.Seed, Round: 1}
	} else if o.NewRound {
		f.Round++
	}
	f.Sizes = o.Sizes
	runs, err := RunDirs(o.Bundles)
	if err != nil {
		return nil, err
	}
	outcomes, _, err := ScoreBundlesParallel(set, runs[:1], o.Workers)
	if err != nil {
		return nil, err
	}
	causes, _ := setCauses(outcomes)
	todo, err := f.Update(causes)
	if err != nil {
		return nil, err
	}
	captured := map[string]string{}
	crops := filepath.Join(o.Out, CropsDir)
	if err := os.MkdirAll(crops, 0o755); err != nil {
		return nil, err
	}
	var lines bytes.Buffer
	enc := json.NewEncoder(&lines)
	enc.SetEscapeHTML(false)
	images := cropSource{run: runs[0]}
	sortByHash(todo, func(c SetCause) string { return c.Case.ID + "\x00" + c.Engine + "\x00" + causeID(c) })
	for _, c := range todo {
		p, err := writePacket(crops, c, prompt, &images)
		if err != nil {
			return nil, err
		}
		if err := enc.Encode(p); err != nil {
			return nil, err
		}
	}
	res := &ExportResult{Labels: f, Packets: len(todo)}
	for i := range f.Labels {
		l := &f.Labels[i]
		if l.Sampled && l.done() {
			res.Carried = append(res.Carried, l.ID)
		}
		if l.Captured == "" {
			d, ok := captured[l.Case]
			if !ok {
				rec, _, err := groundtruth.ReadSession(runs[0], l.Case)
				if err != nil {
					return nil, err
				}
				d = rec.Date
				captured[l.Case] = d
			}
			l.Captured = d
		}
	}
	if err := fsutil.WriteAtomic(filepath.Join(o.Out, PacketsFile), func(w io.Writer) error {
		_, err := w.Write(lines.Bytes())
		return err
	}); err != nil {
		return nil, err
	}
	return res, f.Save(o.Labels)
}

// cropSource keeps the last page's screenshots: the causes come page by page.
type cropSource struct {
	run, key         string
	baseline, engine image.Image
}

func (s *cropSource) load(c SetCause) (image.Image, image.Image) {
	if key := c.Case.ID + "\x00" + c.Engine; key != s.key {
		dir := filepath.Join(s.run, c.Case.ID)
		s.key, s.baseline, s.engine = key, ReadImage(dir, c.Baseline, c.Runs.named().Baseline), ReadImage(dir, c.Engine, c.Runs.named().Engine)
	}
	return s.baseline, s.engine
}

func writePacket(dir string, c SetCause, prompt string, src *cropSource) (Packet, error) {
	id := causeID(c)
	x := c.Cause
	p := Packet{ID: id, Finding: x.ID, URL: c.Case.Page, Baseline: c.Baseline, Engine: c.Engine, Runs: c.Runs.named(),
		Selector: x.Selector, Kinds: x.Kinds, Title: x.Title, Boxes: x.Boxes, Delta: x.Delta,
		Instances: max(1, x.Count), PromptSHA256: prompt}
	if x.KBDetail != nil {
		p.Explanation = x.KBDetail.Explanation
	}
	a, b := src.load(c)
	for _, s := range []struct {
		name  string
		img   image.Image
		own   *[4]float64
		other *[4]float64
		out   *string
	}{{c.Baseline, a, x.Boxes.Baseline, x.Boxes.Engine, &p.BaselineCrop}, {c.Engine, b, x.Boxes.Engine, x.Boxes.Baseline, &p.EngineCrop}} {
		if s.img == nil {
			p.Notes = append(p.Notes, s.name+": no screenshot")
			continue
		}
		crop, notes := cropElement(s.img, s.own, s.other)
		for _, n := range notes {
			p.Notes = append(p.Notes, s.name+": "+n)
		}
		*s.out = id + "-" + s.name + ".png"
		var buf bytes.Buffer
		if err := png.Encode(&buf, crop); err != nil {
			return p, fmt.Errorf("bench: crop %s: %w", *s.out, err)
		}
		if err := os.WriteFile(filepath.Join(dir, *s.out), buf.Bytes(), 0o644); err != nil {
			return p, err
		}
	}
	return p, nil
}

// cropElement cuts the window around an element out of a full-page screenshot
// and outlines it. An element this engine does not have is shown as the place
// it has in the other one, without an outline. The lab captures at a device
// pixel ratio of 1, so document px are screenshot px.
func cropElement(img image.Image, own, other *[4]float64) (image.Image, []string) {
	var notes []string
	box := own
	if box == nil {
		notes = append(notes, "the element does not exist here; the crop shows where the other engine has it")
		box = other
	}
	bounds := img.Bounds()
	if box == nil {
		box = &[4]float64{0, 0, float64(bounds.Dx()), float64(cropMinH)}
	}
	pixels := func(b *[4]float64) image.Rectangle {
		return image.Rect(int(b[0]), int(b[1]), int(b[0]+b[2]+0.999), int(b[1]+b[3]+0.999)).Add(bounds.Min)
	}
	el := pixels(box)
	// Both engines' crops show the same columns of the page, at the same size
	// and with the element's top at the same height, so they can be compared
	// side by side.
	left, right, tall := el.Min.X, el.Max.X, el.Dy()
	if o := other; o != nil {
		if r := pixels(o); r.Max.X > bounds.Min.X && r.Min.X < bounds.Max.X {
			left, right = min(left, r.Min.X), max(right, r.Max.X)
		}
		tall = max(tall, pixels(o).Dy())
	}
	if own != nil {
		if el.Dx() == 0 || el.Dy() == 0 {
			notes = append(notes, "the element has no area")
		} else if !el.Overlaps(bounds) {
			notes = append(notes, "the element is outside the screenshot")
		}
	}
	w := min(max(right-left+2*cropMargin, cropMinW), bounds.Dx())
	h := min(max(tall+2*cropMargin, cropMinH), cropMaxH, bounds.Dy())
	x := left + (right-left)/2 - w/2
	y := el.Min.Y + tall/2 - h/2
	if tall+2*cropMargin > cropMaxH {
		y = el.Min.Y - cropMargin
		if el.Dy()+cropMargin > cropMaxH {
			notes = append(notes, "the element is taller than the crop, which shows its top")
		}
	}
	x = min(max(x, bounds.Min.X), bounds.Max.X-w)
	y = min(max(y, bounds.Min.Y), bounds.Max.Y-h)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), img, image.Pt(x, y), draw.Src)
	scale := (h + cropMaxImageH - 1) / cropMaxImageH
	if own != nil {
		outline(out, el.Sub(image.Pt(x, y)), outlinePx*scale)
	}
	if scale > 1 {
		notes = append(notes, fmt.Sprintf("the crop is scaled down %d times", scale))
		return shrink(out, scale), notes
	}
	return out, notes
}

// outline draws a frame just outside r.
func outline(img *image.RGBA, r image.Rectangle, t int) {
	red := image.NewUniform(color.RGBA{R: 255, B: 60, A: 255})
	o := r.Inset(-t)
	for _, s := range []image.Rectangle{
		image.Rect(o.Min.X, o.Min.Y, o.Max.X, r.Min.Y), image.Rect(o.Min.X, r.Max.Y, o.Max.X, o.Max.Y),
		image.Rect(o.Min.X, r.Min.Y, r.Min.X, r.Max.Y), image.Rect(r.Max.X, r.Min.Y, o.Max.X, r.Max.Y),
	} {
		draw.Draw(img, s, red, image.Point{}, draw.Src)
	}
}

// shrink averages k by k blocks.
func shrink(src *image.RGBA, k int) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, max(1, b.Dx()/k), max(1, b.Dy()/k)))
	for y := 0; y < out.Bounds().Dy(); y++ {
		for x := 0; x < out.Bounds().Dx(); x++ {
			var sum [4]int
			n := 0
			for dy := 0; dy < k && y*k+dy < b.Dy(); dy++ {
				for dx := 0; dx < k && x*k+dx < b.Dx(); dx++ {
					i := src.PixOffset(x*k+dx, y*k+dy)
					for c := range sum {
						sum[c] += int(src.Pix[i+c])
					}
					n++
				}
			}
			i := out.PixOffset(x, y)
			for c := range sum {
				out.Pix[i+c] = uint8(sum[c] / n)
			}
		}
	}
	return out
}

// ReadPackets reads an export's packets.
func ReadPackets(dir string) ([]Packet, error) {
	f, err := os.Open(filepath.Join(dir, PacketsFile))
	if err != nil {
		return nil, fmt.Errorf("bench: %w", err)
	}
	defer func() { _ = f.Close() }()
	var out []Packet
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		var p Packet
		if err := json.Unmarshal(sc.Bytes(), &p); err != nil {
			return nil, fmt.Errorf("bench: %s line %d: %w", PacketsFile, n, err)
		}
		out = append(out, p)
	}
	return out, sc.Err()
}

// ImportLabels merges a model's lines into labels.json. Bad lines are named in
// the error; the others are saved.
func ImportLabels(labels, repo string, lines io.Reader, now time.Time) (int, []error, error) {
	f, err := LoadLabels(labels)
	if err != nil {
		return 0, nil, err
	}
	prompt, err := PromptHash(repo)
	if err != nil {
		return 0, nil, err
	}
	merged, rejected := f.Import(lines, prompt, now)
	return merged, rejected, f.Save(labels)
}
