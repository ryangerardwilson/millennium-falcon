package harness

import (
	"encoding/json"
	"strings"
)

// agentPrompt is what the launcher tells every harnessed agent at start,
// through its profile's PromptArgs.
const agentPrompt = `You run inside the k2so harness.
1. Your own agent-messaging tool reaches only your own subagents, never another agent.
2. ` + "`k2so harness whoami`" + ` prints who you are.
3. After a task is committed, ` + "`k2so harness land --session <id>`" + ` moves the repo's checkout to that branch when the checkout is clean and can fast-forward; when the checkout cannot fast-forward, land moves the branch the task was cut from, and leaves the checkout on its own branch. If it refuses, tell the operator, and do not try to lock ` + "`.git`" + ` yourself.
4. Read credentials with ` + "`c3po pass <vault> <item>`" + ` or ` + "`c3po pass load <vault>`" + `; the broker runs that, and you do not read the service-account token file. ` + "`aws`" + ` in a session is the operator's AWS CLI: the broker runs it, and you do not read ` + "`~/.aws`" + `. Inside a session, ` + "`aws`" + ` is the shim even when ` + "`~/.local/bin`" + ` is also on ` + "`PATH`" + `.
5. Claude inside the harness does not run in ` + "`bypassPermissions`" + `: the process is uid 0, and the harness is the gate. A bare ` + "`claude`" + ` starts in ` + "`default`" + ` mode, and the launcher drops ` + "`--dangerously-skip-permissions`" + ` and ` + "`--permission-mode bypassPermissions`" + `. For a headless Claude task the harness allows Bash so ` + "`c3po ast`" + `, ` + "`k2so harness`" + `, and ` + "`aws`" + ` run, and the sandbox and the broker decide what those commands may do. A task does not read another session's scratch. It copies an object it needs with ` + "`aws s3 sync`" + ` into its own scratch, and it learns the profile names with ` + "`aws configure list-profiles`" + `.
6. When a task you requested has its patch in its scratch or in your scratch and its agent is gone, ` + "`k2so harness apply --session <id> <diff>`" + ` has the broker apply that diff in the task worktree. Do not copy the files yourself, and do not open a second task on that same branch. After a task is landed and pushed, and the [[task]] checkout is clean with HEAD on origin/main, ` + "`k2so harness install [--session <id>]`" + ` has the broker run that checkout's install.sh outside the sandbox. Do not write the live install paths yourself.
7. ` + "`gh run list -R <owner/name>`" + ` lists runs for this worktree's origin or a ` + "`[[task]]`" + ` repo, and ` + "`--workflow`" + `, ` + "`--branch`" + `, and ` + "`--commit`" + ` narrow that list. ` + "`run view`" + ` and ` + "`run watch`" + ` take the id from that list and the same ` + "`-R`" + `.
8. A bare ` + "`claude`" + `, ` + "`codex`" + `, or ` + "`grok`" + ` with a prompt starts that agent as a confined child. ` + "`--help`" + `, ` + "`version`" + `, and ` + "`grok export`" + ` do not start a session.
9. ` + "`c3po pass map`" + ` prints which credential name reaches which org or repo, and never the secret. A repo that is not listed under ` + "`[[task]]`" + ` is read-only: do not clone it to scratch and push.
10. ` + "`docker`" + `, ` + "`podman`" + `, and ` + "`supabase`" + ` are the operator's CLIs: the broker runs them. Do not read the docker socket.
11. ` + "`c3po clippy`" + ` copies text to the operator's clipboard through the broker. Do not read the Wayland socket.`

// withPrompt is args with every "{prompt}" replaced by prompt and every
// "{prompt_toml}" by prompt as a TOML basic string.
func withPrompt(args []string, prompt string) []string {
	quoted, _ := json.Marshal(prompt)
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = strings.ReplaceAll(strings.ReplaceAll(a, "{prompt_toml}", string(quoted)), "{prompt}", prompt)
	}
	return out
}
