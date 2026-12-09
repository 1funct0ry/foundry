// Command routeplanner finds routes on a road network (Capstone 2).
//
// Run "routeplanner <command> -h" for the flags of a command.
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

const usage = `Usage: routeplanner <command> [flags]

Commands:
  route         find the shortest route between two vertices
  nearest       find the k nearest points of interest
  connect       find the cheapest network that connects a set of points
  serve         run the HTTP service
  stats         print graph size and memory use

Run "routeplanner <command> -h" for the flags of a command.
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
	case "route":
		return runRoute(args[1:], stdout, stderr)
	case "nearest":
		return runNearest(args[1:], stdout, stderr)
	case "connect":
		return runConnect(args[1:], stdout, stderr)
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "stats":
		return runStats(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "routeplanner: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}

func runRoute(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("route", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fGraph := fs.String("graph", "", "DIMACS graph file (.gr)")
	fFormat := fs.String("format", "dimacs", "input format: dimacs or osm")
	fCoords := fs.String("coords", "", "coordinate file (.co), needed for astar")
	fFrom := fs.Int("from", 0, "start vertex")
	fTo := fs.Int("to", 0, "end vertex")
	fAlgo := fs.String("algo", "dijkstra", "algorithm: dijkstra, bidir, or astar")
	fJson := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fGraph, fFormat, fCoords, fFrom, fTo, fAlgo, fJson}
	// TODO: find the shortest route between two vertices.
	fmt.Fprintln(stderr, "route: not implemented")
	_ = stdout
	return exitError
}

func runNearest(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("nearest", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fGraph := fs.String("graph", "", "DIMACS graph file (.gr)")
	fFormat := fs.String("format", "dimacs", "input format: dimacs or osm")
	fPoi := fs.String("poi", "", "points of interest file (CSV)")
	fCoords := fs.String("coords", "", "coordinate file (.co), needed with --x and --y")
	fVertex := fs.Int("vertex", 0, "start vertex")
	fX := fs.Float64("x", 0, "x coordinate")
	fY := fs.Float64("y", 0, "y coordinate")
	fK := fs.Int("k", 5, "number of results")
	fCategory := fs.String("category", "", "only points of this category")
	fJson := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fGraph, fFormat, fPoi, fCoords, fVertex, fX, fY, fK, fCategory, fJson}
	// TODO: find the k nearest points of interest.
	fmt.Fprintln(stderr, "nearest: not implemented")
	_ = stdout
	return exitError
}

func runConnect(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("connect", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fGraph := fs.String("graph", "", "DIMACS graph file (.gr)")
	fFormat := fs.String("format", "dimacs", "input format: dimacs or osm")
	fPoints := fs.String("points", "", "comma-separated vertex ids")
	fPointsFile := fs.String("points-file", "", "file with vertex ids")
	fJson := fs.Bool("json", false, "print JSON")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fGraph, fFormat, fPoints, fPointsFile, fJson}
	// TODO: find the cheapest network that connects a set of points.
	fmt.Fprintln(stderr, "connect: not implemented")
	_ = stdout
	return exitError
}

func runServe(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fGraph := fs.String("graph", "", "DIMACS graph file (.gr)")
	fFormat := fs.String("format", "dimacs", "input format: dimacs or osm")
	fCoords := fs.String("coords", "", "coordinate file (.co)")
	fPoi := fs.String("poi", "", "points of interest file (CSV)")
	fAddr := fs.String("addr", ":8080", "listen address")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fGraph, fFormat, fCoords, fPoi, fAddr}
	// TODO: run the HTTP service.
	fmt.Fprintln(stderr, "serve: not implemented")
	_ = stdout
	return exitError
}

func runStats(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fGraph := fs.String("graph", "", "DIMACS graph file (.gr)")
	fFormat := fs.String("format", "dimacs", "input format: dimacs or osm")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	// TODO: check the flag values; a wrong value is a usage error (exit code 2).
	_ = []any{fGraph, fFormat}
	// TODO: print graph size and memory use.
	fmt.Fprintln(stderr, "stats: not implemented")
	_ = stdout
	return exitError
}
