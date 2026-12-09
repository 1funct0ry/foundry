// Command autocomplete is an HTTP service for word suggestions (Capstone 3).
//
// Run "autocomplete <command> -h" for the flags of a command.
// The full specification is in course/capstones.md.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

// Exit codes. See "Rules for all capstones" in course/capstones.md.
const (
	exitOK      = 0 // success
	exitError   = 1 // runtime or I/O error
	exitUsage   = 2 // wrong flag or argument
	exitNoValue = 3 // valid request, but no result
)

var _ = exitNoValue

const usage = `Usage: autocomplete <command> [flags]

Commands:
  serve         run the HTTP service
  suggest       answer one query and exit
  bench         measure latency against a running service

Run "autocomplete <command> -h" for the flags of a command.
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
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "suggest":
		return runSuggest(args[1:], stdout, stderr)
	case "bench":
		return runBench(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "autocomplete: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}

func runServe(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fWords := fs.String("words", "", "word list file (word<TAB>count)")
	fAddr := fs.String("addr", ":8081", "listen address")
	fK := fs.Int("k", 10, "default number of suggestions")
	fCacheSize := fs.Int("cache-size", 10000, "number of cached prefixes")
	fMaxEdits := fs.Int("max-edits", 1, "spelling errors allowed, 0 or 1")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fWords, fAddr, fK, fCacheSize, fMaxEdits}
	// TODO: run the HTTP service.
	fmt.Fprintln(stderr, "serve: not implemented")
	_ = stdout
	return exitError
}

func runSuggest(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("suggest", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fWords := fs.String("words", "", "word list file (word<TAB>count)")
	fPrefix := fs.String("prefix", "", "prefix to complete")
	fK := fs.Int("k", 10, "number of suggestions")
	fFuzzy := fs.Bool("fuzzy", false, "accept one spelling error")
	fJson := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fWords, fPrefix, fK, fFuzzy, fJson}
	// TODO: answer one query and exit.
	fmt.Fprintln(stderr, "suggest: not implemented")
	_ = stdout
	return exitError
}

func runBench(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fAddr := fs.String("addr", "http://localhost:8081", "service URL")
	fQueries := fs.String("queries", "", "file with one prefix on each line")
	fConcurrency := fs.Int("concurrency", 16, "number of parallel clients")
	fDuration := fs.Duration("duration", 10*time.Second, "length of the run")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fAddr, fQueries, fConcurrency, fDuration}
	// TODO: measure latency against a running service.
	fmt.Fprintln(stderr, "bench: not implemented")
	_ = stdout
	return exitError
}
