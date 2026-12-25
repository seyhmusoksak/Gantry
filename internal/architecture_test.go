package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "gantry/internal/"

// TestHexagonalBoundaries verifies that dependencies only point inward.
func TestHexagonalBoundaries(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(path))
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			target, _ := strconv.Unquote(imp.Path.Value)
			inner, own := strings.CutPrefix(target, module)
			stdlib := !own && !strings.Contains(strings.Split(target, "/")[0], ".")
			if !allowed(pkg, inner, own, stdlib) {
				t.Errorf("%s must not import %s", path, target)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func allowed(pkg, inner string, own, stdlib bool) bool {
	if stdlib {
		return true
	}
	core := inner == "domain" || inner == "ports"
	switch {
	case pkg == "domain":
		return false
	case pkg == "ports":
		return own && inner == "domain"
	case pkg == "app":
		return own && core
	case strings.HasPrefix(pkg, "adapters/inbound/"):
		return !own || core || inner == "app"
	case strings.HasPrefix(pkg, "adapters/outbound/"):
		return !own || core
	}
	return true
}
