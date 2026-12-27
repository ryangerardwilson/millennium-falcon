package harness

import (
	"os"
	"path/filepath"
	"strings"
)

// sessionHookJSON is the PreToolUse hook a harness worktree carries. Grok,
// Claude, and Codex load it from the worktree, so a session started with
// c3po runs k2so ast hook and a session started any other way does not.
const sessionHookJSON = `{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "mf r2d2 ast hook",
            "timeout": 15
          }
        ]
      }
    ]
  }
}
`

const agySessionHookJSON = `{
  "c3po-ast": {
    "PreToolUse": [
      {
        "matcher": "edit_file|write_file|read_file|run_command",
        "hooks": [
          {
            "type": "command",
            "command": "mf r2d2 ast hook",
            "timeout": 15
          }
        ]
      }
    ]
  }
}
`

// sessionHookFiles are the worktree paths the four agents read, and the
// exclude lines that keep git add from committing them.
var sessionHookFiles = []string{
	".claude/settings.local.json",
	".grok/hooks/c3po-ast.json",
	".codex/hooks.json",
	".agents/hooks.json",
}

// writeSessionHook puts the ast hook in the Session's worktree and excludes
// those paths from that worktree's git. An existing file is left alone.
func writeSessionHook(worktree string) error {
	for _, rel := range sessionHookFiles {
		path := filepath.Join(worktree, filepath.FromSlash(rel))
		if _, err := os.Stat(path); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		body := sessionHookJSON
		if rel == ".agents/hooks.json" {
			body = agySessionHookJSON
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			return err
		}
	}
	return excludeSessionHooks(worktree)
}

func excludeSessionHooks(worktree string) error {
	exclude, err := git(worktree, "rev-parse", "--path-format=absolute", "--git-path", "info/exclude")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		return err
	}
	body, err := os.ReadFile(exclude)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	text := string(body)
	var add []string
	for _, rel := range sessionHookFiles {
		if !strings.Contains(text, rel) {
			add = append(add, rel)
		}
	}
	if len(add) == 0 {
		return nil
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	text += "# k2so harness ast hook, this worktree only\n" + strings.Join(add, "\n") + "\n"
	return os.WriteFile(exclude, []byte(text), 0o644)
}

// recordSessionHook stores the hash of each hook file so closing the
// Session does not call the harness's own files a bypass.
func recordSessionHook(s *Session) error {
	hashes := map[string]string{}
	for _, rel := range sessionHookFiles {
		hashes[rel] = fileHash(filepath.Join(s.Worktree, filepath.FromSlash(rel)))
	}
	return recordFiles(s.ID, hashes)
}
