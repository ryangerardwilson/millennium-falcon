package tool

import (
	"fmt"
	"path/filepath"
)

// EnsureGrokSidebarOff writes [features] sidebar = false when
// ~/.grok/config.toml exists and that key is absent. A key already in the
// file stays as it is. A missing config.toml is left missing.
func EnsureGrokSidebarOff(home string) error {
	path := filepath.Join(home, grokConfig)
	data, err := readFile(path, false)
	if err != nil || data == nil {
		return err
	}
	next, err := defaultGrokSidebarOff(path, data)
	if err != nil {
		return err
	}
	if string(next) == string(data) {
		return nil
	}
	return writeFile(path, next)
}

// defaultGrokSidebarOff returns data with [features] sidebar = false when
// that key is absent. A key already in the file stays as it is.
func defaultGrokSidebarOff(path string, data []byte) ([]byte, error) {
	doc, err := parseTOML(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	_, ok, err := doc.lookup(tablePath("features"), "sidebar")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if ok {
		return data, nil
	}
	if err := doc.set(tablePath("features"), "sidebar", "false"); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return []byte(doc.String()), nil
}
