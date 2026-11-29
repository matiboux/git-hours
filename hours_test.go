package main

import (
	"reflect"
	"testing"
	"time"
)

func logLine(hash, authorDate, author, subject string) string {
	return hash + "|" + authorDate + "|" + authorDate + "|" + author + "|" + subject
}

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	got, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestAuthorFilter(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", ""},
		{"alice", "alice"},
		{"alice,bob", `\(alice\)\|\(bob\)`},
		{"a,b,c", `\(a\)\|\(b\)\|\(c\)`},
	}
	for _, c := range cases {
		if got := authorFilter(c.in); got != c.want {
			t.Errorf("authorFilter(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestGitLogArgs(t *testing.T) {
	base := Options{Since: "2025-03-01", Before: "2025-03-31"}
	tail := []string{"--date=iso-local", logFormat, `--since="2025-03-01"`, `--before="2025-03-31"`}
	withAuthor := []string{"--date=iso-local", logFormat, `--author=\(a\)\|\(b\)`, `--since="2025-03-01"`, `--before="2025-03-31"`}
	cmd := func(extra []string, rest []string) []string {
		args := append([]string{"--no-pager", "log"}, extra...)
		return append(args, rest...)
	}

	cases := []struct {
		name string
		opts Options
		want [][]string
	}{
		{"default", base, [][]string{cmd(nil, tail)}},
		{"all", Options{Since: base.Since, Before: base.Before, AllBranches: true}, [][]string{cmd([]string{"--all"}, tail)}},
		{"reflog", Options{Since: base.Since, Before: base.Before, Reflog: true}, [][]string{cmd([]string{"--walk-reflogs"}, tail)}},
		{"all and reflog", Options{Since: base.Since, Before: base.Before, AllBranches: true, Reflog: true},
			[][]string{cmd([]string{"--all"}, tail), cmd([]string{"--walk-reflogs", "--all"}, tail)}},
		{"authors", Options{Since: base.Since, Before: base.Before, Author: "a,b"}, [][]string{cmd(nil, withAuthor)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := gitLogArgs(c.opts); !reflect.DeepEqual(got, c.want) {
				t.Errorf("gitLogArgs() =\n%q\nwant\n%q", got, c.want)
			}
		})
	}
}

func TestUniqueLines(t *testing.T) {
	seen := map[string]struct{}{}
	first := uniqueLines("h1|a\n\nh2|b\nh1|dup\n", seen)
	if want := []string{"h1|a", "h2|b"}; !reflect.DeepEqual(first, want) {
		t.Errorf("first = %q, want %q", first, want)
	}
	// Commits seen by a previous call are skipped
	second := uniqueLines("h2|b\nh3|c", seen)
	if want := []string{"h3|c"}; !reflect.DeepEqual(second, want) {
		t.Errorf("second = %q, want %q", second, want)
	}
	if got := uniqueLines("", seen); len(got) != 0 {
		t.Errorf("empty output = %q, want none", got)
	}
}

func TestParseCommits(t *testing.T) {
	lines := []string{
		logLine("h2", "2025-03-03 10:00:00 +0000", "alice", "later"),
		"malformed line",
		logLine("h3", "not a date", "alice", "bad date"),
		logLine("h1", "2025-03-03 09:00:00 +0000", "alice", "subject | with | pipes"),
		logLine("h4", "2025-03-03 09:30:00 +0100", "bob", "other timezone"),
	}
	got := parseCommits(lines)

	var hashes []string
	for _, c := range got {
		hashes = append(hashes, c.Line[:2])
	}
	// Sorted by absolute author time: 08:30Z, 09:00Z, 10:00Z. Malformed lines are skipped.
	if want := []string{"h4", "h1", "h2"}; !reflect.DeepEqual(hashes, want) {
		t.Errorf("order = %v, want %v", hashes, want)
	}
	if want := mustTime(t, "2025-03-03T09:30:00+01:00"); !got[0].AuthorTime.Equal(want) {
		t.Errorf("AuthorTime = %v, want %v", got[0].AuthorTime, want)
	}
	if got[1].Line != lines[3] {
		t.Errorf("Line = %q, want the original line %q", got[1].Line, lines[3])
	}
}

func commitsAt(t *testing.T, times ...string) []Commit {
	t.Helper()
	var commits []Commit
	for _, s := range times {
		commits = append(commits, Commit{AuthorTime: mustTime(t, s)})
	}
	return commits
}

func TestCalculate(t *testing.T) {
	const h = time.Hour
	cases := []struct {
		name     string
		times    []string
		duration time.Duration
		total    time.Duration
		periods  int
	}{
		{"no commits", nil, h, 0, 0},
		{"single commit counts one duration", []string{"2025-03-03T09:00:00Z"}, h, h, 1},
		{"continuous work adds the elapsed time",
			[]string{"2025-03-03T09:00:00Z", "2025-03-03T09:30:00Z", "2025-03-03T10:00:00Z"}, h, h + 30*time.Minute + 30*time.Minute, 1},
		{"gap under twice the duration is continuous",
			[]string{"2025-03-03T09:00:00Z", "2025-03-03T10:59:00Z"}, h, h + 119*time.Minute, 1},
		{"gap of twice the duration or more starts a new session",
			[]string{"2025-03-03T09:00:00Z", "2025-03-03T11:00:00Z"}, h, 2 * h, 2},
		{"same instant adds nothing",
			[]string{"2025-03-03T09:00:00Z", "2025-03-03T09:00:00Z"}, h, h, 1},
		{"custom duration",
			[]string{"2025-03-03T09:00:00Z", "2025-03-03T09:20:00Z", "2025-03-03T12:00:00Z"}, 30 * time.Minute, 30*time.Minute + 20*time.Minute + 30*time.Minute, 2},
		{"zero duration counts nothing",
			[]string{"2025-03-03T09:00:00Z", "2025-03-03T09:20:00Z"}, 0, 0, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := calculate(commitsAt(t, c.times...), c.duration, true)
			if r.Total != c.total {
				t.Errorf("Total = %s, want %s", r.Total, c.total)
			}
			if len(r.Periods) != c.periods {
				t.Errorf("len(Periods) = %d, want %d", len(r.Periods), c.periods)
			}
			if len(r.Steps) != len(c.times) {
				t.Errorf("len(Steps) = %d, want %d", len(r.Steps), len(c.times))
			}
		})
	}
}

func TestCalculateSteps(t *testing.T) {
	r := calculate(commitsAt(t, "2025-03-03T09:00:00Z", "2025-03-03T09:30:00Z", "2025-03-03T13:00:00Z"), time.Hour, false)
	if r.Periods != nil {
		t.Errorf("Periods = %v, want none when periods are not requested", r.Periods)
	}
	wantElapsed := []*time.Duration{nil, durationPtr(30 * time.Minute), durationPtr(3*time.Hour + 30*time.Minute)}
	wantDelta := []time.Duration{time.Hour, 30 * time.Minute, time.Hour}
	for i, s := range r.Steps {
		if !reflect.DeepEqual(s.Elapsed, wantElapsed[i]) {
			t.Errorf("Steps[%d].Elapsed = %v, want %v", i, s.Elapsed, wantElapsed[i])
		}
		if s.Delta != wantDelta[i] {
			t.Errorf("Steps[%d].Delta = %s, want %s", i, s.Delta, wantDelta[i])
		}
	}
}

func durationPtr(d time.Duration) *time.Duration { return &d }

func TestCalculatePeriods(t *testing.T) {
	r := calculate(commitsAt(t,
		"2025-03-03T09:00:00Z", "2025-03-03T09:30:00Z", // session 1: 30m
		"2025-03-03T13:00:00Z", "2025-03-03T13:20:00Z", // session 2: 20m
		"2025-03-04T09:00:00Z", // session 3: single commit
	), time.Hour, true)

	want := []ActivePeriod{
		{Start: mustTime(t, "2025-03-03T09:00:00Z"), End: mustTime(t, "2025-03-03T09:30:00Z"), Duration: 30 * time.Minute},
		{Start: mustTime(t, "2025-03-03T13:00:00Z"), End: mustTime(t, "2025-03-03T13:20:00Z"), Duration: 20 * time.Minute},
		{Start: mustTime(t, "2025-03-04T09:00:00Z"), End: mustTime(t, "2025-03-04T09:00:00Z")},
	}
	if !reflect.DeepEqual(r.Periods, want) {
		t.Errorf("Periods =\n%v\nwant\n%v", r.Periods, want)
	}
}
