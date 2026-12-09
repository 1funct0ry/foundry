// Command minisearch indexes a folder of text files and searches it (Capstone 5).
//
// Run "minisearch <command> -h" for the flags of a command.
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

const usage = `Usage: minisearch <command> [flags]

Commands:
  index         build an index from a folder
  query         search an index
  serve         run the HTTP service
  stats         print index statistics

Run "minisearch <command> -h" for the flags of a command.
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
	case "index":
		return runIndex(args[1:], stdout, stderr)
	case "query":
		return runQuery(args[1:], stdout, stderr)
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "stats":
		return runStats(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "minisearch: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}

func runIndex(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("index", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fDir := fs.String("dir", "", "folder with text files")
	fOut := fs.String("out", "", "index file to write")
	fExt := fs.String("ext", ".txt,.md", "file extensions, comma separated")
	fStopwords := fs.String("stopwords", "", "file with one stop word on each line")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fDir, fOut, fExt, fStopwords}
	// TODO: build an index from a folder.
	fmt.Fprintln(stderr, "index: not implemented")
	_ = stdout
	return exitError
}

func runQuery(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("query", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fIndex := fs.String("index", "", "index file")
	fK := fs.Int("k", 10, "number of results")
	fJson := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fIndex, fK, fJson}
	// TODO: search an index.
	fmt.Fprintln(stderr, "query: not implemented")
	_ = stdout
	return exitError
}

func runServe(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fIndex := fs.String("index", "", "index file")
	fAddr := fs.String("addr", ":8082", "listen address")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fIndex, fAddr}
	// TODO: run the HTTP service.
	fmt.Fprintln(stderr, "serve: not implemented")
	_ = stdout
	return exitError
}

func runStats(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fIndex := fs.String("index", "", "index file")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fIndex}
	// TODO: print index statistics.
	fmt.Fprintln(stderr, "stats: not implemented")
	_ = stdout
	return exitError
}
