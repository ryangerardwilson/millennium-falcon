package tool

import (
	"encoding/json"
	"fmt"
	"path/filepath"
)

const agySettings = ".gemini/antigravity-cli/settings.json"

// agyOwned maps a record row to the settings.json key it writes.
var agyOwned = []struct {
	row string
	key string
}{
	{"color_scheme", "colorScheme"},
	{"alt_screen_mode", "altScreenMode"},
	{"tool_permission", "toolPermission"},
	{"artifact_review_policy", "artifactReviewPolicy"},
}

func snapshotAgy(home string) (state, error) {
	st := state{settings: map[string]string{}}
	path := filepath.Join(home, agySettings)
	data, err := readFile(path, true)
	if err != nil {
		return st, err
	}
	obj, err := parseJSONObject(data)
	if err != nil {
		return st, fmt.Errorf("%s: %w", path, err)
	}
	for _, owned := range agyOwned {
		raw, err := obj.value(owned.key)
		if err != nil {
			return st, fmt.Errorf("%s: %w", path, err)
		}
		if raw == nil {
			continue
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return st, fmt.Errorf("%s %s: expected a string", path, owned.key)
		}
		st.settings[owned.row] = value
	}
	return st, nil
}

func planAgy(home string, st state) ([]fileWrite, error) {
	path := filepath.Join(home, agySettings)
	old, err := readFile(path, true)
	if err != nil {
		return nil, err
	}
	obj, err := parseJSONObject(old)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, owned := range agyOwned {
		value, ok := st.settings[owned.row]
		if !ok {
			continue
		}
		if err := obj.set(owned.key, func(string) string { return jsonString(value) }); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	return changed(nil, "agy", path, old, obj.data), nil
}
