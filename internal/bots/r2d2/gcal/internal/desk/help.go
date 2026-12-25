package desk

// Help is the full gcal help text. mf r2d2 help -f gcal prints the same.
const Help = `mf r2d2 gcal

global actions:
  mf r2d2 gcal help
    show this help
  mf r2d2 gcal version
    print the installed mf r2d2 version

features:
  edit Google Calendar presets and defaults
  # config
  mf r2d2 gcal config

  list configured accounts and run a redacted setup check for agents
  # accounts list | setup check
  mf r2d2 gcal accounts list
  mf r2d2 gcal setup check

  authorize a Google account and save or refresh its preset
  # auth <client_secret_path>
  mf r2d2 gcal auth ~/Documents/credentials/client_secret.json

  list upcoming non-recurring events
  # <preset> list limit <n> [output json]
  mf r2d2 gcal 1 list limit 5
  mf r2d2 gcal 1 list limit 5 output json

  create a calendar event with invitees and a Google Meet link
  # <preset> create event <title> from <start> to <end> invite <csv>
  mf r2d2 gcal 1 preview create event "Interview" from "2026-03-10 14:00:00" to "2026-03-10 15:00:00" invite a@example.com,b@example.com
  mf r2d2 gcal 1 create event "Interview" from "2026-03-10 14:00:00" to "2026-03-10 15:00:00" invite a@example.com,b@example.com

  delete, reschedule, or export an event transcript artifact
  # <preset> delete event <id> | reschedule event <id> from <start> to <end> | export event <id>
  mf r2d2 gcal 1 delete event abc123
  mf r2d2 gcal 1 preview reschedule event abc123 from "2026-03-11 10:00:00" to "2026-03-11 11:00:00"
  mf r2d2 gcal 1 reschedule event abc123 from "2026-03-11 10:00:00" to "2026-03-11 11:00:00"
  mf r2d2 gcal 1 export event abc123

agent-safe workflow:
  list accounts first, list events before mutating an unknown event id, preview
  create or reschedule before writing, and use output json when another agent
  will parse rows

paths:
  config  $XDG_CONFIG_HOME/c3po/gcal/config.json (default ~/.config/c3po/gcal/config.json)
  tokens  sqlx database c3po, app gcal, kind token
  times   YYYY-MM-DD HH:MM:SS in defaults.timezone

exit: 0 ok, 1 unexpected failure, 2 usage, config, or Google API error
`
