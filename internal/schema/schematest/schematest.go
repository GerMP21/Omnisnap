// Package schematest validates JSON against Omnisnap's schemas in tests of
// other packages and in the contributor command internal/schema/cmd/validate.
// Never shipped: the omnisnap binary does not import it, and a test in
// internal/cli checks that its validator stays out of the binary.
package schematest

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/GerMP21/Omnisnap/internal/schema"
)

var (
	once     sync.Once
	compiled map[string]*jsonschema.Schema
	loadErr  error
)

func schemaDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "../../../schema")
}

func load() {
	files, err := filepath.Glob(filepath.Join(schemaDir(), "*.schema.json"))
	if err != nil {
		loadErr = err
		return
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	names := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			loadErr = err
			return
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
		if err != nil {
			loadErr = err
			return
		}
		name := strings.TrimSuffix(filepath.Base(f), ".schema.json")
		if err := c.AddResource(schema.ID(name), doc); err != nil {
			loadErr = err
			return
		}
		names[name] = schema.ID(name)
	}
	compiled = map[string]*jsonschema.Schema{}
	for name, id := range names {
		s, err := c.Compile(id)
		if err != nil {
			loadErr = err
			return
		}
		compiled[name] = s
	}
}

// Compile compiles every schema/*.schema.json once, registered under its $id
// so cross-schema $refs resolve locally, and returns them by name
// ("capture", "summary", ...).
func Compile() (map[string]*jsonschema.Schema, error) {
	once.Do(load)
	return compiled, loadErr
}

// Validate fails the test unless data is valid against the named schema
// ("capture", "summary", ...).
func Validate(t testing.TB, name string, data []byte) {
	t.Helper()
	compiled, err := Compile()
	if err != nil {
		t.Fatal(err)
	}
	s, ok := compiled[name]
	if !ok {
		t.Fatalf("no schema %q", name)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if err := s.Validate(doc); err != nil {
		t.Errorf("not a valid %s: %v", name, err)
	}
}
