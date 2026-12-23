// Package catalog manages registered Looptab jobs files and renders the
// active scheduler file under ~/.mf/config/cockpit/looptab/.
package catalog

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	mfpaths "github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

type registered struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type fileCatalog struct {
	Files []registered `json:"files"`
}

// ConfigDir returns the Cockpit Looptab config directory (~/.mf/config/cockpit/looptab).
func ConfigDir() string {
	return filepath.Join(mfpaths.Resolve("").CockpitConfigDir(), "looptab")
}

// SchedulePath returns the rendered Looptab scheduler file path.
func SchedulePath() string {
	return filepath.Join(ConfigDir(), "looptab")
}

func recordPath() string {
	return filepath.Join(ConfigDir(), "files.json")
}

func resolveEntryPath(baseDir, raw string) string {
	if filepath.IsAbs(raw) {
		return raw
	}
	return filepath.Join(baseDir, filepath.FromSlash(raw))
}

func storedEntryPath(baseDir, abs string) string {
	rel, err := filepath.Rel(baseDir, abs)
	if err == nil && rel != "." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".." {
		return filepath.ToSlash(rel)
	}
	return abs
}

func loadCatalog(path string) (fileCatalog, error) {
	body, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return fileCatalog{Files: []registered{}}, nil
	}
	if err != nil {
		return fileCatalog{}, err
	}
	var cat fileCatalog
	if err := json.Unmarshal(body, &cat); err != nil {
		return fileCatalog{}, err
	}
	if cat.Files == nil {
		cat.Files = []registered{}
	}
	baseDir := filepath.Dir(path)
	for i := range cat.Files {
		cat.Files[i].Path = resolveEntryPath(baseDir, cat.Files[i].Path)
	}
	return cat, nil
}

func saveCatalog(path string, cat fileCatalog) error {
	baseDir := filepath.Dir(path)
	out := fileCatalog{Files: make([]registered, 0, len(cat.Files))}
	for _, f := range cat.Files {
		out.Files = append(out.Files, registered{
			Name: f.Name,
			Path: storedEntryPath(baseDir, f.Path),
		})
	}
	body, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, body, 0o644)
}

func installJobs(schedule string, files []registered) error {
	var b strings.Builder
	b.WriteString("# Installed by mf cockpit looptab from registered jobs files.\n")
	if len(files) == 0 {
		b.WriteString("\n")
	}
	for _, file := range files {
		body, err := os.ReadFile(file.Path)
		if err != nil {
			return err
		}
		b.WriteString("\n")
		b.Write(body)
		if len(body) == 0 || body[len(body)-1] != '\n' {
			b.WriteByte('\n')
		}
	}
	if err := os.MkdirAll(filepath.Dir(schedule), 0o755); err != nil {
		return err
	}
	return os.WriteFile(schedule, []byte(b.String()), 0o644)
}
