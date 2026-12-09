# Capstone 4: Log Analytics Tool

Specification: [course/capstones.md](../../course/capstones.md). Read the section for this capstone first.

## Build and run

```bash
go build -o bin/logstat ./capstone/logstat/cmd/logstat
go run ./capstone/logstat/cmd/logstat --help
go test ./capstone/logstat/...
```

TODO: add the commands that run a full example, with the files in `testdata/`.

## Design choices

For each file, write the data structure or algorithm you chose and the reason.

| File | Data structure or algorithm | Reason |
|---|---|---|
| `parse.go` | TODO | TODO |
| `top.go` | TODO | TODO |
| `uniq.go` | TODO | TODO |
| `window.go` | TODO | TODO |
| `rangeq.go` | TODO | TODO |
| `extsort.go` | TODO | TODO |

## Questions

1. How far are the approximate results from the exact results? Show the numbers for three input sizes.

   _Answer:_ TODO
2. How much memory does each mode use for one million distinct values?

   _Answer:_ TODO
3. Which command is limited by the speed of the parser, and which by the data structure? How did you find out?

   _Answer:_ TODO

## Benchmark results

Machine: TODO (CPU, cores, memory, Go version, operating system).

| Benchmark | Input size | Result | Note |
|---|---|---|---|
| TODO | TODO | TODO | TODO |
