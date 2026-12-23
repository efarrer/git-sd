package main

import (
	"fmt"
	"github.com/efarrer/git-sd/internal/timing"
	"os"
)

func main() {
	defer timing.Report(os.Stderr) // GIT_SD_TIMING=1; exits go through exitCleanly, which reports too
	defer ringWatch()              // tell a running watch this command changed something (runs before the report)
	if len(os.Args) < 2 {
		showUsage()
		exitCleanly(0)
	}

	command := os.Args[1]
	switch command {
	case "assign", "move", "fixup", "sync", "merge", "rebase":
		ringBy = command
	}
	switch command {
	case "status", "assign", "sync", "move", "fixup", "merge", "rebase":
		defer showUpdateNotice(true) // after the command's own output; runs before ringWatch and the timing report
	}
	switch command {
	case "status", "assign", "sync", "move", "fixup", "merge", "rebase":
		if reconcilePending() {
			if command != "status" {
				fmt.Printf("Error: %s\n", pendingInProgressMsg)
				exitCleanly(1)
			}
			fmt.Printf("Note: %s.\n", pendingInProgressMsg)
		}
	}
	switch command {
	case "status":
		runStatus(os.Args[2:])
	case "assign":
		runAssign(os.Args[2:])
	case "sync":
		runSync(os.Args[2:])
	case "move":
		runMove(os.Args[2:])
	case "fixup":
		runFixup(os.Args[2:])
	case "merge":
		runMerge(os.Args[2:])
	case "rebase":
		runRebase(os.Args[2:])
	case "watch":
		runWatch(os.Args[2:])
	case "notify-test":
		runNotifyTest(os.Args[2:])
	case "__update-check": // hidden: started in the background by showUpdateNotice
		runUpdateCheck()
	case "--update":
		runUpdate(os.Args[2:])
	case "--version", "version":
		fmt.Println(versionString())
	case "help", "--help":
		fmt.Print(manualText())
	case "-h":
		showUsage()
	case "--agent":
		showAgentUsage()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		showUsage()
		exitCleanly(1)
	}
}

func showUsage() { fmt.Print(usageText()) }

// usageText is the text of `git sd` / `git sd --help`.
func usageText() string {
	return `usage: git sd <command> [<args>]

Stacked diffs on GitHub, for several streams of work at once: commit on your
one local branch, group commits into Stack Sets, and git-sd turns each set
into its own stack of PRs. 'git sd help' prints the full manual.

Commands:
  status      List commits and their Stack Set/PR status
                Options: --legend, --no-legend
  assign      Assign commits to a Stack Set
  move        Reorder commits, promote/demote/reparent sub-commits
  fixup       Attach HEAD as the next sub-commit of a PR (PR feedback)
  sync        Synchronize GitHub PR state with local branch
  merge       Safely merge approved PRs in a stack
                Options: --all, --upto <index> (merge only the bottom prefix up
                to that status index; a prefix, never a cherry-picked middle PR)
  rebase      Drop landed PRs' commits and rebase onto the updated base
              branch (local only; backed up, auto-rolls back on conflict)
                Options: --rollback [<n>] (restore backup n, 1 = newest),
                --list (show backups)
  watch       Watch the PRs' GitHub state and notify when it changes (runs
              until you stop it with Ctrl-C; read-only)
  notify-test Send a sample notification through sd.watch.notify-command and
              show the GIT_SD_* variables it receives
                Options: --from <state>, --to <state> (the change to simulate,
                default Review to Approved), --offline, --list (event kinds)

Options:
  help        Show the full manual (git-sd --help does the same; 'git sd --help'
              is answered by git itself, which looks for a man page)
  -h          Show this short summary
  --agent     Print a detailed, complete command reference for agents
  --update [<version>]
              Install the latest release (or the given one, 0.4.0 or later, e.g. to roll back)
              over this git-sd (macOS/Linux)

Configuration (via git config):
  sd.status.legend [true|false]      Always show the status emoji legend (Default: false)
  sd.status.columns [string]         Comma-separated list of columns for 'git sd status'
                                     (Default: Icon,Status,Index,Stack Set,git-sd-id,Hash,Message,PR)
  sd.status.color [true|false]       Color the Status word (Default: true; terminal only,
                                     off if NO_COLOR is set or TERM=dumb)
  sd.watch.notify-command [string]   Shell command run for each change 'git sd watch' sees
                                     (the GIT_SD_* variables it receives: 'git sd notify-test')
  sd.watch.min-interval [duration]   Fastest 'git sd watch' poll (Default: 5s)
  sd.watch.max-interval [duration]   Slowest poll while nothing changes (Default: 60s)
  sd.base-branch [string]            Upstream branch to target instead of main/master, as
                                     "<remote>/<branch>". The remote must be one of this
                                     repo's configured git remotes (any remote works, not
                                     just "origin"). If unset, defaults to the "origin"
                                     remote's main branch if "origin" exists, else the
                                     repo's sole remote's main branch if there's exactly
                                     one; otherwise git-sd asks you to set this explicitly.
                                     Useful for testing against a branch without main's
                                     approval guards.

Note: 'git sd merge' delegates approval/CI enforcement entirely to GitHub's
native Stacks async-merge API and whatever branch protection is configured
on the repo — git-sd does not check approvals or CI status itself.

Note: Use 'git config' for project config or 'git config --global' for home config.
`
}
