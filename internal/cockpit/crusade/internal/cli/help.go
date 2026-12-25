package cli

const HelpText = `mf cockpit crusade
terminal tracker for do tasks, align outcomes, and daily boxes

global actions:
  mf cockpit crusade help
    show this help
  mf cockpit crusade version
    print the installed version
  mf cockpit crusade upgrade
    upgrade to the latest release
  mf cockpit crusade config
    open $XDG_CONFIG_HOME/crusade/config.json, or ~/.config/crusade/config.json

open a mode:
  mf cockpit crusade open
    show the radial menu. The last mode starts selected.
    The order is do, cal, box, nlp, align.
    Leaving a mode returns to the menu. Esc on the menu quits. Enter or ctrl+m opens the selected mode.
  mf cockpit crusade -m do
    open the do list in vim
  mf cockpit crusade -m align
  mf cockpit crusade -m box
  mf cockpit crusade -m cal
  mf cockpit crusade -m nlp

  The do list lives in the crusade database: headings (# lines), blank lines, and items (- lines).
  Each open writes it to $XDG_CONFIG_HOME/crusade/do, or ~/.config/crusade/do, for vim, and saves what vim leaves there.
  In the TUI, tab cycles align, box, cal, and nlp. ? toggles a shortcuts modal.
  Align is a list. Cal blocks time on an hour grid and has no -c, -r, -u, or -d. The week is an hour sheet sized to the screen. The focus box shows the block under the cursor. o opens its meeting link in the browser. From the Super+C window, that also closes crusade. j and k move one hour at a time. A block starts and ends on the hour. A meeting already off the hour keeps that time when its clock is left unchanged. v selects a span. n and e open a form for the title, the start, the end, an optional meeting url, and the repeat. days repeats on chosen weekdays. On a repeat, the form applies to this event, this and following, or all events. A meeting url applies to every occurrence. d uses o, f, and a the same way.

  explain the x/y/z fields
  # mf cockpit crusade explain fields
  mf cockpit crusade explain fields

records, one mode and one operation:
  -m do|align|box
  -c create   -r read   -u update   -d delete

  do rows are the lines of the do list. -c adds an item at the end. -r lists every row with its id.
  # mf cockpit crusade -m do -c <outcome>
  mf cockpit crusade -m do -c "mail the letter"
  # mf cockpit crusade -m do -r [limit <count>]
  mf cockpit crusade -m do -r limit 10
  # mf cockpit crusade -m do -u <id> <text>
  mf cockpit crusade -m do -u 3 "mail the letter"
  # mf cockpit crusade -m do -d <id>
  mf cockpit crusade -m do -d 3

  align rows store x, y, and z. x is a day, YYYY-MM-DD. Bare -c and -u open that record as YAML. Read lists upcoming rows.
  # mf cockpit crusade -m align -c [x <YYYY-MM-DD> y <outcome> z <impact>]
  mf cockpit crusade -m align -c
  mf cockpit crusade -m align -c x 2026-01-26 y "ship the patch" z "reduce drift"
  # mf cockpit crusade -m align -r [limit <count>]
  mf cockpit crusade -m align -r limit 10
  # mf cockpit crusade -m align -u <id> [x <YYYY-MM-DD>] [y <value>] [z <value>]
  mf cockpit crusade -m align -u 3
  mf cockpit crusade -m align -u 3 y "updated outcome"
  # mf cockpit crusade -m align -d <id>
  mf cockpit crusade -m align -d 3

  boxes are the daily checklist in the same database
  # mf cockpit crusade -m box -r
  mf cockpit crusade -m box -r
  # mf cockpit crusade -m box -c
  # mf cockpit crusade -m box -u
  mf cockpit crusade -m box -c
  mf cockpit crusade -m box -u

  nlp is the practice list. Sessions stay in the sql database nlp.
  # mf cockpit crusade -m nlp
  mf cockpit crusade -m nlp

  when is YYYY-MM-DD or YYYY-MM-DD HH:MM[:SS]. A date alone is 23:59:59.
  Omit when on do create to use today.
`

const Usage = "Run: mf cockpit crusade help"
