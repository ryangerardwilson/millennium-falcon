package c3po

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/c3po/release"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/clihelp"
	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
	"github.com/ryangerardwilson/nebula/crypt"
	"golang.org/x/term"
)

const quitCodeApp = 86

func processQuitCode(code int) int {
	if code == quitCodeApp {
		return 0
	}
	return code
}

func helpDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf c3po",
		Version: version.Version,
		Summary: "ryangerardwilson.com website & daily engineering release-notes droid.",
		Usage: []string{
			"mf c3po",
			"mf c3po release run [--dry-run] [--draft] [--force] [--since 24h] [--date YYYY-MM-DD]",
			"mf c3po release timer install|disable|status",
			"mf c3po editorial [init|path|edit]",
		},
		Sections: []clihelp.Section{
			{
				Title: "Commands",
				Rows: []clihelp.Row{
					{Command: "(no args)", Summary: "Open the Ship's Log & website admin TUI"},
					{Command: "release run", Summary: "Harvest main commits + OpenSpec diffs and publish today's log"},
					{Command: "release timer <op>", Summary: "Manage mf-c3po-releases.timer (install|disable|status)"},
					{Command: "editorial [op]", Summary: "Initialize, locate, or edit ~/.mf/config/bots/c3po/editorial/"},
					{Command: "version", Summary: "Print the installed version"},
					{Command: "help", Summary: "Show this help"},
				},
			},
			{
				Title: "TUI Keys",
				Rows: []clihelp.Row{
					{Command: "j / k", Summary: "Move cursor down / up"},
					{Command: "Enter / l", Summary: "Open or edit selected release, landing field, or page"},
					{Command: "n / x", Summary: "Create new item / delete selected item"},
					{Command: "p / r / v", Summary: "Toggle draft/published (or upload portrait) / refresh / open site"},
					{Command: "h / q", Summary: "Go back / quit"},
				},
			},
		},
		Hints: []string{
			"Config: `~/.mf/config/bots/c3po/config.yaml` (worker, schedule, GitHub sources, exclusions).",
			"Editorial prompts: `~/.mf/config/bots/c3po/editorial/{voice,selector,structure,redaction}.md`.",
			"Env overrides: `C3PO_WEB_TOKEN`, `C3PO_WEB_ORIGIN`.",
		},
	}
}

// Help is the plain-text help for mf c3po.
var Help = helpDoc().Plain()

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		helpDoc().Render(stdout)
		return 0
	}
	if len(args) == 1 && (args[0] == "version" || args[0] == "--version" || args[0] == "-v") {
		_, _ = fmt.Fprintf(stdout, "mf c3po %s\n", version.Version)
		return 0
	}
	if len(args) > 0 {
		switch args[0] {
		case "release", "releases":
			return runReleaseCmd(args[1:], stdout, stderr)
		case "editorial":
			return runEditorialCmd(args[1:], stdout, stderr)
		default:
			helpDoc().Render(stderr)
			return 2
		}
	}
	if !isTerminal(stdout) {
		helpDoc().Render(stdout)
		return 0
	}
	cfg, err := coreconfig.LoadC3PO(paths.Resolve(""))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf c3po: %v\n", err)
		return 1
	}
	origin, token, vault, item := resolveSiteConn(cfg)
	m := newModel(origin, token, func() (string, error) {
		return crypt.Get(vault, item)
	})
	program := tea.NewProgram(m, tea.WithAltScreen(), tea.WithInput(os.Stdin), tea.WithOutput(stdout))
	final, err := program.Run()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf c3po: %s\n", err.Error())
		return 1
	}
	if end, ok := final.(model); ok {
		return processQuitCode(end.exit)
	}
	return 0
}

func runReleaseCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		helpDoc().Render(stderr)
		return 2
	}
	layout := paths.Resolve("")
	cfg, err := coreconfig.LoadC3PO(layout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf c3po release: %v\n", err)
		return 1
	}
	switch args[0] {
	case "run":
		return runReleasePipeline(layout, cfg, args[1:], stdout, stderr)
	case "timer":
		return runReleaseTimer(layout, cfg, args[1:], stdout, stderr)
	default:
		helpDoc().Render(stderr)
		return 2
	}
}

func runReleasePipeline(layout paths.Layout, cfg coreconfig.C3POConfig, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("c3po release run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dryRun := fs.Bool("dry-run", false, "harvest and author without publishing to ryangerardwilson.com")
	draft := fs.Bool("draft", false, "upload as draft instead of published")
	force := fs.Bool("force", false, "publish even if an article was already published for this date")
	sinceStr := fs.String("since", "", "lookback duration override (e.g. 24h, 48h)")
	dateKey := fs.String("date", "", "date key override (YYYY-MM-DD)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var sinceDur time.Duration
	if strings.TrimSpace(*sinceStr) != "" {
		d, err := time.ParseDuration(strings.TrimSpace(*sinceStr))
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "mf c3po release run: invalid --since: %v\n", err)
			return 2
		}
		sinceDur = d
	}

	eff := cfg.ReleaseNotes.Effective()
	origin, token, vault, item := resolveSiteConn(cfg)
	resolvedDate := strings.TrimSpace(*dateKey)
	if resolvedDate == "" {
		resolvedDate = time.Now().Format("2006-01-02")
	}
	if !*dryRun && !*force {
		if m, ok := release.ReadPublishedMarker(layout, resolvedDate); ok {
			printReleaseResult(stdout, origin, release.RunResult{
				DateKey:     resolvedDate,
				Decision:    "skip",
				Reason:      fmt.Sprintf("already published for %s (%s)", resolvedDate, m.Slug),
				ArtifactDir: release.RunDir(layout, resolvedDate),
				Slug:        m.Slug,
				Title:       m.Title,
			})
			return 0
		}
	}
	var pub release.Publisher
	if token == "" {
		if tok, err := crypt.Get(vault, item); err == nil {
			token = strings.TrimSpace(tok)
		} else if !*dryRun {
			_, _ = fmt.Fprintf(stderr, "mf c3po release run: resolve %s/%s: %v\n", vault, item, err)
			return 1
		}
	}
	if token != "" {
		pub = &sitePublisher{client: &Client{Origin: origin, Token: token}}
	}

	pipe := &release.Pipeline{
		Layout: layout,
		Config: eff,
		Harvester: &release.Harvester{
			Tokens: func(v, it string) (string, error) {
				return crypt.Get(v, it)
			},
		},
		Worker:    &release.CLIWorker{Cfg: eff.Worker},
		Publisher: pub,
	}

	res, err := pipe.Run(context.Background(), release.RunOptions{
		DryRun:  *dryRun,
		Draft:   *draft,
		Force:   *force,
		Since:   sinceDur,
		DateKey: resolvedDate,
	})
	for _, w := range res.Warnings {
		_, _ = fmt.Fprintf(stderr, "warning: %s\n", w)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf c3po release run: %v\n", err)
		return 1
	}
	printReleaseResult(stdout, origin, res)
	return 0
}

func runReleaseTimer(layout paths.Layout, cfg coreconfig.C3POConfig, args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		_, _ = fmt.Fprintln(stderr, "Use: mf c3po release timer install|disable|status")
		return 2
	}
	var out string
	var err error
	switch args[0] {
	case "install":
		out, err = release.InstallTimer(layout, cfg.ReleaseNotes, "", nil)
	case "disable":
		out, err = release.DisableTimer(nil)
	case "status":
		out, err = release.TimerStatus(nil)
	default:
		_, _ = fmt.Fprintln(stderr, "Use: mf c3po release timer install|disable|status")
		return 2
	}
	if out != "" {
		_, _ = fmt.Fprintln(stdout, out)
	}
	if err != nil {
		if out == "" {
			_, _ = fmt.Fprintf(stderr, "mf c3po release timer: %v\n", err)
		}
		return 1
	}
	return 0
}

func runEditorialCmd(args []string, stdout, stderr io.Writer) int {
	layout := paths.Resolve("")
	cfg, err := coreconfig.LoadC3PO(layout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf c3po editorial: %v\n", err)
		return 1
	}
	dir := release.ResolveEditorialDir(layout, cfg.ReleaseNotes.Effective())
	sub := "path"
	if len(args) > 0 {
		sub = args[0]
	}
	switch sub {
	case "init":
		created, err := release.EnsureEditorialDefaults(dir)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "mf c3po editorial init: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "editorial dir: %s (%d file(s) created)\n", dir, len(created))
		return 0
	case "path":
		_, _ = fmt.Fprintln(stdout, dir)
		return 0
	case "edit":
		if _, err := release.EnsureEditorialDefaults(dir); err != nil {
			_, _ = fmt.Fprintf(stderr, "mf c3po editorial edit: %v\n", err)
			return 1
		}
		editor := firstNonEmpty(os.Getenv("EDITOR"), "vim")
		cmd := exec.Command(editor, dir)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			_, _ = fmt.Fprintf(stderr, "mf c3po editorial edit: %v\n", err)
			return 1
		}
		return 0
	default:
		_, _ = fmt.Fprintln(stderr, "Use: mf c3po editorial [init|path|edit]")
		return 2
	}
}

type sitePublisher struct {
	client *Client
}

func (p *sitePublisher) RecentTitles(limit int) ([]string, error) {
	items, err := p.client.ListReleases()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range items {
		if r.Status != "published" {
			continue
		}
		out = append(out, r.Title)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func printReleaseResult(stdout io.Writer, origin string, res release.RunResult) {
	_, _ = fmt.Fprintf(stdout, "date:      %s\n", res.DateKey)
	_, _ = fmt.Fprintf(stdout, "commits:   %d\n", res.CommitCount)
	_, _ = fmt.Fprintf(stdout, "decision:  %s\n", res.Decision)
	if res.Title != "" {
		_, _ = fmt.Fprintf(stdout, "title:     %s\n", res.Title)
	}
	if res.Slug != "" {
		_, _ = fmt.Fprintf(stdout, "url:       %s/logs/%s\n", strings.TrimRight(origin, "/"), res.Slug)
	}
	if res.Reason != "" {
		_, _ = fmt.Fprintf(stdout, "reason:    %s\n", res.Reason)
	}
	if res.ArtifactDir != "" {
		_, _ = fmt.Fprintf(stdout, "artifacts: %s\n", res.ArtifactDir)
	}
}

func (p *sitePublisher) PublishedForDate(dateKey string) (release.PublishedRelease, bool, error) {
	items, err := p.client.ListReleases()
	if err != nil {
		return release.PublishedRelease{}, false, err
	}
	for _, r := range items {
		if strings.EqualFold(strings.TrimSpace(r.Status), "published") && strings.TrimSpace(r.DateKey) == dateKey {
			return release.PublishedRelease{Slug: r.Slug, Title: r.Title, Status: r.Status}, true, nil
		}
	}
	return release.PublishedRelease{}, false, nil
}

func (p *sitePublisher) PublishRelease(in release.ReleasePayload) (release.PublishedRelease, error) {
	if p.client == nil {
		return release.PublishedRelease{}, errors.New("site client is nil")
	}
	created, err := p.client.CreateRelease(Release{
		Slug:         in.Slug,
		DateKey:      in.DateKey,
		Title:        in.Title,
		Subtitle:     in.Subtitle,
		Body:         in.Body,
		Tags:         in.Tags,
		Repos:        in.Repos,
		Minutes:      in.Minutes,
		Status:       in.Status,
		SourceDigest: in.SourceDigest,
	})
	if err != nil {
		return release.PublishedRelease{}, err
	}
	return release.PublishedRelease{
		Slug:   created.Slug,
		Title:  created.Title,
		Status: created.Status,
	}, nil
}

func resolveSiteConn(cfg coreconfig.C3POConfig) (origin, token, vault, item string) {
	origin = firstNonEmpty(os.Getenv("C3PO_WEB_ORIGIN"), os.Getenv("R2D2_WEB_ORIGIN"), cfg.Origin, "https://ryangerardwilson.com")
	token = firstNonEmpty(os.Getenv("C3PO_WEB_TOKEN"), os.Getenv("R2D2_WEB_TOKEN"))
	vault = firstNonEmpty(cfg.TokenVault, "Root")
	item = firstNonEmpty(cfg.TokenItem, "RGW_API_KEY")
	return origin, token, vault, item
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func isTerminal(w io.Writer) bool {
	file, ok := w.(*os.File)
	return ok && term.IsTerminal(int(file.Fd()))
}
