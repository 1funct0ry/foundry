# Capstone 8: Mini Version Control System

Specification: [course/capstones.md](../../course/capstones.md). Read the section for this capstone first.

## Build and run

```bash
go build -o bin/minivcs ./capstone/minivcs/cmd/minivcs
go run ./capstone/minivcs/cmd/minivcs --help
go test ./capstone/minivcs/...
```

TODO: add the commands that run a full example, with the files in `testdata/`.

## Design choices

For each file, write the data structure or algorithm you chose and the reason.

| File | Data structure or algorithm | Reason |
|---|---|---|
| `store.go` | TODO | TODO |
| `commit.go` | TODO | TODO |
| `index.go` | TODO | TODO |
| `diff.go` | TODO | TODO |
| `merge.go` | TODO | TODO |
| `refs.go` | TODO | TODO |
| `idprefix.go` | TODO | TODO |

## Questions

1. How much disk space do 100 small commits of the same large file use? What would a better storage design change?

   _Answer:_ TODO
2. What is the time complexity of finding the merge base and of the diff? Where is the memory limit?

   _Answer:_ TODO
3. Why does the hash of a commit change when its parent changes, and what does this give you?

   _Answer:_ TODO

## Benchmark results

Machine: TODO (CPU, cores, memory, Go version, operating system).

| Benchmark | Input size | Result | Note |
|---|---|---|---|
| TODO | TODO | TODO | TODO |
