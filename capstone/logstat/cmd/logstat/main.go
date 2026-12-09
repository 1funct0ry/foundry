// Command logstat answers questions about large log files (Capstone 4).
//
// Run "logstat <command> -h" for the flags of a command.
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

const usage = `Usage: logstat <command> [flags]

Commands:
  top           most frequent values of a field
  uniq          number of distinct values of a field
  window        a metric over sliding time windows
  range         count lines in a time range
  sort          sort a file by time with limited memory
  summary       lines, time span, levels, and services

Run "logstat <command> -h" for the flags of a command.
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
	case "top":
		return runTop(args[1:], stdout, stderr)
	case "uniq":
		return runUniq(args[1:], stdout, stderr)
	case "window":
		return runWindow(args[1:], stdout, stderr)
	case "range":
		return runRange(args[1:], stdout, stderr)
	case "sort":
		return runSort(args[1:], stdout, stderr)
	case "summary":
		return runSummary(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "logstat: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}

func runTop(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("top", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fJson := fs.Bool("json", false, "print JSON")
	fStrict := fs.Bool("strict", false, "stop at the first malformed line")
	fField := fs.String("field", "", "field name")
	fK := fs.Int("k", 10, "number of results")
	fMode := fs.String("mode", "exact", "exact or approx")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fJson, fStrict, fField, fK, fMode}
	// TODO: most frequent values of a field.
	fmt.Fprintln(stderr, "top: not implemented")
	_ = stdout
	return exitError
}

func runUniq(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("uniq", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fJson := fs.Bool("json", false, "print JSON")
	fStrict := fs.Bool("strict", false, "stop at the first malformed line")
	fField := fs.String("field", "", "field name")
	fMode := fs.String("mode", "exact", "exact or approx")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fJson, fStrict, fField, fMode}
	// TODO: number of distinct values of a field.
	fmt.Fprintln(stderr, "uniq: not implemented")
	_ = stdout
	return exitError
}

func runWindow(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("window", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fJson := fs.Bool("json", false, "print JSON")
	fStrict := fs.Bool("strict", false, "stop at the first malformed line")
	fMetric := fs.String("metric", "count", "count, max, p95, or p99")
	fSize := fs.Duration("size", 5*time.Minute, "window size")
	fStep := fs.Duration("step", 0, "window step (decide and document what 0 means)")
	fField := fs.String("field", "", "numeric field for max, p95, p99")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fJson, fStrict, fMetric, fSize, fStep, fField}
	// TODO: a metric over sliding time windows.
	fmt.Fprintln(stderr, "window: not implemented")
	_ = stdout
	return exitError
}

func runRange(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("range", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fJson := fs.Bool("json", false, "print JSON")
	fStrict := fs.Bool("strict", false, "stop at the first malformed line")
	fFrom := fs.String("from", "", "start time, RFC 3339")
	fTo := fs.String("to", "", "end time, RFC 3339")
	fLevel := fs.String("level", "", "only this level")
	fService := fs.String("service", "", "only this service")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fJson, fStrict, fFrom, fTo, fLevel, fService}
	// TODO: count lines in a time range.
	fmt.Fprintln(stderr, "range: not implemented")
	_ = stdout
	return exitError
}

func runSort(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sort", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fJson := fs.Bool("json", false, "print JSON")
	fStrict := fs.Bool("strict", false, "stop at the first malformed line")
	fOut := fs.String("out", "", "output file")
	fMemLimit := fs.String("mem-limit", "64MB", "memory limit")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fJson, fStrict, fOut, fMemLimit}
	// TODO: sort a file by time with limited memory.
	fmt.Fprintln(stderr, "sort: not implemented")
	_ = stdout
	return exitError
}

func runSummary(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("summary", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fJson := fs.Bool("json", false, "print JSON")
	fStrict := fs.Bool("strict", false, "stop at the first malformed line")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fJson, fStrict}
	// TODO: lines, time span, levels, and services.
	fmt.Fprintln(stderr, "summary: not implemented")
	_ = stdout
	return exitError
}
