package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// logFormat is the git log pretty format: hash|author date|committer date|author name|subject
const logFormat = `--pretty=format:%H|%ad|%cd|%an|%s`

// ActivePeriod represents a contiguous period of activity
type ActivePeriod struct {
	Start    time.Time
	End      time.Time
	Duration time.Duration
}

// Commit is a parsed line of git log output.
type Commit struct {
	Line       string
	AuthorTime time.Time
}

// Step is the contribution of a single commit to the total.
type Step struct {
	Commit Commit
	// Elapsed is the time since the previous commit, nil for the first one.
	Elapsed *time.Duration
	// Delta is the time added to the total for this commit.
	Delta time.Duration
}

// Result is the outcome of an hours calculation.
type Result struct {
	Total   time.Duration
	Steps   []Step
	Periods []ActivePeriod
}

// Options holds the options used to build the git log command.
type Options struct {
	Since       string
	Before      string
	Author      string
	AllBranches bool
	Reflog      bool
}

// authorFilter converts a comma-separated list of authors
// into a regexp usable with `git log --author`.
func authorFilter(authors string) string {
	if !strings.Contains(authors, ",") {
		return authors
	}
	return `\(` + strings.Join(strings.Split(authors, ","), `\)\|\(`) + `\)`
}

// gitLogArgs builds the arguments of the git log commands to run.
// There are several commands when more than one history source is requested.
func gitLogArgs(o Options) [][]string {
	build := func(extra ...string) []string {
		args := []string{"--no-pager", "log"}
		args = append(args, extra...)
		args = append(args, "--date=iso-local", logFormat)
		if o.Author != "" {
			args = append(args, fmt.Sprintf(`--author=%s`, authorFilter(o.Author)))
		}
		return append(args,
			fmt.Sprintf(`--since="%s"`, o.Since),
			fmt.Sprintf(`--before="%s"`, o.Before),
		)
	}

	switch {
	case o.AllBranches && o.Reflog:
		return [][]string{build("--all"), build("--walk-reflogs", "--all")}
	case o.AllBranches:
		return [][]string{build("--all")}
	case o.Reflog:
		return [][]string{build("--walk-reflogs")}
	default:
		return [][]string{build()}
	}
}

// uniqueLines splits git log output into lines, skipping empty lines
// and the commits already seen (identified by their hash).
// The seen set is updated with the new commits.
func uniqueLines(output string, seen map[string]struct{}) []string {
	var lines []string
	for _, l := range strings.Split(output, "\n") {
		if l == "" {
			continue
		}
		hash := strings.SplitN(l, "|", 2)[0]
		if _, ok := seen[hash]; ok {
			continue
		}
		seen[hash] = struct{}{}
		lines = append(lines, l)
	}
	return lines
}

// parseCommits parses git log lines and sorts them by author date, oldest first.
// Malformed lines are skipped.
func parseCommits(lines []string) []Commit {
	var commits []Commit
	for _, l := range lines {
		// Expecting format: %H|%ad|%cd|%an|%s
		parts := strings.SplitN(l, "|", 5)
		if len(parts) < 5 {
			continue
		}
		rfc, err := ISO8601ToRFC3339(findISO8601.FindString(parts[1]))
		if err != nil {
			continue
		}
		t, err := time.Parse(time.RFC3339, rfc)
		if err != nil {
			continue
		}
		commits = append(commits, Commit{Line: l, AuthorTime: t})
	}
	sort.Slice(commits, func(i, j int) bool {
		return commits[i].AuthorTime.Before(commits[j].AuthorTime)
	})
	return commits
}

// calculate estimates the working time from commits sorted by author date.
//
// A commit made less than twice the duration after the previous one adds the elapsed time,
// otherwise it adds one duration (the estimated time spent on the commit itself).
// When withPeriods is set, the contiguous periods of activity are also returned.
func calculate(commits []Commit, duration time.Duration, withPeriods bool) Result {
	var result Result
	var previous *time.Time
	var current *ActivePeriod
	for _, c := range commits {
		var elapsed *time.Duration
		if previous != nil {
			e := c.AuthorTime.Sub(*previous)
			elapsed = &e
		}

		continued := elapsed != nil && *elapsed < duration*2
		delta := duration
		if continued {
			delta = *elapsed
		}

		if withPeriods {
			if continued && current != nil {
				current.End = c.AuthorTime
				current.Duration += *elapsed
			} else {
				// Close the current period and start a new one
				if current != nil {
					result.Periods = append(result.Periods, *current)
				}
				current = &ActivePeriod{Start: c.AuthorTime, End: c.AuthorTime}
			}
		}

		result.Steps = append(result.Steps, Step{Commit: c, Elapsed: elapsed, Delta: delta})
		result.Total += delta
		previous = &c.AuthorTime
	}
	if current != nil {
		result.Periods = append(result.Periods, *current)
	}
	return result
}
