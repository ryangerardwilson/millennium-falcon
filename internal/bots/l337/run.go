// Package l337 is the Millennium Falcon shared cross-agent memory and MCP bot.
package l337

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/l337/internal/mcp"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/l337/memory"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/clihelp"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

// Run executes `mf l337 <args...>`.
func Run(args []string) int {
	if err := run(args); err != nil {
		fmt.Fprintf(os.Stderr, "mf l337: %v\n", err)
		return 1
	}
	return 0
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		printUsage()
		return nil
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Println(version.Version)
		return nil
	}
	cfg, err := memory.LoadConfig()
	if err != nil {
		return err
	}
	eng, err := memory.Open(cfg)
	if err != nil {
		return err
	}
	defer eng.Close()
	ctx := context.Background()

	switch args[0] {
	case "index":
		return cmdIndex(eng, args[1:])
	case "search":
		return cmdSearch(eng, args[1:])
	case "get":
		return cmdGet(eng, args[1:])
	case "list":
		return cmdList(eng, args[1:])
	case "remember":
		return cmdRemember(ctx, eng, args[1:])
	case "forget":
		return cmdForget(ctx, eng, args[1:])
	case "harvest":
		return cmdHarvest(ctx, eng, args[1:])
	case "dream":
		return cmdDream(ctx, eng, args[1:])
	case "sync":
		return cmdSync(ctx, eng, args[1:])
	case "status":
		return cmdStatus(eng, args[1:])
	case "import-grok":
		return cmdImportGrok(ctx, eng, args[1:])
	case "mcp":
		return mcp.Serve(ctx, eng, os.Stdin, os.Stdout)
	default:
		return fmt.Errorf("unknown command %q (run `mf l337 help`)", args[0])
	}
}

func cmdIndex(eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("index", flag.ContinueOnError)
	cwd := fs.String("cwd", "", "working directory for workspace scope")
	if err := fs.Parse(args); err != nil {
		return err
	}
	dir := *cwd
	if dir == "" {
		dir, _ = os.Getwd()
	}
	out, err := eng.RenderIndex(dir)
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "" {
		fmt.Println(out)
	}
	return nil
}

func cmdSearch(eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	scope := fs.String("scope", "all", "scope: all, global, workspace, or exact scope key")
	cwd := fs.String("cwd", "", "working directory when --scope=workspace")
	limit := fs.Int("limit", 10, "maximum results")
	asJSON := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	query := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if query == "" {
		return fmt.Errorf("usage: mf l337 search [--scope all|global|workspace] <query>")
	}
	resolved := resolveCLIScope(eng, *scope, *cwd)
	hits, err := eng.Search(query, resolved, *limit)
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(hits)
	}
	for _, h := range hits {
		fmt.Printf("%s  (%s)\n  %s\n", h.Key, h.Title, strings.ReplaceAll(h.Snippet, "\n", " "))
	}
	return nil
}

func cmdGet(eng *memory.Engine, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: mf l337 get <key>")
	}
	body, err := eng.ReadFile(args[0])
	if err != nil {
		return err
	}
	fmt.Print(body)
	return nil
}

func cmdList(eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	scope := fs.String("scope", "all", "scope filter")
	cwd := fs.String("cwd", "", "working directory when --scope=workspace")
	asJSON := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	files, err := eng.ListFiles(resolveCLIScope(eng, *scope, *cwd))
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(files)
	}
	for _, f := range files {
		fmt.Printf("%-8s %s\n", f.Kind, f.Key)
	}
	return nil
}

func cmdRemember(ctx context.Context, eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("remember", flag.ContinueOnError)
	scope := fs.String("scope", "global", "global or workspace")
	cwd := fs.String("cwd", "", "working directory when --scope=workspace")
	source := fs.String("source", "operator", "source agent or operator label")
	if err := fs.Parse(args); err != nil {
		return err
	}
	text := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if text == "" {
		return fmt.Errorf("usage: mf l337 remember [--scope global|workspace] <note>")
	}
	resolved := resolveCLIScope(eng, *scope, *cwd)
	if resolved == "" || resolved == "all" {
		resolved = memory.GlobalScope
	}
	key, err := eng.Remember(ctx, resolved, *source, text)
	if err != nil {
		return err
	}
	fmt.Println(key)
	return nil
}

func cmdForget(ctx context.Context, eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("forget", flag.ContinueOnError)
	scope := fs.String("scope", "all", "scope filter")
	cwd := fs.String("cwd", "", "working directory when --scope=workspace")
	if err := fs.Parse(args); err != nil {
		return err
	}
	target := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if target == "" {
		return fmt.Errorf("usage: mf l337 forget [--scope all|global|workspace] <key-or-query>")
	}
	removed, err := eng.Forget(ctx, target, resolveCLIScope(eng, *scope, *cwd))
	if err != nil {
		return err
	}
	for _, r := range removed {
		fmt.Println("removed", r)
	}
	return nil
}

func cmdHarvest(ctx context.Context, eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("harvest", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	maxAge := fs.Int("max-age-hours", eng.Config().HarvestMaxAgeHours, "ignore transcripts older than N hours (default 120)")
	maxSessions := fs.Int("max-sessions", eng.Config().HarvestMaxSessions, "max recent sessions to harvest per run (0 for unlimited)")
	all := fs.Bool("all", false, "harvest all unread sessions regardless of age or batch cap")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rep, err := eng.HarvestWithOptions(ctx, memory.HarvestOptions{
		MaxAgeHours: *maxAge,
		MaxSessions: *maxSessions,
		All:         *all,
	})
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(rep)
	}
	fmt.Printf("scanned=%d skipped=%d observations=%d\n", rep.SessionsScanned, rep.SessionsSkipped, rep.Observations)
	return nil
}

func cmdDream(ctx context.Context, eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("dream", flag.ContinueOnError)
	force := fs.Bool("force", false, "ignore dream gates")
	scope := fs.String("scope", "all", "scope filter")
	cwd := fs.String("cwd", "", "working directory when --scope=workspace")
	asJSON := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rep, err := eng.Dream(ctx, *force, resolveCLIScope(eng, *scope, *cwd))
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(rep)
	}
	fmt.Printf("processed=%d skipped=%d topics=%d archived=%d\n",
		len(rep.ScopesProcessed), len(rep.ScopesSkipped), rep.TopicsWritten, rep.InboxArchived)
	return nil
}

func cmdSync(ctx context.Context, eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	pulled, pushed, err := eng.Sync(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("pulled=%d pushed=%d\n", pulled, pushed)
	return nil
}

func cmdStatus(eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rep, err := eng.Status()
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(rep)
	}
	fmt.Printf("data_dir: %s\nbucket:   %s (local_only=%v)\n", rep.DataDir, rep.Bucket, rep.LocalOnly)
	for _, s := range rep.Scopes {
		fmt.Printf("  %-36s topics=%d inbox=%d archive=%d last_dream=%s\n",
			s.Scope, s.Topics, s.Inbox, s.Archive, s.LastDream)
	}
	if len(rep.AgentCursors) > 0 {
		fmt.Printf("cursors:  %v\n", rep.AgentCursors)
	}
	return nil
}

func cmdImportGrok(ctx context.Context, eng *memory.Engine, args []string) error {
	fs := flag.NewFlagSet("import-grok", flag.ContinueOnError)
	dir := fs.String("dir", "", "path to grok memory-v2 directory (default ~/.grok/memory-v2)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	n, err := eng.ImportGrok(ctx, *dir)
	if err != nil {
		return err
	}
	fmt.Printf("imported=%d\n", n)
	return nil
}

func resolveCLIScope(eng *memory.Engine, scope, cwd string) string {
	s := strings.TrimSpace(scope)
	if s == "" || s == "all" || s == memory.GlobalScope {
		return s
	}
	if s == "workspace" {
		if cwd == "" {
			cwd, _ = os.Getwd()
		}
		if ws := eng.WorkspaceScopeForDir(cwd); ws != "" {
			return ws
		}
		return memory.GlobalScope
	}
	return s
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func printUsage() {
	clihelp.Doc{
		Name:    "mf l337",
		Version: version.Version,
		Summary: "Shared cross-agent memory for Claude Code, Codex, Grok Build, and Antigravity.",
		Usage:   []string{"mf l337 <command> [flags]"},
		Sections: []clihelp.Section{
			{
				Title: "Memory",
				Rows: []clihelp.Row{
					{Command: "index [--cwd <dir>]", Summary: "Print bounded global + workspace MEMORY.md index"},
					{Command: "search [--scope <s|all>] <query>", Summary: "Search memories across scopes"},
					{Command: "get <key>", Summary: "Read a stored Markdown memory file"},
					{Command: "list [--scope <s|all>]", Summary: "List stored Markdown memory files"},
					{Command: "remember [--scope <s|global>] <note>", Summary: "Store a new memory note"},
					{Command: "forget [--scope <s|all>] <key|query>", Summary: "Remove a memory entry"},
				},
			},
			{
				Title: "Sync & Maintenance",
				Rows: []clihelp.Row{
					{Command: "harvest [--max-age-hours N] [--all]", Summary: "Extract observations from recent agent transcripts"},
					{Command: "dream [--force] [--scope <scope>]", Summary: "Consolidate inbox observations into topic notes"},
					{Command: "sync", Summary: "Sync local mirror with nebula s3 bucket l337"},
					{Command: "status [--json]", Summary: "Show scope counts, dream state, and cursors"},
					{Command: "import-grok [--dir <path>]", Summary: "Import existing ~/.grok/memory-v2 notes"},
				},
			},
			{
				Title: "Server & Info",
				Rows: []clihelp.Row{
					{Command: "mcp", Summary: "Run stdio MCP server"},
					{Command: "version", Summary: "Print the installed version"},
					{Command: "help", Summary: "Show this help"},
				},
			},
		},
	}.Render(os.Stdout)
}
