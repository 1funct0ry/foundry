# Capstone 7: Order Book Matching Engine

Specification: [course/capstones.md](../../course/capstones.md). Read the section for this capstone first.

## Build and run

```bash
go build -o bin/orderbook ./capstone/orderbook/cmd/orderbook
go run ./capstone/orderbook/cmd/orderbook --help
go test ./capstone/orderbook/...
```

TODO: add the commands that run a full example, with the files in `testdata/`.

## Design choices

For each file, write the data structure or algorithm you chose and the reason.

| File | Data structure or algorithm | Reason |
|---|---|---|
| `book.go` | TODO | TODO |
| `match.go` | TODO | TODO |
| `parse.go` | TODO | TODO |
| `events.go` | TODO | TODO |
| `gen.go` | TODO | TODO |

## Questions

1. What is the time complexity of each command?

   _Answer:_ TODO
2. Why is a doubly linked list a better choice than a slice for the orders at one price?

   _Answer:_ TODO
3. How many orders per second does the engine process? Which operation takes the most time?

   _Answer:_ TODO

## Benchmark results

Machine: TODO (CPU, cores, memory, Go version, operating system).

| Benchmark | Input size | Result | Note |
|---|---|---|---|
| TODO | TODO | TODO | TODO |
