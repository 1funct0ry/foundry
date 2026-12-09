// Command gateway is an HTTP gateway with routing, rate limits, and a cache (Capstone 6).
//
// Run "gateway <command> -h" for the flags of a command.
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

const usage = `Usage: gateway <command> [flags]

Commands:
  serve         run the gateway
  check         check a configuration file
  fake-upstream run a test backend
  loadtest      measure the gateway under load

Run "gateway <command> -h" for the flags of a command.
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
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "fake-upstream":
		return runFakeUpstream(args[1:], stdout, stderr)
	case "loadtest":
		return runLoadtest(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "gateway: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}

func runServe(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fConfig := fs.String("config", "", "configuration file (JSON)")
	fAddr := fs.String("addr", "", `listen address; replaces "listen" in the file`)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fConfig, fAddr}
	// TODO: run the gateway.
	fmt.Fprintln(stderr, "serve: not implemented")
	_ = stdout
	return exitError
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fConfig := fs.String("config", "", "configuration file (JSON)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fConfig}
	// TODO: check a configuration file.
	fmt.Fprintln(stderr, "check: not implemented")
	_ = stdout
	return exitError
}

func runFakeUpstream(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fake-upstream", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fAddr := fs.String("addr", ":9001", "listen address")
	fDelay := fs.Duration("delay", 5*time.Millisecond, "reply delay")
	fFailRate := fs.Float64("fail-rate", 0, "share of requests that fail, from 0 to 1")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fAddr, fDelay, fFailRate}
	// TODO: run a test backend.
	fmt.Fprintln(stderr, "fake-upstream: not implemented")
	_ = stdout
	return exitError
}

func runLoadtest(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("loadtest", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fUrl := fs.String("url", "", "URL to request")
	fClients := fs.Int("clients", 100, "number of parallel clients")
	fDuration := fs.Duration("duration", 10*time.Second, "length of the run")
	fKeyCount := fs.Int("key-count", 1000, "number of different client keys")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fUrl, fClients, fDuration, fKeyCount}
	// TODO: measure the gateway under load.
	fmt.Fprintln(stderr, "loadtest: not implemented")
	_ = stdout
	return exitError
}
