package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

const HelpText = `mf config
manage Millennium Falcon YAML configuration under ~/.mf/config/

  mf config status
    show ~/.mf root, config paths, and validation state
  mf config path [ship|r2d2|k2so|c3po|r3x|l337]
    print the path to one config.yaml
  mf config desks
    print configured ship desks as JSON (projected from ~/.mf/config/ship.yaml)
  mf config validate
    strictly parse ship.yaml and all bot config.yaml files and scan for secrets
  mf config migrate [--force]
    migrate legacy configs into ~/.mf/config/ and local tokens into ~/.mf/secrets/
  mf config backup
    validate and upload secret-free ~/.mf/config/ to Nebula S3 (or MF_LOCAL_S3_DIR)
  mf config restore
    restore ~/.mf/config/ from Nebula S3 (or MF_LOCAL_S3_DIR) and validate it
`

// Run handles `mf config ...`.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		_, _ = fmt.Fprint(stdout, HelpText)
		return 0
	}
	layout := paths.Resolve("")
	switch args[0] {
	case "status":
		return runStatus(layout, stdout, stderr)
	case "path":
		return runPath(layout, args[1:], stdout, stderr)
	case "desks":
		return runDesks(layout, stdout, stderr)
	case "validate":
		if err := ValidateAll(layout); err != nil {
			_, _ = fmt.Fprintf(stderr, "mf config validate: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "ok: %s\n", layout.ConfigDir())
		return 0
	case "migrate":
		force := len(args) > 1 && args[1] == "--force"
		rep, err := Migrate(layout, force)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "mf config migrate: %v\n", err)
			return 1
		}
		for _, p := range rep.Written {
			_, _ = fmt.Fprintf(stdout, "wrote   %s\n", p)
		}
		for _, p := range rep.Secrets {
			_, _ = fmt.Fprintf(stdout, "secret  %s\n", p)
		}
		for _, p := range rep.Skipped {
			_, _ = fmt.Fprintf(stdout, "kept    %s\n", p)
		}
		return 0
	case "backup":
		uploaded, err := Backup(layout, defaultS3())
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "mf config backup: %v\n", err)
			return 1
		}
		for _, rel := range uploaded {
			_, _ = fmt.Fprintf(stdout, "backed up %s\n", rel)
		}
		return 0
	case "restore":
		restored, err := Restore(layout, defaultS3())
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "mf config restore: %v\n", err)
			return 1
		}
		for _, rel := range restored {
			_, _ = fmt.Fprintf(stdout, "restored  %s\n", rel)
		}
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "unknown mf config subcommand %q\n%s", args[0], HelpText)
		return 2
	}
}

func defaultS3() S3Client {
	if dir := strings.TrimSpace(os.Getenv("MF_LOCAL_S3_DIR")); dir != "" {
		return LocalS3{Dir: dir}
	}
	return NebulaS3{}
}

func runDesks(layout paths.Layout, stdout, stderr io.Writer) int {
	ship, err := LoadShip(layout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "mf config desks: %v\n", err)
		return 1
	}
	desks := make([]DeskConfig, 0, len(ship.Desks))
	for _, d := range ship.Desks {
		if d.ID == "" && d.Name != "" {
			d.ID = d.Name
		}
		if d.Title == "" && d.ID != "" {
			d.Title = strings.ToUpper(d.ID)
		}
		desks = append(desks, d)
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(struct {
		Desks []DeskConfig `json:"desks"`
	}{Desks: desks}); err != nil {
		_, _ = fmt.Fprintf(stderr, "mf config desks: %v\n", err)
		return 1
	}
	return 0
}

func runPath(layout paths.Layout, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "ship" {
		_, _ = fmt.Fprintln(stdout, layout.ShipConfig())
		return 0
	}
	bot, ok := paths.ParseBot(args[0])
	if !ok {
		_, _ = fmt.Fprintf(stderr, "unknown target %q (want ship, r2d2, k2so, c3po, r3x, or l337)\n", args[0])
		return 2
	}
	_, _ = fmt.Fprintln(stdout, layout.BotConfig(bot))
	return 0
}

func runStatus(layout paths.Layout, stdout, stderr io.Writer) int {
	_, _ = fmt.Fprintf(stdout, "root:   %s\n", layout.Root)
	_, _ = fmt.Fprintf(stdout, "config: %s\n", layout.ConfigDir())
	printPresence(stdout, "ship", layout.ShipConfig())
	for _, bot := range paths.AllBots() {
		printPresence(stdout, string(bot), layout.BotConfig(bot))
	}
	if err := ValidateAll(layout); err != nil {
		_, _ = fmt.Fprintf(stderr, "invalid: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "status: ok")
	return 0
}

func printPresence(w io.Writer, label, path string) {
	state := "missing"
	if _, err := os.Stat(path); err == nil {
		state = "present"
	}
	_, _ = fmt.Fprintf(w, "  %-6s %-7s %s\n", label, state, path)
}
