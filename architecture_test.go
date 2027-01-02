package tesseract_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const modulePath = "github.com/ryangerardwilson/millennium-falcon"

func TestPackagesImportOnlyWhatTheirRuleAllows(t *testing.T) {
	// allowedImports is the dependency rule for every package in this module:
	// the module packages it may import. tmux and snapshot are the core and import
	// no adapter or UI package; UI and entry packages depend on them, not the
	// reverse. A new package fails this test until it is given a row.
	allowedImports := map[string][]string{
		"":                             nil,
		"cmd/mf":                       {"internal/bootstrap", "internal/bots/c3po", "internal/bots/k2so", "internal/bots/l337", "internal/bots/r2d2", "internal/bots/r3x/cli", "internal/cli", "internal/cockpit", "internal/core/config"},
		"cmd/tesseract":                {"internal/cli"},
		"internal/appdb":               {"internal/core/orm"},
		"internal/assets":              {""},
		"internal/batterywatch":        nil,
		"internal/bootstrap":           {"internal/cockpit/looptab/catalog", "internal/cockpit/skills/store", "internal/core/config", "internal/core/paths"},
		"internal/browser":             {"internal/quickshell", "internal/snapshot", "internal/space", "internal/tmux"},
		"internal/clean":               nil,
		"internal/core/brokerwire":     nil,
		"internal/core/clihelp":        nil,
		"internal/core/config":         {"internal/core/paths"},
		"internal/core/orm":            nil,
		"internal/core/paths":          nil,
		"internal/cli":                 {"internal/assets", "internal/batterywatch", "internal/browser", "internal/clean", "internal/core/clihelp", "internal/desktop", "internal/display", "internal/gitgate", "internal/keyd", "internal/bots/r3x/cli", "internal/peer", "internal/powersaver", "internal/quickshell", "internal/reboot", "internal/slack", "internal/sleepwatch", "internal/snapshot", "internal/space", "internal/spacenav", "internal/tmux", "internal/tool", "internal/version"},
		"internal/slack":               {"internal/slack/app"},
		"internal/slack/app":           {"internal/core/orm", "internal/version"},
		"internal/sleepwatch":          nil,
		"internal/desktop":             {"internal/appdb", "internal/assets", "internal/core/orm", "internal/gitgate", "internal/tool"},
		"internal/display":             nil,
		"internal/gitgate":             nil,
		"internal/keyd":                {"internal/core/clihelp", "internal/version"},
		"internal/bots/r3x/app":        {"internal/bots/r3x/config", "internal/bots/r3x/download", "internal/bots/r3x/library", "internal/bots/r3x/player", "internal/bots/r3x/session", "internal/bots/r3x/store", "internal/bots/r3x/visualizer"},
		"internal/bots/r3x/cli":        {"internal/bots/r3x/app", "internal/bots/r3x/cloud", "internal/bots/r3x/config", "internal/bots/r3x/download", "internal/bots/r3x/session", "internal/bots/r3x/store", "internal/core/clihelp", "internal/version"},
		"internal/bots/r3x/cloud":      {"internal/bots/r3x/library"},
		"internal/bots/r3x/config":     {"internal/core/config", "internal/core/paths"},
		"internal/bots/r3x/download":   {"internal/bots/r3x/cloud", "internal/bots/r3x/library", "internal/bots/r3x/store"},
		"internal/bots/r3x/library":    nil,
		"internal/bots/r3x/player":     nil,
		"internal/bots/r3x/session":    nil,
		"internal/bots/r3x/store":      {"internal/core/orm"},
		"internal/bots/r3x/visualizer": nil,
		"internal/peer":                {"internal/appdb", "internal/core/orm", "internal/snapshot", "internal/tmux"},
		"internal/powersaver":          {"internal/core/clihelp", "internal/core/paths", "internal/version"},
		"internal/quickshell":          {"internal/assets", "internal/snapshot", "internal/tmux"},
		"internal/reboot":              {"internal/appdb", "internal/bots/r3x/session", "internal/snapshot", "internal/space", "internal/tmux"},
		"internal/snapshot":            {"internal/appdb", "internal/core/orm", "internal/tmux"},
		"internal/space":               nil,
		"internal/spacenav":            {"internal/browser", "internal/space"},
		"internal/tmux":                nil,
		"internal/tool":                {"internal/appdb", "internal/core/orm"},
		"internal/version":             nil,
		"tools/oapigen":                nil,
	}

	// The terminal browser and the musica player may use a UI framework.
	thirdPartyImporters := map[string]bool{
		"internal/browser":           true,
		"internal/spacenav":          true,
		"internal/bots/r3x/app":      true,
		"internal/bots/r3x/download": true,
		"internal/core/config":       true,
		"internal/core/orm":          true,
		"internal/bots/r3x/store":    true,
		"tools/oapigen":              true,
		"internal/appdb":             true,
		"internal/desktop":           true,
		"internal/peer":              true,
		"internal/tool":              true,
		"internal/slack/app":         true,
		"internal/snapshot":          true,
	}

	imports := moduleImports(t)
	for pkg := range allowedImports {
		if _, ok := imports[pkg]; !ok {
			t.Errorf("allowedImports has a row for %q, which has no Go files", pkg)
		}
	}
	for pkg, deps := range imports {
		if checkSubsystemBoundary(t, pkg, deps) {
			continue
		}
		allowed, known := allowedImports[pkg]
		if !known {
			t.Errorf("package %q has no dependency rule in allowedImports", pkg)
			continue
		}
		for _, dep := range deps {
			if strings.HasPrefix(dep, "third-party:") {
				if !thirdPartyImporters[pkg] {
					t.Errorf("package %q imports %s; only declared adapters may import a third-party module", pkg, strings.TrimPrefix(dep, "third-party:"))
				}
				continue
			}
			if !contains(allowed, dep) {
				t.Errorf("package %q imports %q, which its rule does not allow", pkg, dep)
			}
		}
	}
}

// moduleImports maps each package directory, relative to the module root, to
// the module packages and third-party modules its non-test files import.
func moduleImports(t *testing.T) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	err := filepath.WalkDir(".", func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (strings.HasPrefix(entry.Name(), ".") && path != "." || entry.Name() == "node_modules" || filepath.ToSlash(path) == "bots/c3po/site") {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(path))
		if pkg == "." {
			pkg = ""
		}
		for _, spec := range file.Imports {
			if dep, ok := importedDependency(strings.Trim(spec.Path.Value, `"`)); ok && !contains(out[pkg], dep) {
				out[pkg] = append(out[pkg], dep)
			}
		}
		if _, ok := out[pkg]; !ok {
			out[pkg] = nil
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for pkg := range out {
		sort.Strings(out[pkg])
	}
	return out
}

func importedDependency(path string) (string, bool) {
	if path == modulePath {
		return "", true
	}
	if rest, ok := strings.CutPrefix(path, modulePath+"/"); ok {
		return rest, true
	}
	if first, _, _ := strings.Cut(path, "/"); strings.Contains(first, ".") {
		return "third-party:" + path, true
	}
	return "", false
}

// checkSubsystemBoundary enforces Millennium Falcon bot and cockpit
// dependency direction and declared third-party adapters (BD-1..BD-5, BD-12):
// - internal/bots/r2d2/* depends only on itself and internal/core/*
// - internal/bots/k2so/* depends only on itself, internal/bots/r2d2/*, and internal/core/*
// - internal/bots/c3po/* depends only on itself, internal/core/*, and internal/version
// - internal/cockpit/* depends only on itself, internal/bots/r2d2/*, internal/bots/l337, internal/bots/r3x/cli, internal/keyd, internal/core/*, and internal/version (never c3po or k2so)
func checkSubsystemBoundary(t *testing.T, pkg string, deps []string) bool {
	t.Helper()
	var allowedPrefixes []string
	var allowedThirdParty []string
	switch {
	case pkg == "internal/bots/r2d2" || strings.HasPrefix(pkg, "internal/bots/r2d2/"):
		allowedPrefixes = []string{"internal/bots/r2d2", "internal/core/", "internal/version"}
		allowedThirdParty = []string{"github.com/BurntSushi/toml", "github.com/charmbracelet/bubbletea", "golang.org/x/", "gorm.io/gorm", "modernc.org/sqlite"}
	case pkg == "internal/bots/k2so" || strings.HasPrefix(pkg, "internal/bots/k2so/"):
		allowedPrefixes = []string{"internal/bots/k2so", "internal/bots/r2d2", "internal/core/", "internal/version"}
		allowedThirdParty = []string{"github.com/BurntSushi/toml", "golang.org/x/", "gorm.io/gorm"}
	case pkg == "internal/bots/c3po" || strings.HasPrefix(pkg, "internal/bots/c3po/"):
		allowedPrefixes = []string{"internal/bots/c3po", "internal/core/", "internal/version"}
		allowedThirdParty = []string{"github.com/charmbracelet/bubbletea", "github.com/ryangerardwilson/nebula", "golang.org/x/"}
	case pkg == "internal/bots/l337" || strings.HasPrefix(pkg, "internal/bots/l337/"):
		allowedPrefixes = []string{"internal/bots/l337", "internal/core/", "internal/version"}
		allowedThirdParty = []string{"github.com/BurntSushi/toml", "github.com/ryangerardwilson/nebula", "gorm.io/gorm"}
	case pkg == "internal/cockpit" || strings.HasPrefix(pkg, "internal/cockpit/"):
		allowedPrefixes = []string{"internal/cockpit", "internal/bots/r2d2", "internal/bots/l337", "internal/bots/r3x/cli", "internal/core/", "internal/keyd", "internal/version"}
		allowedThirdParty = []string{"github.com/charmbracelet/bubbletea", "github.com/charmbracelet/lipgloss", "github.com/charmbracelet/x/", "github.com/robfig/cron", "github.com/ryangerardwilson/nebula", "golang.org/x/", "gopkg.in/yaml.v3"}
	default:
		return false
	}
	for _, dep := range deps {
		if tp, ok := strings.CutPrefix(dep, "third-party:"); ok {
			if !matchesAnyPrefix(tp, allowedThirdParty) {
				t.Errorf("package %q imports undeclared third-party module %q", pkg, tp)
			}
			continue
		}
		if !matchesAnyPrefix(dep, allowedPrefixes) {
			t.Errorf("package %q imports %q, violating Millennium Falcon boundary rules", pkg, dep)
		}
	}
	return true
}

func matchesAnyPrefix(dep string, prefixes []string) bool {
	for _, p := range prefixes {
		if dep == p || strings.HasPrefix(dep, p) {
			return true
		}
	}
	return false
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
