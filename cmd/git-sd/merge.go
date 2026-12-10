package main

import (
	"fmt"
	"github.com/efarrer/git-sd/internal/git"
	"github.com/efarrer/git-sd/internal/github"
	"github.com/efarrer/git-sd/internal/metadata"
	"slices"
	"strconv"
)

// mergeArgs is what `merge` was asked to do.
type mergeArgs struct {
	names []string // the sets named, in order, each once
	all   bool     // --all: every set
	upto  int      // -1 = no limit; otherwise merge only the bottom prefix up to this top-level index
}

// parseMergeArgs validates `merge`'s arguments. Its errors are the message
// after "Error: ".
func parseMergeArgs(args []string) (mergeArgs, error) {
	ma := mergeArgs{upto: -1}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--all":
			ma.all = true
		case "--upto":
			i++
			if i >= len(args) {
				return ma, fmt.Errorf("--upto requires an index (e.g. 'git sd merge <set> --upto 1')")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 0 {
				return ma, fmt.Errorf("invalid --upto index '%s' (must be a non-negative integer)", args[i])
			}
			ma.upto = n
		default:
			if !slices.Contains(ma.names, args[i]) {
				ma.names = append(ma.names, args[i])
			}
		}
	}
	switch {
	case !ma.all && len(ma.names) == 0:
		return ma, fmt.Errorf("must specify a stack set to merge, or use --all")
	case ma.all && ma.upto >= 0:
		return ma, fmt.Errorf("--upto cannot be combined with --all (it limits a single set's prefix)")
	case ma.all && len(ma.names) > 0:
		return ma, fmt.Errorf("--all cannot be combined with set names")
	case ma.upto >= 0 && len(ma.names) > 1:
		return ma, fmt.Errorf("--upto limits a single set; give exactly one set name")
	}
	return ma, nil
}

func runMerge(args []string) {
	ma, err := parseMergeArgs(args)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		exitCleanly(1)
	}

	beginOperation("merge", ma.names) // lets `status` in another terminal show Syncing (none = every set)
	defer endOperation()

	m, err := metadata.Load()
	if err != nil {
		fmt.Printf("Error loading metadata: %v\n", err)
		exitCleanly(1)
	}

	_, _, since, err := git.ResolveBaseBranch()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		exitCleanly(1)
	}

	commits, err := git.GetCommitsInRange(since)
	if err != nil {
		fmt.Printf("Error getting commits: %v\n", err)
		exitCleanly(1)
	}

	// merge is GitHub-only: it never touches the local branch or working
	// tree. 'git sd rebase' drops the merged commits afterwards, verifying
	// first that their content actually landed.
	//
	// Step 1, plan (read-only): find every set's target PR. Merging
	// cannot be undone, so for named sets one bad set stops everything before
	// the first merge is submitted; --all skips a bad set and carries on.
	type job struct {
		set string
		pr  int
	}
	var jobs []*job
	if ma.all {
		setNames := m.StackSetNames()
		if len(setNames) == 0 {
			fmt.Println("No stack sets found to merge.")
			return
		}
		for _, sn := range setNames {
			pr, err := planMerge(m, commits, sn, -1)
			if err != nil {
				fmt.Printf("Skipping stack set '%s': %v\n", sn, err)
				continue
			}
			jobs = append(jobs, &job{set: sn, pr: pr})
		}
	} else {
		planFailed := false
		for _, sn := range ma.names {
			pr, err := planMerge(m, commits, sn, ma.upto)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				planFailed = true
				continue
			}
			jobs = append(jobs, &job{set: sn, pr: pr})
		}
		if planFailed {
			exitCleanly(1)
		}
	}
	if len(jobs) == 0 {
		exitCleanly(1)
	}

	// Step 2: merge the sets one after another, in the order given. They are
	// independent, but GitHub does not merge concurrent requests to the same
	// base any faster: measured against GitHub, two merges submitted together
	// took about 28 s (sometimes 10 s) against 11-16 s for the same two
	// submitted one after the other. A failure of one set never stops the rest.
	anySucceeded, anyFailed := false, false
	for _, j := range jobs {
		fmt.Printf("Merging stack set '%s' up to PR #%d...\n", j.set, j.pr)
		if err := github.MergeStack(j.pr); err != nil {
			anyFailed = true
			err = fmt.Errorf("error merging PR #%d: %w", j.pr, err)
			switch {
			case ma.all:
				fmt.Printf("Skipping stack set '%s': %v\n", j.set, err)
			case len(jobs) == 1:
				fmt.Printf("Error: %v\n", err)
			default:
				fmt.Printf("Error: stack set '%s': %v\n", j.set, err)
			}
			continue
		}
		anySucceeded = true
		fmt.Println("Merge completed successfully.")
	}
	if !anySucceeded {
		exitCleanly(1)
	}
	if err := m.Save(); err != nil {
		fmt.Printf("Error saving metadata: %v\n", err)
		exitCleanly(1)
	}
	fmt.Println("Run 'git sd rebase' to drop the merged commits locally.")
	if anyFailed && !ma.all {
		exitCleanly(1) // some named set did not merge; --all tolerates that, as it always has
	}
}

// planMerge works out how to merge a single named stack set via GitHub's
// native async stack merge: it finds the top-most PR at or below --upto's cap
// and returns its number; github.MergeStack then submits just that PR and
// merges every PR in the chain up to and including it — including approval/CI
// safeguards, which are enforced entirely by GitHub's branch protection
// rather than a pre-merge check git-sd runs itself. It is read-only and
// never modifies the local branch or the merged commits' metadata — 'git sd
// rebase' drops and retires them afterwards.
// uptoIdx (>=0) limits the target to a top-level commit whose physical index
// (as shown in `git sd status`) is <= uptoIdx; -1 means no limit.
func planMerge(m *metadata.Metadata, commits []git.Commit, setName string, uptoIdx int) (int, error) {
	// Physical index (as shown in status) of each commit, for --upto capping.
	physIdx := map[string]int{}
	for i, c := range commits {
		physIdx[c.Hash] = i
	}

	// Group into PRs and keep only this set's groups, in order.
	var setGroups []PRGroup
	for _, g := range GroupCommits(commits, m) {
		if g.StackSet == setName {
			setGroups = append(setGroups, g)
		}
	}
	if len(setGroups) == 0 {
		return 0, fmt.Errorf("no PRs found for stack set '%s'", setName)
	}

	// Find the top-most group at or below --upto's cap that has a PR.
	targetPos := -1
	for pos, g := range setGroups {
		// Respect --upto: groups are in ascending top-level index order, so once
		// a group's top-level commit is past the cap, stop — everything above is too.
		if uptoIdx >= 0 && physIdx[g.Commits[0].Hash] > uptoIdx {
			break
		}
		if m.Commits[g.TopLevelID].PRNumber != 0 {
			targetPos = pos
		}
	}
	if targetPos == -1 {
		if uptoIdx >= 0 {
			return 0, fmt.Errorf("no PR found for stack set '%s' at or below index %d", setName, uptoIdx)
		}
		return 0, fmt.Errorf("no PRs found for stack set '%s'", setName)
	}

	// GitHub's async merge cascades every PR from the bottom of the
	// registered Stack up through the target — every group in that range
	// must already have a PR (i.e. be synced), or the Stack's chain has a
	// gap the API doesn't know how to bridge.
	for pos := 0; pos <= targetPos; pos++ {
		if m.Commits[setGroups[pos].TopLevelID].PRNumber == 0 {
			return 0, fmt.Errorf("stack set '%s' has an un-synced group below the merge target; run 'git sd sync %s' first", setName, setName)
		}
	}

	// Deliberately leave the Stack Set (and its metadata) as-is: the merged
	// commits are still on the local branch until 'git sd rebase' retires
	// them, and a partial merge keeps m.StackSets[setName].StackNumber for
	// the next sync's Pass 0 to unstack (GitHub's Stacks API leaves in place
	// whatever couldn't be unstacked — merged/merging/queued PRs). sync
	// dissolves a set once every commit in it has been retired.
	return m.Commits[setGroups[targetPos].TopLevelID].PRNumber, nil
}
