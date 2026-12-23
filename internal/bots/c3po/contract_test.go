package c3po

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestOpenAPIContractMatchesSiteServerRoutes(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	repoRoot := filepath.Join(filepath.Dir(file), "..", "..", "..")

	specRaw, err := os.ReadFile(filepath.Join(repoRoot, "openapi", "openapi.yaml"))
	if err != nil {
		t.Fatalf("read openapi.yaml: %v", err)
	}
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(specRaw, &doc); err != nil {
		t.Fatalf("parse openapi.yaml: %v", err)
	}

	siteRaw, err := os.ReadFile(filepath.Join(repoRoot, "bots", "c3po", "site", "main.go"))
	if err != nil {
		t.Fatalf("read bots/c3po/site/main.go: %v", err)
	}
	routeRE := regexp.MustCompile(`mux\.HandleFunc\("(GET|POST|PUT|DELETE) (/api/v1/[^"]+)"`)
	matches := routeRE.FindAllStringSubmatch(string(siteRaw), -1)
	if len(matches) == 0 {
		t.Fatal("no /api/v1 routes found in bots/c3po/site/main.go")
	}

	serverOps := map[string]bool{}
	for _, m := range matches {
		method := strings.ToLower(m[1])
		path := m[2]
		serverOps[method+" "+path] = true
		ops, ok := doc.Paths[path]
		if !ok {
			t.Errorf("server route %s %s missing from openapi/openapi.yaml", m[1], path)
			continue
		}
		if _, ok := ops[method]; !ok {
			t.Errorf("server method %s on %s missing from openapi/openapi.yaml", m[1], path)
		}
	}
	for path, ops := range doc.Paths {
		for key := range ops {
			switch key {
			case "get", "post", "put", "delete":
				if !serverOps[key+" "+path] {
					t.Errorf("openapi/openapi.yaml documents %s %s which is not registered in bots/c3po/site/main.go", strings.ToUpper(key), path)
				}
			}
		}
	}
}
