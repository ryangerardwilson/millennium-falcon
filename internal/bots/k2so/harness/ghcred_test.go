package harness

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCredentialForPrefersTheRepoThenTheOrg(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".config", "c3po")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := "[[credential]]\nname = \"GH_WIOM_PAT\"\norgs = [\"wiom-tech\"]\nrepos = [\"wiom-tech/genie-serviceability\"]\n"
	if err := os.WriteFile(filepath.Join(dir, "github.toml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	if name, ok := credentialFor(home, "wiom-tech/genie-serviceability"); !ok || name != "GH_WIOM_PAT" {
		t.Fatalf("repo match %q %v", name, ok)
	}
	if name, ok := credentialFor(home, "wiom-tech/genie-belief"); !ok || name != "GH_WIOM_PAT" {
		t.Fatalf("org match %q %v", name, ok)
	}
	if _, ok := credentialFor(home, "self/repo"); ok {
		t.Fatal("unmapped repo matched")
	}
	if slugFromAPI("repos/wiom-tech/genie-serviceability/pulls") != "wiom-tech/genie-serviceability" {
		t.Fatal(slugFromAPI("repos/wiom-tech/genie-serviceability/pulls"))
	}
	if slugFromAPI("user") != "" {
		t.Fatal("user named a repo")
	}
}
