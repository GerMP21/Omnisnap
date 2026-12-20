package internals

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// findingsPackages turn captures into findings: Go's random map order must
// not reach their output (make-findings-deterministic, backlog B47).
var findingsPackages = []string{"internal/layoutdiff", "internal/triage", "internal/triage/evidence", "internal/pipeline"}

// orderFree reports whether a range statement carries an `// order-free:
// <reason>` comment on its line or the line before.
func orderFree(fset *token.FileSet, f *ast.File, r *ast.RangeStmt) bool {
	line := fset.Position(r.Pos()).Line
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			l := fset.Position(c.Pos()).Line
			if (l == line || l == line-1) && strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(c.Text, "//")), "order-free:") &&
				len(strings.TrimSpace(strings.SplitN(c.Text, "order-free:", 2)[1])) > 0 {
				return true
			}
		}
	}
	return false
}

// unmarkedMapRanges lists every range over a map in dir's non-test files
// that is not marked order-free, as file:line.
func unmarkedMapRanges(t *testing.T, dir string) []string {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range pkgs {
		var files []*ast.File
		for _, f := range p.Files {
			files = append(files, f)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
		conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil), Error: func(error) {}}
		_, _ = conf.Check(dir, fset, files, info)
		for _, f := range files {
			ast.Inspect(f, func(n ast.Node) bool {
				r, ok := n.(*ast.RangeStmt)
				if !ok {
					return true
				}
				tv, ok := info.Types[r.X]
				if !ok {
					t.Errorf("%s: cannot type the ranged expression", fset.Position(r.Pos()))
					return true
				}
				if _, isMap := tv.Type.Underlying().(*types.Map); isMap && !orderFree(fset, f, r) {
					out = append(out, filepath.ToSlash(fset.Position(r.Pos()).String()))
				}
				return true
			})
		}
	}
	return out
}

func TestFindingsCodeDoesNotDependOnMapOrder(t *testing.T) {
	for _, pkg := range findingsPackages {
		for _, loc := range unmarkedMapRanges(t, filepath.Join("..", "..", pkg)) {
			t.Errorf("%s ranges over a map: iterate in a fixed order, or mark it `// order-free: <reason>` if the order cannot reach the output", loc)
		}
	}
}
