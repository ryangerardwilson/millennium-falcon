// Package looptab is mf cockpit looptab: the absorbed Looptab scheduler engine,
// registered jobs-file catalog, and operator TUI screen.
package looptab

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	c3poscreen "github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/screen"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/catalog"
	engineapp "github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/app"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/quitcode"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

var errNoVim = errors.New("vim is not on PATH")

// Help is the help for mf cockpit looptab.
const Help = `mf cockpit looptab
run, inspect, schedule, and edit Looptab jobs

  mf cockpit looptab
    open the interactive Looptab jobs screen
  mf cockpit looptab run [now|job <id>]
    run the scheduler daemon (or one job / now-jobs)
  mf cockpit looptab now [index-or-job-id]
    list registered jobs or run one immediately
  mf cockpit looptab check
    validate ~/.mf/config/cockpit/looptab/looptab
  mf cockpit looptab status [json|watch]
    show active Looptab loops
  mf cockpit looptab inspect [job-or-run-id]
    inspect live or completed job output
  mf cockpit looptab stream [index]
    stream live job output
  mf cockpit looptab kill <index>
    kill an active loop by status index
  mf cockpit looptab service <install|start|stop|restart|status|remove>
    manage mf-looptab.service
  mf cockpit looptab list|register <path>|remove <name>|show <name>
    manage registered jobs files under ~/.mf/config/cockpit/looptab/
  mf cockpit looptab help
    show this help

In the interactive screen: enter runs the selected job now, l does the same,
h goes back, q quits Cockpit, e edits the jobs file in vim and reinstalls
every registered jobs file onto ~/.mf/config/cockpit/looptab/looptab, and ?
lists the shortcuts.
`

// Run serves mf cockpit looptab. args are the arguments after the screen name.
func Run(args []string, stdout, stderr io.Writer) int {
	id, rest, err := c3poscreen.TakeResume(args)
	if err != nil {
		fmt.Fprint(stderr, Help)
		return 2
	}
	if len(rest) == 0 {
		return openScreen(id, stderr)
	}
	if len(rest) == 1 && isHelp(rest[0]) {
		fmt.Fprint(stdout, Help)
		return 0
	}
	if len(rest) == 1 && isVersion(rest[0]) {
		fmt.Fprintln(stdout, "mf cockpit looptab "+version.Version)
		return 0
	}
	switch rest[0] {
	case "list", "register", "remove", "show":
		return catalog.Command(rest, stdout, stderr)
	case "run", "now", "check", "status", "inspect", "stream", "kill", "service":
		if err := engineapp.Run(rest, version.Version); err != nil {
			fmt.Fprintf(stderr, "looptab: %s\n", err.Error())
			return 1
		}
		return 0
	default:
		fmt.Fprint(stderr, Help)
		return 2
	}
}

func openScreen(id string, stderr io.Writer) int {
	code, err := show(id)
	if err != nil {
		fmt.Fprintf(stderr, "looptab: %s\n", err.Error())
		return 1
	}
	return quitcode.Process(code)
}

func show(id string) (int, error) {
	term, err := openTerminal()
	if err != nil {
		return 0, err
	}
	defer term.close()
	sess, err := c3poscreen.OpenSession("looptab", id)
	if err != nil {
		return 0, err
	}
	m := &model{
		load: func(ctx context.Context) ([]job, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			rows, err := engineapp.ListJobs()
			if err != nil {
				return nil, err
			}
			jobs := make([]job, 0, len(rows))
			for _, r := range rows {
				jobs = append(jobs, job{
					Index:    r.Index,
					ID:       r.ID,
					Schedule: r.Schedule,
					Kind:     r.Kind,
					CWD:      r.CWD,
					Action:   r.Action,
				})
			}
			return jobs, nil
		},
		session: sess,
		run: func(j job) error {
			return term.away(func() error { return engineapp.RunJobIndex(j.Index) })
		},
		edit: editor{
			lookVim:  func() (string, error) { return exec.LookPath("vim") },
			jobsFile: catalog.JobsFile,
			install:  catalog.Install,
			open: func(vim, path string) error {
				return term.away(func() error { return runVim(vim, path) })
			},
		}.edit,
	}
	if place, ok := sess.Restored(); ok {
		m.selected = place.Cursor
	}
	if err := m.loop(term); err != nil {
		return 0, err
	}
	return m.exit, nil
}

type editor struct {
	lookVim  func() (string, error)
	jobsFile func() (string, error)
	install  func() (int, error)
	open     func(vim, path string) error
}

func (e editor) edit() (int, error) {
	vim, err := e.lookVim()
	if err != nil {
		return 0, errNoVim
	}
	path, err := e.jobsFile()
	if err != nil {
		return 0, err
	}
	if err := e.open(vim, path); err != nil {
		return 0, err
	}
	return e.install()
}

func runVim(vim, path string) error {
	cmd := exec.Command(vim, path)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func isHelp(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "--help"
}

func isVersion(arg string) bool {
	return arg == "version" || arg == "-v" || arg == "--version"
}
