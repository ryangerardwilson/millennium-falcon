package harness

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// githubMap is the credential map c3po pass map prints. It holds names,
// orgs, and repos, never a secret.
type githubMap struct {
	Credential []struct {
		Name  string   `toml:"name"`
		Orgs  []string `toml:"orgs"`
		Repos []string `toml:"repos"`
	} `toml:"credential"`
}

// loadGitHubToken reads one credential. Tests replace it.
var loadGitHubToken = cryptGitHubToken

func githubMapPath(home string) string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "c3po", "github.toml")
}

// credentialFor is the map name for slug, preferring an exact repo match
// over an org match. ok is false when the map names none.
func credentialFor(home, slug string) (string, bool) {
	if slug == "" {
		return "", false
	}
	var m githubMap
	if _, err := toml.DecodeFile(githubMapPath(home), &m); err != nil {
		return "", false
	}
	owner, _, _ := strings.Cut(slug, "/")
	orgName := ""
	for _, c := range m.Credential {
		for _, repo := range c.Repos {
			if strings.EqualFold(repo, slug) {
				return c.Name, true
			}
		}
		if orgName == "" {
			for _, org := range c.Orgs {
				if strings.EqualFold(org, owner) {
					orgName = c.Name
				}
			}
		}
	}
	if orgName != "" {
		return orgName, true
	}
	return "", false
}

// slugFromAPI is owner/name when endpoint is repos/owner/name or a path
// under it. Any other endpoint names no repository.
func slugFromAPI(endpoint string) string {
	endpoint = strings.TrimPrefix(endpoint, "/")
	parts := strings.Split(endpoint, "/")
	if len(parts) < 3 || parts[0] != "repos" {
		return ""
	}
	slug := parts[1] + "/" + parts[2]
	if !ghSlug.MatchString(slug) {
		return ""
	}
	return slug
}

func cryptGitHubToken(home, name string) (string, error) {
	for _, vault := range []string{"Wiom", "Root"} {
		cmd := exec.Command("nebula", "crypt", vault, name)
		cmd.Env = operatorEnv(os.Environ())
		out, err := cmd.Output()
		if err != nil {
			continue
		}
		token := strings.TrimSpace(string(out))
		if token != "" {
			return token, nil
		}
	}
	return "", fmt.Errorf("credential %s could not be loaded", name)
}

// githubEnv is base with GH_TOKEN set when slug matches a mapped
// credential. GITHUB_TOKEN is cleared so gh and git use that token. The
// token is not returned.
func githubEnv(base []string, home, slug string) ([]string, error) {
	name, ok := credentialFor(home, slug)
	if !ok {
		return base, nil
	}
	token, err := loadGitHubToken(home, name)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(base)+2)
	for _, kv := range base {
		key, _, _ := strings.Cut(kv, "=")
		if key == "GH_TOKEN" || key == "GITHUB_TOKEN" {
			continue
		}
		out = append(out, kv)
	}
	return append(out, "GH_TOKEN="+token), nil
}

// gitCredential is the -c arguments that make git read GH_TOKEN. The
// helper prints the token to git and does not log it.
func gitCredential() []string {
	helper := `!f() { echo username=x-access-token; echo password=$GH_TOKEN; }; f`
	return []string{"-c", "credential.helper=", "-c", "credential.helper=" + helper}
}

// reloadTasks replaces the broker's [[task]] list with the config file.
// A read error leaves the list the broker already has.
func (b *Broker) reloadTasks() {
	if !b.configFromDisk {
		return
	}
	cfg, err := LoadConfig(ConfigPath(b.Host.Home))
	if err != nil {
		return
	}
	b.Config.Tasks = cfg.Tasks
}
