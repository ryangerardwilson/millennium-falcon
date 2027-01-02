package cli

import (
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/clihelp"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

const Usage = "Use: mf r3x | mf r3x serve | mf r3x play <track> | mf r3x open <music_dir> | mf r3x snapshot [--pending] | mf r3x restore [--pending] | mf r3x config | mf r3x end | mf r3x reload"

func helpDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf r3x",
		Version: version.Version,
		Summary: "DJ music player and Nebula S3 music sync.",
		Usage:   []string{"mf r3x [command] [args...]"},
		Sections: []clihelp.Section{
			{
				Title: "Playback",
				Rows: []clihelp.Row{
					{Command: "(no args)", Summary: "Open your saved library in the Super+T Musica tab"},
					{Command: "serve", Summary: "Run the headless player daemon for the Musica overlay"},
					{Command: "play <track>", Summary: "Play a specific audio file immediately in the terminal"},
					{Command: "open <music_dir>", Summary: "Open a directory for one session without changing config"},
				},
			},
			{
				Title: "Session & Config",
				Rows: []clihelp.Row{
					{Command: "snapshot [--pending]", Summary: "Save active Musica track and offset for reboot resume"},
					{Command: "restore [--pending]", Summary: "Resume saved Musica playback in a detached serve daemon"},
					{Command: "reload", Summary: "Replace the running session with this binary and resume playback"},
					{Command: "end", Summary: "Stop playback and end the running r3x session"},
					{Command: "config", Summary: "Open the r3x config in your editor"},
					{Command: "version", Summary: "Print the installed version"},
					{Command: "help", Summary: "Show this help"},
				},
			},
		},
	}
}

// HelpText is the plain-text help for mf r3x.
var HelpText = helpDoc().Plain()

// WriteHelp renders formatted help to out.
func WriteHelp(out io.Writer) {
	helpDoc().Render(out)
}
