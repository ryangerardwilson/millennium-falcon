package cli

const Usage = "Use: mf r3x | mf r3x serve | mf r3x play <track> | mf r3x open <music_dir> | mf r3x config | mf r3x end | mf r3x reload"

const HelpText = `mf r3x
DJ music player and Nebula S3 music sync (formerly musica)

global actions:
  mf r3x help
    show this help
  mf r3x version
    print the installed version
  mf r3x end
    stop playback, end the running r3x session, and wait until it lets go;
    the next mf r3x serve opens the cassette it had loaded, paused
  mf r3x reload
    replace the running session with this binary and continue playback where it was

features:
  show your saved library in the Super+T Musica tab
  # open
  mf r3x

  run the player for that center with no terminal; the launcher starts it
  # serve
  mf r3x serve

  play a specific track immediately in the terminal player
  # play <track>
  mf r3x play ~/Music/song.mp3

  use a directory for one run of the terminal player without changing saved config
  # open <music_dir>
  mf r3x open ~/Music

  open the user config in your editor
  # config
  mf r3x config
`
