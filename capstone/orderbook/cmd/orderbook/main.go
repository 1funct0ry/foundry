// Command orderbook is a matching engine for one instrument (Capstone 7).
//
// Run "orderbook <command> -h" for the flags of a command.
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

const usage = `Usage: orderbook <command> [flags]

Commands:
  replay        read commands and write events
  gen           write a random valid command stream
  bench         replay a generated stream and print the throughput

Run "orderbook <command> -h" for the flags of a command.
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
	case "replay":
		return runReplay(args[1:], stdout, stderr)
	case "gen":
		return runGen(args[1:], stdout, stderr)
	case "bench":
		return runBench(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "orderbook: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}

func runReplay(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("replay", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fOut := fs.String("out", "", "output file; empty means standard output")
	fDepth := fs.Int("depth", 5, "price levels to print on each side at the end")
	fJson := fs.Bool("json", false, "write each event as one JSON object")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fOut, fDepth, fJson}
	// TODO: read commands and write events.
	fmt.Fprintln(stderr, "replay: not implemented")
	_ = stdout
	return exitError
}

func runGen(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fOrders := fs.Int("orders", 100000, "number of commands")
	fSeed := fs.Int("seed", 1, "random seed")
	fCancelRatio := fs.Float64("cancel-ratio", 0.2, "share of cancel commands")
	fMid := fs.Int("mid", 10000, "middle price in ticks")
	fSpread := fs.Int("spread", 50, "spread of prices around the middle")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fOrders, fSeed, fCancelRatio, fMid, fSpread}
	// TODO: write a random valid command stream.
	fmt.Fprintln(stderr, "gen: not implemented")
	_ = stdout
	return exitError
}

func runBench(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fOrders := fs.Int("orders", 1000000, "number of commands")
	fSeed := fs.Int("seed", 1, "random seed")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fOrders, fSeed}
	// TODO: replay a generated stream and print the throughput.
	fmt.Fprintln(stderr, "bench: not implemented")
	_ = stdout
	return exitError
}
