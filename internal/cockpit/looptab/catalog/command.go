package catalog

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

// CommandHelp is the help for Cockpit Looptab catalog subcommands.
const CommandHelp = `mf cockpit looptab
register jobs files and install them onto the Cockpit Looptab scheduler

  mf cockpit looptab list
    list registered jobs files
  mf cockpit looptab register <path>
    register a jobs file and install it onto looptab
  mf cockpit looptab remove <name>
    remove a registered jobs file and install the rest
  mf cockpit looptab show <name>
    print one registered jobs file
  mf cockpit looptab help
    show this help
  mf cockpit looptab version
    print the mf version
`

const jobsTemplate = `# Schedules: now, hourly, hourly at <minute>, daily <time>, weekdays <time>
# A job line is a schedule and a command. ? and : on the next lines notify.
#
# daily 5am,9am,12pm,4pm /home/ryan/.local/bin/mf r2d2 gmail tidy
# ? /home/ryan/.local/bin/mf r2d2 notify heading "gmail" body "morning inbox review finished"
# : /home/ryan/.local/bin/mf r2d2 notify heading "gmail" body "morning inbox review failed"
`

type paths struct {
	record, schedule string
	jobs             string
}

func defaultPaths() paths {
	dir := ConfigDir()
	return paths{
		record:   recordPath(),
		schedule: SchedulePath(),
		jobs:     filepath.Join(dir, "jobs"),
	}
}

// JobsFile returns the first registered jobs file, creating and registering
// ~/.mf/config/cockpit/looptab/jobs from the template when none is registered.
func JobsFile() (string, error) {
	return defaultPaths().first()
}

// Install writes every registered jobs file onto ~/.mf/config/cockpit/looptab/looptab.
func Install() (int, error) {
	return defaultPaths().installAll()
}

// RenderIfMissing renders the schedule file when files.json exists and the
// schedule file is absent.
func RenderIfMissing() (int, error) {
	p := defaultPaths()
	if _, err := os.Stat(p.schedule); err == nil {
		return 0, nil
	}
	if _, err := os.Stat(p.record); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	return p.installAll()
}

func (p paths) first() (string, error) {
	cat, err := loadCatalog(p.record)
	if err != nil {
		return "", err
	}
	if len(cat.Files) > 0 {
		return cat.Files[0].Path, nil
	}
	if err := os.MkdirAll(filepath.Dir(p.jobs), 0o755); err != nil {
		return "", err
	}
	if _, err := os.Stat(p.jobs); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(p.jobs, []byte(jobsTemplate), 0o644); err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	cat.Files = []registered{{Name: fileName(p.jobs), Path: p.jobs}}
	if err := saveCatalog(p.record, cat); err != nil {
		return "", err
	}
	if err := installJobs(p.schedule, cat.Files); err != nil {
		return "", err
	}
	return p.jobs, nil
}

func (p paths) installAll() (int, error) {
	cat, err := loadCatalog(p.record)
	if err != nil {
		return 0, err
	}
	if err := installJobs(p.schedule, cat.Files); err != nil {
		return 0, err
	}
	return len(cat.Files), nil
}

// Command serves catalog subcommands (list, register, remove, show).
func Command(args []string, stdout, stderr io.Writer) int {
	return (&desk{stdout: stdout, stderr: stderr, paths: defaultPaths()}).run(args)
}

type desk struct {
	stdout, stderr io.Writer
	paths
}

func (d *desk) run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(d.stdout, CommandHelp)
		return 0
	}
	switch args[0] {
	case "help", "-h", "--help":
		if len(args) != 1 {
			return d.usage()
		}
		fmt.Fprint(d.stdout, CommandHelp)
		return 0
	case "version", "--version", "-v":
		if len(args) != 1 {
			return d.usage()
		}
		fmt.Fprintln(d.stdout, "mf cockpit looptab "+version.Version)
		return 0
	case "list":
		if len(args) != 1 {
			return d.usage()
		}
		return d.list()
	case "register":
		if len(args) != 2 {
			return d.usage()
		}
		return d.register(args[1])
	case "remove":
		if len(args) != 2 {
			return d.usage()
		}
		return d.remove(args[1])
	case "show":
		if len(args) != 2 {
			return d.usage()
		}
		return d.show(args[1])
	default:
		return d.usage()
	}
}

func (d *desk) usage() int {
	fmt.Fprint(d.stderr, CommandHelp)
	return 2
}

func (d *desk) list() int {
	cat, err := loadCatalog(d.record)
	if err != nil {
		return d.fail(err)
	}
	if len(cat.Files) == 0 {
		fmt.Fprintln(d.stdout, "no jobs files")
		return 0
	}
	for _, file := range cat.Files {
		fmt.Fprintf(d.stdout, "%s\t%s\n", file.Name, file.Path)
	}
	return 0
}

func sameFile(a, b string) bool {
	ai, err := os.Stat(a)
	if err != nil {
		return false
	}
	bi, err := os.Stat(b)
	return err == nil && os.SameFile(ai, bi)
}

func (d *desk) register(path string) int {
	abs, err := filepath.Abs(path)
	if err != nil {
		return d.fail(err)
	}
	sched, err := filepath.Abs(d.schedule)
	if err != nil {
		return d.fail(err)
	}
	if abs == sched || sameFile(abs, sched) {
		fmt.Fprintln(d.stderr, "looptab: the scheduler file is installed from registered jobs files")
		return 2
	}
	info, err := os.Stat(abs)
	if err != nil || !info.Mode().IsRegular() {
		fmt.Fprintln(d.stderr, "looptab: jobs file must be a regular file")
		return 2
	}
	name := fileName(abs)
	if name == "" {
		fmt.Fprintln(d.stderr, "looptab: jobs file name must be one word")
		return 2
	}
	cat, err := loadCatalog(d.record)
	if err != nil {
		return d.fail(err)
	}
	for _, file := range cat.Files {
		if file.Name == name {
			fmt.Fprintf(d.stderr, "looptab: jobs file %s is already registered\n", name)
			return 2
		}
	}
	cat.Files = append(cat.Files, registered{Name: name, Path: abs})
	if err := saveCatalog(d.record, cat); err != nil {
		return d.fail(err)
	}
	return d.install(cat)
}

func (d *desk) remove(name string) int {
	cat, err := loadCatalog(d.record)
	if err != nil {
		return d.fail(err)
	}
	next := fileCatalog{}
	found := false
	for _, file := range cat.Files {
		if file.Name == name {
			found = true
			continue
		}
		next.Files = append(next.Files, file)
	}
	if !found {
		fmt.Fprintf(d.stderr, "looptab: unknown jobs file %s\n", name)
		return 2
	}
	if next.Files == nil {
		next.Files = []registered{}
	}
	if err := saveCatalog(d.record, next); err != nil {
		return d.fail(err)
	}
	return d.install(next)
}

func (d *desk) show(name string) int {
	cat, err := loadCatalog(d.record)
	if err != nil {
		return d.fail(err)
	}
	for _, file := range cat.Files {
		if file.Name != name {
			continue
		}
		body, err := os.ReadFile(file.Path)
		if err != nil {
			return d.fail(err)
		}
		fmt.Fprintf(d.stdout, "%s\t%s\n", file.Name, file.Path)
		fmt.Fprint(d.stdout, string(body))
		if len(body) == 0 || body[len(body)-1] != '\n' {
			fmt.Fprintln(d.stdout)
		}
		return 0
	}
	fmt.Fprintf(d.stderr, "looptab: unknown jobs file %s\n", name)
	return 2
}

func (d *desk) install(cat fileCatalog) int {
	if err := installJobs(d.schedule, cat.Files); err != nil {
		return d.fail(err)
	}
	fmt.Fprintf(d.stdout, "installed %d jobs files\n", len(cat.Files))
	return 0
}

func (d *desk) fail(err error) int {
	fmt.Fprintf(d.stderr, "looptab: %s\n", err.Error())
	return 1
}

func fileName(path string) string {
	base := strings.ToLower(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	if base == "" || base == "." || strings.ContainsAny(base, " \t/") {
		return ""
	}
	return base
}
