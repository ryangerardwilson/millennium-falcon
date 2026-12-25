package desk

// Help is the full help for mf r2d2 gmail.
const Help = `mf r2d2 gmail is the Gmail desk.

global actions:
  mf r2d2 gmail help
    show this help
  mf r2d2 gmail version
    print the installed version
  mf r2d2 gmail upgrade
    upgrade mf instead of this command

features:
  authorize a Google account and save or refresh its preset
  # auth <client_secret_path>
  mf r2d2 gmail auth ~/Documents/credentials/client_secret.json

  edit account config, including signature_file paths used for automatic send/reply signatures
  # config
  mf r2d2 gmail config

  list configured accounts and run a redacted setup check for agents
  # accounts list | setup check
  mf r2d2 gmail accounts list
  mf r2d2 gmail setup check

  send a new email, with optional editor mode, cc, bcc, and attachments
  # <preset> send to <email|alias> subject <subject> body <body> [cc <emails>] [bcc <emails>] [attach <path> ...]
  mf r2d2 gmail 1 send in editor
  mf r2d2 gmail 1 send to person@example.com subject "Hello" body "Body"
  mf r2d2 gmail 1 send to boss subject "Notes" body "Draft is attached" attach ~/notes.txt
  mf r2d2 gmail 1 preview send to boss subject "Notes" body "Draft is attached" attach ~/notes.txt

  save a Gmail draft and do not send it
  # <preset> draft to <email|alias> subject <subject> body <body> [cc <emails>] [bcc <emails>] [attach <path> ...]
  mf r2d2 gmail 1 draft to person@example.com subject "Hello" body "Body"
  mf r2d2 gmail 1 preview draft to boss subject "Notes" body "Body"

  list and search messages using explicit filters
  # <preset> list [unread|read|sent|starred|external] [from <sender>] [containing <text>] [since <window>] [limit <count>] [with attachments] [open] [output json]
  mf r2d2 gmail 1 list unread from geeta since 2w limit 10
  mf r2d2 gmail 1 list sent containing proposal since 14d limit 10
  mf r2d2 gmail 1 list with attachments from geeta limit 10
  mf r2d2 gmail 1 list unread from geeta limit 10 output json

  open messages and reply to messages or threads
  # <preset> inspect message <id> | inspect thread <id> | open message <id> | open thread <id>
  mf r2d2 gmail 1 inspect message 19caef2cd6494116
  mf r2d2 gmail 1 open message 19caef2cd6494116
  # <preset> reply to <message_id> [all] [in editor|body <body>]
  mf r2d2 gmail 1 preview reply to 19caef2cd6494116 body "Thanks for the update."
  mf r2d2 gmail 1 reply to 19caef2cd6494116 body "Thanks for the update."
  mf r2d2 gmail 1 reply to thread 19ca756c06a7ebcd all body "Thanks everyone."

  trash one message, preset unread, or unread across all presets
  # delete unread | <preset> delete message <id> | <preset> delete unread
  mf r2d2 gmail delete unread
  mf r2d2 gmail 1 delete message 19caef2cd6494116
  mf r2d2 gmail 1 delete unread

  clean spam, inspect spam candidates, and control the hourly timer
  # spam clean | timer install|disable|status | <preset> spam inspect|clean|add|allow
  mf r2d2 gmail spam clean
  mf r2d2 gmail timer install
  mf r2d2 gmail 1 spam inspect
  mf r2d2 gmail 1 spam add unread
  mf r2d2 gmail 1 spam allow trusted@example.com

  delete configured spam, and list frequent unread senders
  # tidy | tidy audit
  mf r2d2 gmail tidy
  mf r2d2 gmail tidy audit

  manage saved contacts for a preset
  # <preset> contacts list|add|delete|edit
  mf r2d2 gmail 1 contacts list
  mf r2d2 gmail 1 contacts add boss boss@example.com
  mf r2d2 gmail 1 contacts edit

agent-safe workflow:
  list accounts first, inspect before open when read-state matters, preview
  before send, reply, or draft, and use output json when another agent will parse rows
`
