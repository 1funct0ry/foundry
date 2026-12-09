// Command kvstore is an in-memory key-value server (Capstone 1).
//
// Run "kvstore <command> -h" for the flags of a command.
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

const usage = `Usage: kvstore <command> [flags]

Commands:
  serve         run the TCP server
  cli           send command lines from standard input to a server
  bench         measure throughput and latency with many clients

Run "kvstore <command> -h" for the flags of a command.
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
	case "cli":
		return runCli(args[1:], stdout, stderr)
	case "bench":
		return runBench(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "kvstore: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}

func runServe(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fAddr := fs.String("addr", ":6380", "listen address")
	fShards := fs.Int("shards", 16, "number of shards")
	fMaxMemory := fs.String("max-memory", "0", "memory limit such as 64MB; 0 means no limit")
	fPolicy := fs.String("policy", "lru", "eviction policy: lru or lfu")
	fSnapshot := fs.String("snapshot", "", "snapshot file path; empty means no snapshot")
	fSnapshotInterval := fs.Duration("snapshot-interval", 0, "snapshot interval; 0 means only on SAVE and on shutdown")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fAddr, fShards, fMaxMemory, fPolicy, fSnapshot, fSnapshotInterval}
	// TODO: run the TCP server.
	fmt.Fprintln(stderr, "serve: not implemented")
	_ = stdout
	return exitError
}

func runCli(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cli", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fAddr := fs.String("addr", ":6380", "server address")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fAddr}
	// TODO: send command lines from standard input to a server.
	fmt.Fprintln(stderr, "cli: not implemented")
	_ = stdout
	return exitError
}

func runBench(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("bench", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fAddr := fs.String("addr", ":6380", "server address")
	fClients := fs.Int("clients", 50, "number of parallel connections")
	fDuration := fs.Duration("duration", 10*time.Second, "length of the run")
	fKeys := fs.Int("keys", 100000, "size of the key space")
	fReadRatio := fs.Float64("read-ratio", 0.9, "share of GET commands, from 0 to 1")
	fValueSize := fs.Int("value-size", 64, "size of each value in bytes")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fAddr, fClients, fDuration, fKeys, fReadRatio, fValueSize}
	// TODO: measure throughput and latency with many clients.
	fmt.Fprintln(stderr, "bench: not implemented")
	_ = stdout
	return exitError
}
