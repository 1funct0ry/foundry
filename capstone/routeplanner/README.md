# Capstone 2: Route Planner

Specification: [course/capstones.md](../../course/capstones.md). Read the section for this capstone first.

## Build and run

```bash
go build -o bin/routeplanner ./capstone/routeplanner/cmd/routeplanner
go run ./capstone/routeplanner/cmd/routeplanner --help
go test ./capstone/routeplanner/...
```

TODO: add the commands that run a full example, with the files in `testdata/`.

## Design choices

For each file, write the data structure or algorithm you chose and the reason.

| File | Data structure or algorithm | Reason |
|---|---|---|
| `load.go` | TODO | TODO |
| `graph.go` | TODO | TODO |
| `route.go` | TODO | TODO |
| `poi.go` | TODO | TODO |
| `connect.go` | TODO | TODO |
| `server.go` | TODO | TODO |

## Questions

1. How much memory does your graph use for each vertex and each edge?

   _Answer:_ TODO
2. Which algorithm is fastest for long routes? For short routes? Why?

   _Answer:_ TODO
3. Which preprocessing step can make queries faster? What does it cost?

   _Answer:_ TODO

## Benchmark results

Machine: TODO (CPU, cores, memory, Go version, operating system).

| Benchmark | Input size | Result | Note |
|---|---|---|---|
| TODO | TODO | TODO | TODO |
