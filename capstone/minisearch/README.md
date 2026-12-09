# Capstone 5: Full-Text Search Engine

Specification: [course/capstones.md](../../course/capstones.md). Read the section for this capstone first.

## Build and run

```bash
go build -o bin/minisearch ./capstone/minisearch/cmd/minisearch
go run ./capstone/minisearch/cmd/minisearch --help
go test ./capstone/minisearch/...
```

TODO: add the commands that run a full example, with the files in `testdata/`.

## Design choices

For each file, write the data structure or algorithm you chose and the reason.

| File | Data structure or algorithm | Reason |
|---|---|---|
| `tokenize.go` | TODO | TODO |
| `index.go` | TODO | TODO |
| `postings.go` | TODO | TODO |
| `query.go` | TODO | TODO |
| `rank.go` | TODO | TODO |
| `snippet.go` | TODO | TODO |
| `server.go` | TODO | TODO |

## Questions

1. Which posting list format uses the least memory for common words? For rare words?

   _Answer:_ TODO
2. What is the cost of a phrase query compared with an AND query?

   _Answer:_ TODO
3. How large is the index compared with the original text? Where is most of the space used?

   _Answer:_ TODO

## Benchmark results

Machine: TODO (CPU, cores, memory, Go version, operating system).

| Benchmark | Input size | Result | Note |
|---|---|---|---|
| TODO | TODO | TODO | TODO |
