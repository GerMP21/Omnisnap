package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestValidatorNotShipped (SPEC-bundle-schema.md, "The validator is not
// shipped"): the JSON Schema validator is a test and contributor dependency
// (schematest, internal/schema/cmd/validate); the omnisnap binary never links
// it, on any release platform.
func TestValidatorNotShipped(t *testing.T) {
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command on PATH")
	}
	for _, goos := range []string{"linux", "darwin", "windows"} {
		cmd := exec.Command(gobin, "list", "-deps", "github.com/GerMP21/Omnisnap/cmd/omnisnap")
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED=0")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list -deps for %s: %v", goos, err)
		}
		for _, dep := range strings.Fields(string(out)) {
			if strings.HasPrefix(dep, "github.com/santhosh-tekuri/jsonschema") ||
				strings.HasSuffix(dep, "/internal/schema/schematest") {
				t.Errorf("%s: cmd/omnisnap depends on %s", goos, dep)
			}
		}
	}
}
