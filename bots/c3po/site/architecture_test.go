package main_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSiteLayerBoundaries enforces BD-1..BD-5 and DA-4 inside bots/c3po/site (BD-12).
func TestSiteLayerBoundaries(t *testing.T) {
	forbidden := map[string][]string{
		"internal/domain":   {"gorm.io/", "net/http", "ryangerardwilson.com/site/internal/repo", "ryangerardwilson.com/site/internal/httpapi"},
		"internal/contract": {"gorm.io/", "ryangerardwilson.com/site/internal/repo"},
		"internal/httpapi":  {"gorm.io/", "ryangerardwilson.com/site/internal/repo"},
		"internal/seed":     {"gorm.io/", "ryangerardwilson.com/site/internal/repo", "net/http"},
	}

	err := filepath.WalkDir("internal", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(path))
		banned := forbidden[pkg]
		if len(banned) == 0 {
			return nil
		}
		f, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if parseErr != nil {
			return parseErr
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			for _, deny := range banned {
				if p == deny || strings.HasPrefix(p, deny) {
					t.Errorf("%s imports %q, violating site boundary rule for %s", path, p, pkg)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
