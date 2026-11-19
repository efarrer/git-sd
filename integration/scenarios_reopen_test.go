package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSDSyncReopensClosedPR: a PR closed in the GitHub UI (not ready for
// review) while its commit is still assigned comes back on the next sync,
// with the fixup pushed, as the same PR (not a draft) and with the PRs above
// it still chained to it.
func TestSDSyncReopensClosedPR(t *testing.T) {
	t.Parallel()
	repoDir := newTestRepo(t)
	makeCommits(t, repoDir, "reopen", "Reopen Commit", 3)
	runGitSD(t, repoDir, "assign", "reopen:0-2")
	runGitSD(t, repoDir, "sync", "reopen")
	prs := extractStackPRNumbers(runGitSD(t, repoDir, "status"), "reopen")
	if len(prs) != 3 {
		t.Fatalf("expected 3 PRs, got %v", prs)
	}

	runGit(t, repoDir, "pr", "close", prs[1])
	fix := filepath.Join(repoDir, "reopen-fix.txt")
	if err := os.WriteFile(fix, fmt.Appendf(nil, "fix %d", os.Getpid()), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repoDir, "add", fix)
	runGit(t, repoDir, "commit", "-m", "Reopen Fix")
	runGitSD(t, repoDir, "fixup", "1")

	out := runGitSD(t, repoDir, "sync", "reopen")
	fmt.Println(out)
	if !strings.Contains(out, "Reopened PR #"+prs[1]) {
		t.Fatalf("expected sync to report reopening PR #%s. Output:\n%s", prs[1], out)
	}

	if got := extractStackPRNumbers(runGitSD(t, repoDir, "status"), "reopen"); strings.Join(got, ",") != strings.Join(prs, ",") {
		t.Fatalf("PR identities changed: before=%v after=%v", prs, got)
	}
	for _, n := range prs {
		if s := prState(t, repoDir, n); s != "OPEN" {
			t.Fatalf("PR #%s should be OPEN after sync, got %q", n, s)
		}
	}
	if draft := runGit(t, repoDir, "pr", "view", prs[1], "--json", "isDraft"); !strings.Contains(draft, "false") {
		t.Fatalf("reopened PR #%s must not be a draft, got %s", prs[1], draft)
	}
	if files := runGit(t, repoDir, "pr", "diff", prs[1], "--name-only"); !strings.Contains(files, "reopen-fix.txt") {
		t.Fatalf("reopened PR #%s should carry the fixup, files:\n%s", prs[1], files)
	}
	if base, head := prBaseRef(t, repoDir, prs[2]), prHeadRef(t, repoDir, prs[1]); base != head {
		t.Fatalf("PR #%s should still be based on PR #%s's branch %q, got %q", prs[2], prs[1], head, base)
	}
	if base, head := prBaseRef(t, repoDir, prs[1]), prHeadRef(t, repoDir, prs[0]); base != head {
		t.Fatalf("PR #%s should still be based on PR #%s's branch %q, got %q", prs[1], prs[0], head, base)
	}
}

// TestSDSyncClosedPRWithRewrittenBranchEndsOpen: GitHub refuses to reopen a
// PR whose branch was force-pushed after it was closed. Amending the commit
// forces that; whichever way GitHub answers, sync must leave the commit with
// an open PR, and if the reopen was refused it must say so and create a new
// one.
func TestSDSyncClosedPRWithRewrittenBranchEndsOpen(t *testing.T) {
	t.Parallel()
	repoDir := newTestRepo(t)
	makeCommits(t, repoDir, "reopenfb", "ReopenFb Commit", 1)
	runGitSD(t, repoDir, "assign", "reopenfb:0")
	runGitSD(t, repoDir, "sync", "reopenfb")
	prs := extractStackPRNumbers(runGitSD(t, repoDir, "status"), "reopenfb")
	if len(prs) != 1 {
		t.Fatalf("expected 1 PR, got %v", prs)
	}

	runGit(t, repoDir, "pr", "close", prs[0])
	extra := filepath.Join(repoDir, "reopenfb-extra.txt")
	if err := os.WriteFile(extra, fmt.Appendf(nil, "extra %d", os.Getpid()), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repoDir, "add", extra)
	runGit(t, repoDir, "commit", "--amend", "--no-edit") // keeps the git-sd-id trailer

	out := runGitSD(t, repoDir, "sync", "reopenfb")
	fmt.Println(out)
	now := extractStackPRNumbers(runGitSD(t, repoDir, "status"), "reopenfb")
	if len(now) != 1 {
		t.Fatalf("expected 1 tracked PR after sync, got %v", now)
	}
	if s := prState(t, repoDir, now[0]); s != "OPEN" {
		t.Fatalf("tracked PR #%s should be OPEN after sync, got %q. Output:\n%s", now[0], s, out)
	}
	if strings.Contains(out, "couldn't be reopened") {
		if now[0] == prs[0] || !strings.Contains(out, "Created PR #"+now[0]) {
			t.Fatalf("a refused reopen should create a new PR (old #%s, now #%s). Output:\n%s", prs[0], now[0], out)
		}
	} else if now[0] != prs[0] || !strings.Contains(out, "Reopened PR #"+prs[0]) {
		t.Fatalf("expected PR #%s reopened. Output:\n%s", prs[0], out)
	}
}
