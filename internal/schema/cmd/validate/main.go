// Command validate checks files against Omnisnap's JSON Schemas, for
// contributors: go run ./internal/schema/cmd/validate [-schema name] file...
//
// The schema comes from -schema, else the file's $schema, else its name in a
// bundle (host.json, summary.json, job.json, findings.json,
// <engine>-<run>.json is a capture) or a project (omnisnap.config.json), and a .ndjson file is a progress stream validated line by line.
// Exit 0 when every file is valid, 1 when any is not, 2 for a usage problem
// or a file whose schema it cannot tell. Not shipped: the validator it uses
// stays out of the omnisnap binary (SPEC-bundle-schema.md).
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/GerMP21/Omnisnap/internal/schema"
	"github.com/GerMP21/Omnisnap/internal/schema/schematest"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

const (
	exitOK      = 0
	exitInvalid = 1
	exitUsage   = 2
)

var captureName = regexp.MustCompile(`^[a-z][a-z0-9-]*-[ab]\.json$`)

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	force := fs.String("schema", "", "validate every file against this schema ("+strings.Join(schema.Names, ", ")+")")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: go run ./internal/schema/cmd/validate [-schema name] file...")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return exitUsage
	}
	if *force != "" && !slices.Contains(schema.Names, *force) {
		fmt.Fprintf(stderr, "validate: no schema %q (have %s)\n", *force, strings.Join(schema.Names, ", "))
		return exitUsage
	}
	compiled, err := schematest.Compile()
	if err != nil {
		fmt.Fprintf(stderr, "validate: compiling the schemas: %v\n", err)
		return exitUsage
	}
	code := exitOK
	for _, file := range fs.Args() {
		c := check(file, *force, compiled, stdout)
		code = max(code, c)
	}
	return code
}

// check validates one file and prints "ok <file>" or the file and its errors.
func check(file, force string, compiled map[string]*jsonschema.Schema, out io.Writer) int {
	b, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintf(out, "%s: %v\n", file, err)
		return exitUsage
	}
	ndjson := strings.HasSuffix(file, ".ndjson")
	name := force
	if name == "" {
		name = pick(file, b, ndjson)
	}
	if name == "" {
		fmt.Fprintf(out, "%s: cannot tell the schema: no $schema, not a bundle file name (host.json, summary.json, job.json, <engine>-<run>.json, *.ndjson); use -schema\n", file)
		return exitUsage
	}
	s := compiled[name]
	if !ndjson {
		if err := validate(s, b); err != nil {
			fmt.Fprintf(out, "%s: not a valid %s:\n%v\n", file, name, err)
			return exitInvalid
		}
		fmt.Fprintf(out, "ok %s\n", file)
		return exitOK
	}
	bad := false
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for n := 1; sc.Scan(); n++ {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		if err := validate(s, line); err != nil {
			fmt.Fprintf(out, "%s:%d: not a valid %s:\n%v\n", file, n, name, err)
			bad = true
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(out, "%s: %v\n", file, err)
		return exitUsage
	}
	if bad {
		return exitInvalid
	}
	fmt.Fprintf(out, "ok %s\n", file)
	return exitOK
}

// pick names the schema of a file from its $schema, else its name.
func pick(file string, b []byte, ndjson bool) string {
	if ndjson {
		return "progress"
	}
	var doc struct {
		Schema string `json:"$schema"`
	}
	if json.Unmarshal(b, &doc) == nil && doc.Schema != "" {
		for _, n := range schema.Names {
			if doc.Schema == schema.ID(n) {
				return n
			}
		}
	}
	switch base := filepath.Base(file); {
	case base == "host.json", base == "summary.json", base == "job.json", base == "findings.json":
		return strings.TrimSuffix(base, ".json")
	case base == "omnisnap.config.json":
		return "config"
	case captureName.MatchString(base):
		return "capture"
	}
	return ""
}

func validate(s *jsonschema.Schema, b []byte) error {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		return err
	}
	return s.Validate(doc)
}
