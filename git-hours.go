package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// version is set at build time with -ldflags "-X main.version=..."
var version = "dev"

func main() {
	since, before := beforeMonth()
	sincePtr := flag.String("since", since+" 00:00:00 "+timeZoneOffset(), "since(after) date")
	beforePtr := flag.String("before", before+" 23:59:59 "+timeZoneOffset(), "before date")
	authorPtr := flag.String("author", "", "author name")            // git option : --author="\(Adam\)\|\(Jon\)"
	durationPtr := flag.String("duration", "1h", "git log duration") // default "1h"
	debugPtr := flag.Bool("debug", false, "debug mode")
	periodsPtr := flag.Bool("periods", false, "show list of active periods")
	helpPtr := flag.Bool("help", false, "print help")
	versionPtr := flag.Bool("version", false, "print version")
	allBranchesPtr := flag.Bool("all", false, "include all branches in git log")
	reflogPtr := flag.Bool("reflog", false, "walk reflog entries in git log")
	flag.Parse()
	if *versionPtr {
		fmt.Println("git-hours " + version)
		os.Exit(0)
	}
	if *helpPtr {
		flag.PrintDefaults()
		os.Exit(0)
	}

	duration, err := time.ParseDuration(*durationPtr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid -duration: %v\n", err)
		os.Exit(1)
	}

	// Run the git log commands, deduplicating commits by hash
	seen := make(map[string]struct{})
	var lines []string
	for _, args := range gitLogArgs(Options{
		Since:       *sincePtr,
		Before:      *beforePtr,
		Author:      *authorPtr,
		AllBranches: *allBranchesPtr,
		Reflog:      *reflogPtr,
	}) {
		out, err := runGit(args)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		lines = append(lines, uniqueLines(out, seen)...)
	}

	if len(lines) == 0 {
		fmt.Printf("From %q to %q : %s\n", *sincePtr, *beforePtr, time.Duration(0))
		os.Exit(0)
	}

	result := calculate(parseCommits(lines), duration, *periodsPtr)

	if *debugPtr {
		for _, s := range result.Steps {
			if s.Elapsed == nil {
				fmt.Printf("N/A (+%s) >\n", s.Delta)
			} else {
				fmt.Printf("%s (+%s) >\n", *s.Elapsed, s.Delta)
			}
			fmt.Println("\t", strings.ReplaceAll(s.Commit.Line, "|", " "))
		}
	}

	if *periodsPtr {
		fmt.Println("Active periods:")
		for i, p := range result.Periods {
			fmt.Printf("  %2d. %s -> %s : %s\n", i+1, p.Start.Format(time.RFC3339), p.End.Format(time.RFC3339), p.Duration)
		}
	}

	fmt.Printf("From %q to %q : %s\n", *sincePtr, *beforePtr, result.Total)
}

// errGitNotFound is returned when the git executable cannot be found.
var errGitNotFound = errors.New("git is not installed or not found in PATH")

// runGit runs git with the given arguments and returns its standard output.
// Any output on the standard error is considered an error.
func runGit(args []string) (string, error) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		var execErr *exec.Error
		if errors.As(err, &execErr) && errors.Is(execErr.Err, exec.ErrNotFound) {
			return "", errGitNotFound
		}
		if stderr.Len() > 0 {
			return "", errors.New(strings.TrimRight(stderr.String(), "\n"))
		}
		return "", fmt.Errorf("running git: %w", err)
	}
	if stderr.Len() > 0 {
		return "", errors.New(strings.TrimRight(stderr.String(), "\n"))
	}
	return stdout.String(), nil
}
