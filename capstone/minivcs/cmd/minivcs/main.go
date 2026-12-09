// Command minivcs is a small version control system (Capstone 8).
//
// Run "minivcs <command> -h" for the flags of a command.
// The full specification is in course/capstones.md.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

// Exit codes. See "Rules for all capstones" in course/capstones.md.
const (
	exitOK      = 0 // success
	exitError   = 1 // runtime or I/O error
	exitUsage   = 2 // wrong flag or argument
	exitNoValue = 3 // valid request, but no result
)

var _ = exitNoValue

const usage = `Usage: minivcs <command> [flags]

Commands:
  init          create the folder .minivcs
  add           add files to the staging area (PATH...)
  commit        save the staged files as a new commit
  status        show staged, changed, and new files
  log           show the history, newest first
  diff          show differences in unified format ([REV [REV]])
  branch        list branches, or create one ([NAME])
  checkout      switch to a branch (NAME)
  merge         merge a branch into the current branch (NAME)

Run "minivcs <command> -h" for the flags of a command.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return exitOK
	case "init":
		return runInit(args[1:], stdout, stderr)
	case "add":
		return runAdd(args[1:], stdout, stderr)
	case "commit":
		return runCommit(args[1:], stdout, stderr)
	case "status":
		return runStatus(args[1:], stdout, stderr)
	case "log":
		return runLog(args[1:], stdout, stderr)
	case "diff":
		return runDiff(args[1:], stdout, stderr)
	case "branch":
		return runBranch(args[1:], stdout, stderr)
	case "checkout":
		return runCheckout(args[1:], stdout, stderr)
	case "merge":
		return runMerge(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "minivcs: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}

func runInit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: create the folder .minivcs.
	fmt.Fprintln(stderr, "init: not implemented")
	_ = stdout
	return exitError
}

func runAdd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: add files to the staging area (PATH...).
	fmt.Fprintln(stderr, "add: not implemented")
	_ = stdout
	return exitError
}

func runCommit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("commit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fM := fs.String("m", "", "commit message")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fM}
	// TODO: save the staged files as a new commit.
	fmt.Fprintln(stderr, "commit: not implemented")
	_ = stdout
	return exitError
}

func runStatus(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: show staged, changed, and new files.
	fmt.Fprintln(stderr, "status: not implemented")
	_ = stdout
	return exitError
}

func runLog(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("log", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fOneline := fs.Bool("oneline", false, "one line for each commit")
	fGraph := fs.Bool("graph", false, "draw the branches")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fOneline, fGraph}
	// TODO: show the history, newest first.
	fmt.Fprintln(stderr, "log: not implemented")
	_ = stdout
	return exitError
}

func runDiff(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: show differences in unified format ([REV [REV]]).
	fmt.Fprintln(stderr, "diff: not implemented")
	_ = stdout
	return exitError
}

func runBranch(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("branch", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: list branches, or create one ([NAME]).
	fmt.Fprintln(stderr, "branch: not implemented")
	_ = stdout
	return exitError
}

func runCheckout(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("checkout", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: switch to a branch (NAME).
	fmt.Fprintln(stderr, "checkout: not implemented")
	_ = stdout
	return exitError
}

func runMerge(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("merge", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: merge a branch into the current branch (NAME).
	fmt.Fprintln(stderr, "merge: not implemented")
	_ = stdout
	return exitError
}
