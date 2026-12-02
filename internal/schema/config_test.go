package schema

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// settle-public-surface-questions group 8 (backlog B7 row 5): the config file
// is the job file's settings without pages and output, under config/1.json.

// The config is input, like the job: decoding is strict, and every field
// survives the round trip.
func TestConfigRoundTrip(t *testing.T) {
	for _, f := range fixtures(t, "config") {
		t.Run(filepath.Base(f), func(t *testing.T) {
			in, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			c, err := DecodeConfig(bytes.NewReader(in))
			if err != nil {
				t.Fatal(err)
			}
			out, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			if !sameJSON(t, in, out) {
				t.Errorf("round trip changed the config:\n in: %s\nout: %s", in, out)
			}
			validate(t, "config", c)
		})
	}
}

func TestDecodeConfigNamesTheField(t *testing.T) {
	for _, in := range []string{`{"pages":[{"url":"https://example.com/"}]}`, `{"output":"x"}`, `{"run":3}`} {
		_, err := DecodeConfig(strings.NewReader(in))
		var field string
		_ = json.Unmarshal([]byte(strings.SplitN(strings.TrimPrefix(in, "{"), ":", 2)[0]), &field)
		if err == nil || !strings.Contains(err.Error(), `"`+field+`"`) {
			t.Errorf("DecodeConfig(%s) = %v; want an error naming %q", in, err, field)
		}
	}
}

// Config's fields are exactly the schema's properties, and exactly Job's
// fields without pages and output: a setting added to the job is added here.
func TestConfigFieldsMatchSchemaAndJob(t *testing.T) {
	jsonNames := func(v any) []string {
		var out []string
		ty := reflect.TypeOf(v)
		for i := range ty.NumField() {
			name, _, _ := strings.Cut(ty.Field(i).Tag.Get("json"), ",")
			out = append(out, name)
		}
		slices.Sort(out)
		return out
	}
	b, err := os.ReadFile(filepath.Join(schemaDir, "config.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties map[string]any `json:"properties"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	var props []string
	for p := range doc.Properties {
		props = append(props, p)
	}
	slices.Sort(props)
	cfg := jsonNames(Config{})
	if !slices.Equal(cfg, props) {
		t.Errorf("Config fields %v; config.schema.json properties %v", cfg, props)
	}
	job := slices.DeleteFunc(jsonNames(Job{}), func(n string) bool { return n == "pages" || n == "output" })
	if !slices.Equal(cfg, job) {
		t.Errorf("Config fields %v; Job fields without pages and output %v", cfg, job)
	}
}

// The job file wins over the config, field by field; the config fills what
// the job leaves unset.
func TestConfigUnderJob(t *testing.T) {
	three, one := 3, 1
	yes := true
	c := &Config{Engines: []string{"chrome"}, Baseline: "edge", Runs: &three, Neutral: &yes,
		Viewport: &Viewport{Width: 390, Height: 844}, Timeouts: &Timeouts{NavigationMS: 45000, ScriptMS: 90000}, HostID: "ci"}
	j := &Job{Pages: []PageRef{{URL: "https://example.com/"}}, Runs: &one, Timeouts: &Timeouts{ScriptMS: 5000}}
	c.Under(j)
	if *j.Runs != 1 || j.Baseline != "edge" || !slices.Equal(j.Engines, []string{"chrome"}) || !*j.Neutral || j.HostID != "ci" {
		t.Errorf("job after Under: %+v", j)
	}
	if j.Timeouts.NavigationMS != 45000 || j.Timeouts.ScriptMS != 5000 {
		t.Errorf("timeouts %+v; want the job's script timeout and the config's navigation timeout", j.Timeouts)
	}
	if j.Viewport.Width != 390 {
		t.Errorf("viewport %+v", j.Viewport)
	}
	j.Viewport.Width = 1280
	if c.Viewport.Width != 390 {
		t.Error("Under shares the config's viewport with the job")
	}
}
