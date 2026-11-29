package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// gitIn runs git in dir with a fixed identity, and the given author date for commits.
func gitIn(t *testing.T, dir, date string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Alice", "GIT_AUTHOR_EMAIL=alice@example.com",
		"GIT_COMMITTER_NAME=Alice", "GIT_COMMITTER_EMAIL=alice@example.com",
		"GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestRunGitEndToEnd(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	dir := t.TempDir()
	gitIn(t, dir, "", "init", "-q")
	for _, date := range []string{
		"2025-03-03 09:00:00 +0000",
		"2025-03-03 09:30:00 +0000",
		"2025-03-03 13:00:00 +0000",
	} {
		gitIn(t, dir, date, "commit", "-q", "--allow-empty", "-m", "work")
	}

	t.Chdir(dir)
	args := gitLogArgs(Options{Since: "2025-03-01", Before: "2025-03-31"})
	out, err := runGit(args[0])
	if err != nil {
		t.Fatal(err)
	}
	commits := parseCommits(uniqueLines(out, map[string]struct{}{}))
	if len(commits) != 3 {
		t.Fatalf("got %d commits, want 3", len(commits))
	}
	// 1h (first commit) + 30m + 1h (after a long gap)
	if got, want := calculate(commits, time.Hour, false).Total, 2*time.Hour+30*time.Minute; got != want {
		t.Errorf("Total = %s, want %s", got, want)
	}
}

func TestRunGitOutsideRepository(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	t.Setenv("GIT_CEILING_DIRECTORIES", os.TempDir())
	t.Chdir(t.TempDir())
	_, err := runGit([]string{"--no-pager", "log"})
	if err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("err = %v, want a 'not a git repository' error", err)
	}
}
