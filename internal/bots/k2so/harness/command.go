// Package harness is the harness runtime: the launcher that is the only way
// an agent starts (k2so claude, k2so codex, k2so grok), the broker outside
// the sandbox that is the only writer of a Session's worktree, Sessions and
// their children, Leases, and the records the broker writes to c3po's
// sqlite.
package harness

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/harness/internal/landlock"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/harness/internal/seal"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/brokerwire"
)

// NewBroker is the broker for this machine: the running k2so binary, the
// harness config, sessions under $XDG_STATE_HOME/k2so/harness, and sockets
// under $XDG_RUNTIME_DIR/k2so/harness.
func NewBroker() (*Broker, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	host := HostFromEnv()
	cfg, err := LoadConfig(ConfigPath(host.Home))
	if err != nil {
		return nil, err
	}
	state := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(state) {
		state = filepath.Join(host.Home, ".local", "state")
	}
	run := host.RuntimeDir
	if run == "" {
		run = filepath.Join(os.TempDir(), fmt.Sprintf("k2so-%d", host.UID))
	}
	return &Broker{Self: self, Host: host, Config: cfg, configFromDisk: true, Env: os.Environ(),
		Root:    filepath.Join(state, "k2so", "harness"),
		Sockets: filepath.Join(run, "k2so", "harness"),
	}, nil
}

// Agent is the command for k2so claude, codex, or grok.
func Agent(name string) func([]string, io.Writer, io.Writer) int {
	return func(args []string, stdout, stderr io.Writer) int {
		b, err := NewBroker()
		if err != nil {
			fmt.Fprintln(stderr, "c3po:", err)
			return 1
		}
		dir, err := os.Getwd()
		if err != nil {
			fmt.Fprintln(stderr, "c3po:", err)
			return 1
		}
		l := Launcher{Broker: b, Dir: dir, Stdin: os.Stdin, Stdout: stdout, Stderr: stderr}
		return l.Start(name, args)
	}
}

const helpText = `k2so harness
the launcher's broker, from inside a Session, and its setup outside

  k2so harness shims <dir>
    write the claude, codex, and grok shims into dir; with dir first on
    PATH the bare names run k2so claude, k2so codex, and k2so grok
  k2so harness dispatchers [<dir>]
    write Omarchy's account dispatchers for each installed claude, codex,
    and grok into dir, ~/.local/state/omarchy/agent-accounts/bin by
    default, which leads the operator's PATH: each sets CLAUDE_CONFIG_DIR,
    CODEX_HOME, or GROK_HOME from omarchy-agent-account-home when it is
    unset, as Omarchy's own does, and then runs k2so claude, codex, or
    grok, so a bare name starts the harness launcher. install.sh runs it.
    omarchy-agent-account-dispatch writes Omarchy's back, and the next
    install writes these again (outside every Session)
  k2so harness spawn <agent> [--writable <path>]... [--lease <kind>:<name>]... [-- args...]
    ask the broker for a child Session (inside a Session)
  k2so harness task --repo <path> [--base <rev>] [--read-only] <agent> [-- args...]
    ask the broker to open a Session on another repo listed under [[task]]
    in the harness config, cut from --base or that repo's HEAD, and run
    agent there; a writable task holds that repo's writer lease (inside a
    Session)
  k2so harness merge <child-session>
    merge a closed child's branch into this Session's worktree and run the
    checks on the merged result; a failed check reverses it (inside a Session)
  k2so harness commit [-m <message>] [--session <id>]
    stage and commit one Session's worktree, unsigned and with hooks off,
    with the message "Session <id>" or -m; a clean worktree is nothing to
    commit. The target is this Session, or with --session this Session or a
    writable task it requested, open or ended; outside a Session --session
    is required and c3po runs the same checks and git itself. It takes no
    path, repo, or branch, and does not merge, rebase, fetch, or push: the
    branch stays c3po/<id> for the operator to merge. The Step is on the
    target, and its lever is reversible: nothing checked the content, and
    it sits on the target's branch
  k2so harness land --session <id>
    fast-forward the checkout listed under [[task]] for a task this Session
    requested to that task's branch, with git merge --ff-only and hooks
    off, and print the checkout and the commit it moved to. It refuses,
    writing nothing, a task this Session did not request, a checkout that
    is the task's worktree, is detached, has uncommitted or untracked
    files, or cannot fast-forward, unless the task was cut from a branch
    with --base: then it fast-forwards that branch with git update-ref,
    leaves the checkout's HEAD where it is, and fast-forward pushes the
    branch to its upstream, leaving the remote alone when that is not a
    fast-forward. It refuses a base branch that is missing, checked out,
    or not an ancestor of the task's branch. It does not rebase or force,
    and the task branch stays. The sandbox still cannot write that
    checkout's .git (inside a Session)
  k2so harness install [--session <id>]
    install the [[task]] checkout of this Session, or of a writable task
    this Session requested, after land. The checkout must be clean and
    HEAD must be origin/main. The broker runs that checkout's
    install.sh from <checkout> outside the sandbox as the operator, with
    systemd activation and the login theme skipped, and prints the
    installed version. The sandbox still cannot write ~/.local/bin,
    ~/.tesseract, or ~/.config/quickshell (inside a Session)
  k2so harness apply --session <id> <diff>
    apply a diff, or a c3po ast apply manifest, from the scratch of a task
    this Session requested or from this Session's own scratch: the broker
    runs k2so ast apply on it in that task's worktree and nowhere else,
    for a task whose agent is gone. It refuses, writing nothing, a task
    this Session did not request, a read-only task, a repo whose writer
    lease a Session holds, a diff that is not a regular file in either
    scratch, and a diff that names a path outside the task's worktree or
    its .git. It holds the writer lease only for the apply and does not
    commit, push, or land. The sandbox still cannot write that worktree
    (inside a Session)
  k2so harness fetch [--session <id>] <remote> <branch>
  k2so harness rebase [--session <id>] <upstream>
  k2so harness push [--session <id>] <remote> <branch>
    publish one Session's branch. The target is this Session, or with
    --session this Session or a writable task it requested, open or ended;
    outside a Session --session is required and c3po runs the same checks
    and git itself. git runs only in the target's worktree, on its own
    branch, with no extra arguments. fetch updates only
    refs/remotes/<remote>/<branch>. rebase runs with hooks off, refuses
    while a rebase is in progress, and prints "already on <upstream>" when
    there is nothing to replay. push sends HEAD to refs/heads/<branch>
    without a force or the pre-push hook and refuses a non-fast-forward.
    A remote is a name from git remote, never a URL
  k2so harness lease <port_range|database|tunnel|job> <name> [--port <port>]
  k2so harness release <kind> <name>
    take or give back a Lease (inside a Session)
  k2so harness tesseract <args...>
    what the tesseract shim in a Session runs. list desktop goes to the
    broker, which runs it outside the sandbox and only prints. set,
    register, unregister, and apply, snapshot, or restore desktop
    ([tesseract] stage in the harness config) go to the broker, which does
    not run them: it stages the argv, replacing any earlier stage, in the
    Session's deploy directory, prints its sha256, and live Hypr stays
    unchanged. apply theme takes no directory: the broker copies this
    Session's worktree theme/ into the deploy directory, writes a diff
    against ~/.config/omarchy/themes/tesseract, keeps a copy of it and of
    ~/.local/state/omarchy/current/theme, and runs tesseract apply theme
    <that copy> outside the sandbox at once, with no operator apply; a
    failed apply puts the previous theme back. Any other command runs
    tesseract here
  k2so harness tesseract apply --session <id> --expect-hash <sha256>
    the operator, outside every Session, runs the desktop command that
    Session staged, with the operator's environment in the home directory,
    after keeping a copy of ~/.config/hypr in the deploy directory. The
    hash is the one the stage printed: when the staged argv's sha256
    differs, nothing runs and the current hash is printed. It prints the
    command before running it; a failed run stays staged
  k2so harness gh <args...>
    what the gh shim in a Session runs: the broker runs the real gh outside
    the sandbox, in this Session's worktree, with the operator's keyring,
    and composes every flag itself. The agent passes only these shapes:
    run list [--limit N], run view <run-id>, run watch <run-id>, pr list
    [--limit N], pr view, pr checks, or pr diff [<number>], pr status, and
    pr merge <number>. -R/--repo <owner/name> may follow run list, pr list,
    or a shape with a number, and only names the origin of this Session's
    worktree or of a repo under [[task]]; the broker passes the origin as
    git spells it. run list alone may also take --workflow <name>, --branch
    <name>, and --commit <sha>, which the broker passes after --repo.
    pr view and run view print the broker's fixed --json fields, and run
    watch runs with --exit-status, so its exit code is the run's
    conclusion; each read is verified. pr merge reads the pull request
    and merges it only when it is open, not a draft, matches a
    [[task.promote]] rule of that repo, which names the method, is CLEAN,
    and every check of at least one succeeded, was neutral, or was
    skipped: it runs gh pr merge --repo <slug> --<method>
    --match-head-commit <head>, re-reads it as MERGED, and the Step is
    verified. A pull request no rule matches is refused. When the checks
    are not green it stages that exact argv in the deploy directory and
    prints its sha256 and the apply line. pr create --title <text> --body
    <text> or pr create --fill, each with optional --draft and --base
    <branch>, runs only while the worktree's HEAD is this Session's branch
    and is reversible. A title or body may hold any punctuation but no
    newline. gh api <endpoint>, with at most one -X GET or --method GET,
    runs as gh api --method GET <endpoint>; the endpoint is one argument
    and may hold ?, &, and =, and another method, a field, --input, --jq,
    and a second endpoint are refused. Any other command or flag (--json,
    --jq, --template, a merge method, --admin, --auto, --delete-branch,
    --body, --head, --web among them), a shell metacharacter, or a request
    from outside the worktree, scratch, and build directory is refused.
    Outside a Session this execs the real gh
  k2so harness gh apply --session <id> --expect-hash <sha256>
    the operator, outside every Session, runs the merge that Session
    staged, with the operator's environment. The hash is the one the stage
    printed: when the staged argv's sha256 differs, nothing runs. A merge
    that re-reads as MERGED consumes the stage; a failed one stays staged
  k2so harness nebula <args...>
    what the nebula shim in a Session runs, and so what c3po pass reaches
    there. nebula crypt goes to the broker, which runs nebula crypt outside
    the sandbox with the operator's environment, where it reads the
    1Password service account token, and returns its stdout and exit
    status; the token stays outside the Session. Any vault and item the
    account can read: <vault> <item>, load <vault>, <vault> -l, <vault>
    --show <item>, get, list, describe, vaults, and items. create, put,
    delete, copy, --create, --edit, --delete, and --template are refused,
    and the operator runs them outside. A read is verified, and the Step
    holds the command, never the secret. Any other nebula subcommand, and
    nebula crypt outside a Session, execs the real nebula
  k2so harness aws <args...>
    what the aws shim in a Session runs. Inside a Session the broker runs
    the operator's aws outside the sandbox with the operator's environment
    and home, as their terminal would, so it reads the operator's ~/.aws
    profiles, and returns its output and exit status; ~/.aws stays hidden
    from the Session. The broker does not judge the command: every
    subcommand, flag, and path runs, and the Step is reversible. Outside a
    Session this execs the real aws
  k2so harness agy <args...>
    what the agy shim in a Session runs. Inside a Session the broker runs
    the operator's agy outside the sandbox with the operator's environment,
    home, and keyring, so Antigravity can load the login the operator
    already created, and returns its output and exit status. The session
    bus stays hidden from the Session. The broker does not judge the
    arguments. The run is in the request directory when that directory is
    the Session's worktree, scratch, or build directory, and in the
    worktree otherwise, for at most two hours. A headless claude start
    from inside a Session runs the same way. Outside a Session this execs
    the real agy
  k2so harness docker|podman|supabase <args...>
    what the docker, podman, and supabase shims in a Session run. Inside a
    Session the broker runs the operator's program outside the sandbox
    with the operator's environment, home, and groups, so the daemon
    socket and the container store are the operator's, in the request's
    directory when it is in the Session's worktree, scratch, or build
    directory, for at most 30 minutes. It does not judge the command, and
    the Step is reversible. The docker socket stays hidden from the
    Session and is not proxied. A missing program is exit 127. Outside a
    Session this execs the real program
  k2so harness launcher
    ask the broker to stage this Session's worktree file
    .config/hypr/launch-chromium-devtools.sh, or [launcher] path in the
    harness config, for the same path under the home: the bytes, a diff,
    and a backup of the live file go in the Session's deploy directory, the
    live file is unchanged, and the staged bytes' sha256 is printed (inside
    a Session)
  k2so harness launcher apply --session <id> --expect-hash <sha256>
    the operator, outside every Session, writes the bytes that Session
    staged onto the live launcher script, mode 0755, after keeping a backup,
    and prints the live path. The hash is the one the stage printed: when
    the staged bytes' sha256 differs, nothing is written and the current
    hash is printed
  k2so harness peer open [--super] | peer close <id> | peer list | peer status [--json]
    tesseract opens a peer for each pane of a managed session and stamps
    its id on the pane; super for a pane of the super session. The operator
    or tesseract runs these outside every Session. k2so claude, codex, and
    grok ask tesseract resolve session $TMUX_PANE where they run, and
    tesseract resolve pane $TMUX_PANE which peer they run as, and
    record it on the Session, and a Session with none asks again on whoami.
    A Session the store already names a peer for keeps it, and a Session
    never counts as the other open Session of its own peer; a peer has one
    open Session. The broker reads a Session's peer from the store every
    time. peer status prints each open peer's Session, for tesseract's
    peer view
  k2so harness stale [--json]
    list the open Sessions that started with another harness than this
    c3po, with their peers; each Session records the version that opened
    it and keeps that harness until the operator restarts it
  k2so harness whoami
    print who this agent is: the Session id, its peer id and live address
    ("session <id>, peer <peer> at r2d2 1"), or why it has no peer and who
    fixes that. The launcher prints the same line when the Session starts
    (inside a Session)
  k2so fork <session> <position>
    the operator, from a shell pane outside every Session, starts in this
    pane the agent of that peer's open Session, going on with its
    conversation under a new id in a new Session and worktree; tesseract
    fork runs it (c3po help -f fork)
  k2so harness gaps
    print what this kernel's Landlock cannot enforce. When it names
    anything, k2so claude, codex, and grok refuse to start unless the
    operator passes --allow-kernel-gaps

each executed Step names its lever: verified when the broker checked the
outcome (a merge whose checks passed on the merged result, a gh pr merge
re-read as MERGED) or ran a fixed read-only command (a gh read or run
watch, tesseract list desktop, a nebula crypt read); reversible for a
content-bearing change it did not judge (a commit on the Session's branch,
an aws command,
a stage, an apply that kept a backup, gh pr create, a merge reversed after
a failed check). After a launcher, tesseract, or gh stage the broker copies
the apply line it printed to the operator's clipboard with wl-copy and the
operator's WAYLAND_DISPLAY; a failed copy does not fail the stage
`

// Run is k2so harness.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(stdout, helpText)
		return 0
	}
	switch args[0] {
	case "shims":
		return shimsCommand(args[1:], stdout, stderr)
	case "dispatchers":
		return dispatchersCommand(args[1:], stdout, stderr)
	case "gaps":
		fmt.Fprintf(stdout, "landlock abi %d\n", landlock.ABI())
		for _, gap := range landlock.Gaps() {
			fmt.Fprintln(stdout, gap)
		}
		return 0
	case "spawn", "task", "merge", "land", "install", "lease", "release", "whoami":
		return toBroker(args[0], args[1:], stdout, stderr)
	case "apply":
		return toBroker(taskApplyOp, args[1:], stdout, stderr)
	case "commit":
		if brokerwire.Socket() != "" {
			return toBroker(args[0], args[1:], stdout, stderr)
		}
		return commitCommand(args[1:], stdout, stderr)
	case "fetch", "rebase", "push":
		if brokerwire.Socket() != "" {
			return toBroker(args[0], args[1:], stdout, stderr)
		}
		return publishCommand(args[0], args[1:], stdout, stderr)
	case "tesseract":
		return tesseractCommand(args[1:], stdout, stderr)
	case "peer":
		return peerCommand(args[1:], stdout, stderr)
	case "stale":
		return staleCommand(args[1:], stdout, stderr)
	case "gh":
		return ghCommand(args[1:], stdout, stderr)
	case "nebula":
		return nebulaCommand(args[1:], stdout, stderr)
	case "aws":
		return awsCommand(args[1:], stdout, stderr)
	case "docker", "podman", "supabase":
		return containerCommand(args[0], args[1:], stdout, stderr)
	case "agy":
		return agentCLICommand("agy", args[1:], stdout, stderr)
	case "launcher":
		return launcherCommand(args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, "k2so harness: unknown command %q\n", args[0])
	fmt.Fprint(stderr, helpText)
	return 2
}

// toBroker sends a request to this Session's broker. Outside a Session
// there is none.
func toBroker(op string, args []string, stdout, stderr io.Writer) int {
	return toBrokerWith(op, args, nil, stdout, stderr)
}

// toBrokerWith is toBroker with bytes for the request's stdin.
func toBrokerWith(op string, args []string, stdin []byte, stdout, stderr io.Writer) int {
	sock := brokerwire.PeerSocket()
	if sock == "" {
		fmt.Fprintf(stderr, "k2so harness %s: not inside a harness Session; it must be run inside one\n", op)
		return 1
	}
	dir, _ := os.Getwd()
	code, err := brokerwire.Call(sock, brokerwire.Request{Op: op, Args: args, Dir: dir, Stdin: stdin}, stdout, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "c3po:", err)
	}
	return code
}

// ConfineMain is c3po __confine [--allow-kernel-gaps] <policy> --
// <program> [args...]. It seals the policy's locked paths read-only in a
// private mount namespace, drops every capability, confines this process
// with Landlock, and executes program in its place, so the program and
// everything it starts stay confined. It must be started with
// seal.Namespace. It refuses to run the program unconfined or unsealed, and
// refuses a kernel whose Landlock has gaps unless --allow-kernel-gaps is
// given.
func ConfineMain(args []string, stderr io.Writer) int {
	allow := len(args) > 0 && args[0] == allowKernelGaps
	if allow {
		args = args[1:]
	}
	if len(args) < 3 || args[1] != "--" {
		fmt.Fprintln(stderr, "usage: c3po __confine [--allow-kernel-gaps] <policy-json> -- <program> [args...]")
		return 2
	}
	var p landlock.Policy
	if err := json.Unmarshal([]byte(args[0]), &p); err != nil {
		fmt.Fprintln(stderr, "c3po: sandbox policy:", err)
		return 2
	}
	bin, err := exec.LookPath(args[2])
	if err != nil {
		fmt.Fprintln(stderr, "c3po:", err)
		return 127
	}
	runtime.LockOSThread()
	gaps := landlock.Gaps()
	for _, gap := range gaps {
		fmt.Fprintln(stderr, "c3po: sandbox:", gap)
	}
	if refuseForGaps(gaps, allow) {
		fmt.Fprintf(stderr, "c3po: sandbox: this kernel cannot enforce the policy; refusing without %s\n", allowKernelGaps)
		return 1
	}
	if err := seal.Lock(p.Locked); err != nil {
		fmt.Fprintln(stderr, "c3po: sandbox:", err)
		return 1
	}
	if err := seal.DropCapabilities(); err != nil {
		fmt.Fprintln(stderr, "c3po: sandbox:", err)
		return 1
	}
	if err := landlock.Restrict(p); err != nil {
		fmt.Fprintln(stderr, "c3po: sandbox:", err)
		return 1
	}
	err = syscall.Exec(bin, args[2:], os.Environ())
	fmt.Fprintln(stderr, "c3po: exec:", err)
	return 127
}
