# Capstone 3: Autocomplete Service

Specification: [course/capstones.md](../../course/capstones.md). Read the section for this capstone first.

## Build and run

```bash
go build -o bin/autocomplete ./capstone/autocomplete/cmd/autocomplete
go run ./capstone/autocomplete/cmd/autocomplete --help
go test ./capstone/autocomplete/...
```

TODO: add the commands that run a full example, with the files in `testdata/`.

## Design choices

For each file, write the data structure or algorithm you chose and the reason.

| File | Data structure or algorithm | Reason |
|---|---|---|
| `index.go` | TODO | TODO |
| `suggest.go` | TODO | TODO |
| `cache.go` | TODO | TODO |
| `server.go` | TODO | TODO |

## Questions

1. How did you keep the latency low for short prefixes?

   _Answer:_ TODO
2. How does the service update the ranking without a full rebuild?

   _Answer:_ TODO
3. How much memory does the service use for one million words?

   _Answer:_ TODO

## Benchmark results

Machine: TODO (CPU, cores, memory, Go version, operating system).

| Benchmark | Input size | Result | Note |
|---|---|---|---|
| TODO | TODO | TODO | TODO |
