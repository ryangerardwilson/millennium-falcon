// Package bootstrap brings a fresh or existing Millennium Falcon workstation
// to a complete ready state once nebula is installed and the 1Password service
// account token is present: loading SSH keys, proxy, gh auth, and bot secrets
// from nebula crypt, restoring ~/.mf/config/ from Nebula S3 when absent,
// linking Cockpit Looptab config, syncing public and private skills into
// ~/.agents/skills/, and idempotently wiring agent MCP and PreToolUse AST hooks.
package bootstrap

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/catalog"
	skillstore "github.com/ryangerardwilson/millennium-falcon/internal/cockpit/skills/store"
	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

const HelpText = `mf bootstrap
load credentials from nebula crypt, restore config, sync skills, and wire harnesses

  mf bootstrap
    persist 1Password service account token, load SSH/proxy/gh/bot secrets from
    nebula crypt Root, restore ~/.mf/config/ from Nebula S3 if missing, sync
    public and private skills into ~/.agents/skills/, ensure Cockpit Looptab
    links, and wire Antigravity, Claude Code, Codex, and Grok MCP + AST hooks
  mf bootstrap --push-secrets
    pack ~/.mf/secrets/r2d2/{gcal,gmail,slack} and store MF_SECRETS_BUNDLE in
    nebula crypt Root (never prints secrets)
  mf bootstrap --quiet
    only print warnings and errors
  mf bootstrap --skip-crypt
    skip loading credentials from nebula crypt
  mf bootstrap --skip-restore
    skip Nebula S3 config restore
  mf bootstrap --skip-skills
    skip public/private skills sync
  mf bootstrap --skip-harness
    skip agent MCP, hook, and AGENTS.md wiring
  mf bootstrap help
    show this help
`

// Options configures one bootstrap run. Zero values select production defaults.
type Options struct {
	Layout      paths.Layout
	MFBin       string
	Quiet       bool
	SkipCrypt   bool
	SkipRestore bool
	SkipSkills  bool
	SkipHarness bool
	S3          coreconfig.S3Client
	Crypt       CryptClient
	GH          GHClient
	SyncSkills  func() error
	SyncL337    func() error
	LookPath    func(string) (string, error)
}

// Report records what Execute changed and any non-fatal warnings.
type Report struct {
	Actions  []string
	Warnings []string
}

// Run handles `mf bootstrap ...`.
func Run(args []string, stdout, stderr io.Writer) int {
	opts := Options{Layout: paths.Resolve("")}
	pushSecrets := false
	for _, arg := range args {
		switch arg {
		case "help", "-h", "--help":
			_, _ = fmt.Fprint(stdout, HelpText)
			return 0
		case "--push-secrets":
			pushSecrets = true
		case "--quiet", "-q":
			opts.Quiet = true
		case "--skip-crypt":
			opts.SkipCrypt = true
		case "--skip-restore":
			opts.SkipRestore = true
		case "--skip-skills":
			opts.SkipSkills = true
		case "--skip-harness":
			opts.SkipHarness = true
		default:
			_, _ = fmt.Fprintf(stderr, "mf bootstrap: unknown argument %q\n%s", arg, HelpText)
			return 2
		}
	}
	if pushSecrets {
		n, err := PushSecretsBundle(opts.Layout, opts.Crypt)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "mf bootstrap --push-secrets: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "stored %d secret files in nebula crypt Root (%s)\n", n, itemMFSecretsBundle)
		return 0
	}
	rep := Execute(opts)
	if !opts.Quiet {
		for _, act := range rep.Actions {
			_, _ = fmt.Fprintln(stdout, act)
		}
	}
	for _, warn := range rep.Warnings {
		_, _ = fmt.Fprintf(stderr, "mf bootstrap: warning: %s\n", warn)
	}
	return 0
}

// Execute runs every idempotent bootstrap step and returns what changed.
func Execute(opts Options) Report {
	var rep Report
	if opts.Layout.Root == "" {
		opts.Layout = paths.Resolve("")
	}
	if opts.LookPath == nil {
		opts.LookPath = exec.LookPath
	}
	if opts.MFBin == "" {
		opts.MFBin = filepath.Join(opts.Layout.Home, ".local", "bin", "mf")
	}
	if opts.S3 == nil {
		opts.S3 = coreconfig.NebulaS3{}
	}
	if opts.Crypt == nil {
		opts.Crypt = NebulaCrypt{}
	}
	if opts.GH == nil {
		opts.GH = SystemGH{}
	}
	if opts.SyncSkills == nil {
		opts.SyncSkills = skillstore.SyncDefault
	}
	if opts.SyncL337 == nil {
		mfBin := opts.MFBin
		opts.SyncL337 = func() error {
			cmd := exec.Command(mfBin, "l337", "sync")
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
			}
			return nil
		}
	}

	ensureBaseDirs(opts.Layout, &rep)
	nebulaOK := hasCommand(opts.LookPath, "nebula")
	if !opts.SkipCrypt {
		bootstrapCredentials(opts, nebulaOK, &rep)
	}
	if !opts.SkipRestore {
		restoreConfigIfMissing(opts.Layout, opts.S3, nebulaOK, &rep)
		syncL337IfReady(opts.SyncL337, nebulaOK, &rep)
	}
	mirrorGmailSignatures(opts.Layout)
	ensureLooptab(opts.Layout, &rep)
	if !opts.SkipSkills {
		syncSkillsIfReady(opts.LookPath, opts.SyncSkills, nebulaOK, &rep)
	}
	if !opts.SkipHarness {
		wireHarnesses(opts.Layout.Home, opts.MFBin, &rep)
	}
	return rep
}

func hasCommand(look func(string) (string, error), name string) bool {
	_, err := look(name)
	return err == nil
}

func ensureBaseDirs(layout paths.Layout, rep *Report) {
	if err := os.MkdirAll(layout.SecretsDir(), 0o700); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("secrets dir: %v", err))
	}
	if err := os.MkdirAll(layout.StateDir(), 0o755); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("state dir: %v", err))
	}
}

func restoreConfigIfMissing(layout paths.Layout, s3 coreconfig.S3Client, nebulaOK bool, rep *Report) {
	if _, err := os.Stat(layout.ShipConfig()); err == nil {
		rep.Actions = append(rep.Actions, "config: kept existing "+layout.ShipConfig())
		return
	}
	if !nebulaOK {
		rep.Warnings = append(rep.Warnings, "nebula not found on PATH; install nebula and set OP_SERVICE_ACCOUNT_TOKEN, then re-run 'mf bootstrap'")
		return
	}
	restored, err := coreconfig.Restore(layout, s3)
	if err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("config restore skipped: %v", err))
		return
	}
	rep.Actions = append(rep.Actions, fmt.Sprintf("config: restored %d files from Nebula S3", len(restored)))
}

func ensureLooptab(layout paths.Layout, rep *Report) {
	looptabDir := filepath.Join(layout.CockpitConfigDir(), "looptab")
	if n, err := catalog.RenderIfMissing(); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("looptab render: %v", err))
	} else if n > 0 {
		rep.Actions = append(rep.Actions, fmt.Sprintf("looptab: rendered schedule from %d jobs files", n))
	}
	if _, err := os.Stat(looptabDir); err != nil {
		return
	}
	linkPath := filepath.Join(layout.Home, ".config", "looptab")
	info, err := os.Lstat(linkPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}
	if err == nil {
		if info.Mode()&os.ModeSymlink == 0 {
			return
		}
		if target, rerr := os.Readlink(linkPath); rerr == nil && target == looptabDir {
			return
		}
		_ = os.Remove(linkPath)
	}
	if err := os.MkdirAll(filepath.Dir(linkPath), 0o755); err != nil {
		return
	}
	if err := os.Symlink(looptabDir, linkPath); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("looptab link: %v", err))
		return
	}
	rep.Actions = append(rep.Actions, "looptab: linked "+linkPath+" -> "+looptabDir)
}

func syncSkillsIfReady(look func(string) (string, error), syncFn func() error, nebulaOK bool, rep *Report) {
	if strings.TrimSpace(os.Getenv("C3PO_ACTOR")) == "agent" {
		rep.Actions = append(rep.Actions, "skills: skipped under C3PO_ACTOR=agent")
		return
	}
	if !nebulaOK || !hasCommand(look, "git") {
		rep.Warnings = append(rep.Warnings, "skills sync skipped (requires nebula and git on PATH)")
		return
	}
	if err := syncFn(); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("skills sync skipped: %v", err))
		return
	}
	rep.Actions = append(rep.Actions, "skills: synced public and private skills into ~/.agents/skills")
}

func syncL337IfReady(syncFn func() error, nebulaOK bool, rep *Report) {
	if !nebulaOK || syncFn == nil {
		return
	}
	if err := syncFn(); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("l337 sync skipped: %v", err))
		return
	}
	rep.Actions = append(rep.Actions, "l337: synced cross-agent memory with Nebula S3")
}
