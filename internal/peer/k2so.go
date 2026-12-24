package peer

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

// k2so runs one k2so command with the API's environment and returns its
// stdout. Tesseract never reads the harness sqlite: every peer, link, and
// message question goes through this CLI. K2SO_BIN in the API's
// environment overrides the binary; otherwise mf k2so is invoked.
func k2so(api *tmux.API, args ...string) (string, error) {
	bin, prefix := resolveK2soCommand(api)
	fullArgs := append(prefix, args...)
	cmd := exec.Command(bin, fullArgs...)
	cmd.Env = envList(api)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return stdout.String(), fmt.Errorf("k2so %s: %s", strings.Join(args, " "), msg)
	}
	return stdout.String(), nil
}

// resolveK2soCommand selects the executable and subcommand prefix for k2so.
// When K2SO_BIN is set, it is invoked directly (used by tests). Otherwise
// the running mf executable (or mf on PATH) is invoked with prefix ["k2so"],
// falling back to a standalone k2so binary on PATH only if mf is absent.
func resolveK2soCommand(api *tmux.API) (string, []string) {
	if bin := api.Env["K2SO_BIN"]; bin != "" {
		return bin, nil
	}
	if bin := api.Env["MF_BIN"]; bin != "" {
		return bin, []string{"k2so"}
	}
	if self, err := os.Executable(); err == nil && filepath.Base(self) == "mf" {
		return self, []string{"k2so"}
	}
	if path, err := lookPath(api, "mf"); err == nil {
		return path, []string{"k2so"}
	}
	if path, err := lookPath(api, "k2so"); err == nil {
		return path, nil
	}
	return "mf", []string{"k2so"}
}

// lookPath finds name on the API's PATH.
func lookPath(api *tmux.API, name string) (string, error) {
	for _, dir := range strings.Split(api.Env["PATH"], ":") {
		if dir == "" {
			continue
		}
		path := dir + "/" + name
		if p, err := exec.LookPath(path); err == nil {
			return p, nil
		}
	}
	return "", exec.ErrNotFound
}

func envList(api *tmux.API) []string {
	out := make([]string, 0, len(api.Env))
	for k, v := range api.Env {
		out = append(out, k+"="+v)
	}
	sort.Strings(out)
	return out
}
