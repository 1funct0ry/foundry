# 9. Capstone Projects

Do at least two capstone projects after you complete all modules. Use only your own packages and the Go standard library. Each project must have tests, benchmarks, and a `README.md` file that explains the design choices.

A capstone is a complete program that other people can run. The modules taught you one structure or one algorithm at a time. A capstone makes you choose the structures, connect them, and measure the result under a real workload.

| No. | Project | Kind | Main modules |
|---|---|---|---|
| C1 | In-Memory Key-Value Store | TCP server | 8, 9, 14, 32, 34 |
| C2 | Route Planner | CLI and HTTP service | 14, 18, 19, 21, 22 |
| C3 | Autocomplete Service | HTTP service | 14, 15, 29, 33 |
| C4 | Log Analytics Tool | CLI | 6, 14, 17, 24, 33 |
| C5 | Full-Text Search Engine | CLI and HTTP service | 8, 14, 15, 24, 30, 31 |
| C6 | API Gateway with Rate Limiting | HTTP proxy | 8, 9, 15, 26, 33 |
| C7 | Order Book Matching Engine | CLI | 2, 8, 12, 13 |
| C8 | Mini Version Control System | CLI | 15, 19, 20, 29 |

## Rules for all capstones

**Where to put it.** Each project has its own folder under `capstone/`. The folder is part of the `dsa-course` Go module, so a project can import your packages from `ds/` and `algo/`. The library code is in the project folder. The `main` package is in `cmd/<name>/`.

```text
capstone/<project>/
  README.md              design choices, answers to the questions, results
  cmd/<project>/main.go  the command-line entry point
  *.go                   library code
  *_test.go              unit tests and benchmarks
  testdata/              small input files for the tests
```

Run a project from the root of the course with `go run ./capstone/<project>/cmd/<project> <command>`. Build it with `go build -o bin/<project> ./capstone/<project>/cmd/<project>`.

**Command-line rules.**

- One binary for each project. Use subcommands, for example `kvstore serve`. Build each subcommand on its own `flag.FlagSet`.
- Write results to standard output. Write logs, warnings, and errors to standard error.
- A subcommand that prints a result accepts `--json` where the project says so. JSON output has one object (or one object for each line). It must not contain text that is not JSON.
- `--help` prints the usage and exits with code 0.
- Exit codes: `0` success, `1` runtime or I/O error, `2` usage error (wrong flag or argument), `3` the request was valid but has no result (for example, no route exists). A project can use code 3 only where its text says so.
- A program that reads input accepts `-` or no file name as standard input.

**Data.** Do not commit large files. Put a small sample in `testdata/`. For a large data set, write a generator command or write the download steps in the `README.md`.

**README.md.** Each `README.md` must have four parts: how to build and run, the data structure you chose for each feature and the reason, the answers to the questions of the project, and a table of benchmark results with the machine description.

---

## Capstone 1: In-Memory Key-Value Store

**Overview.** Build a small server in the style of Redis. Clients connect over TCP and send one text command on each line. The server keeps all data in memory. It removes keys that expire, evicts keys when memory is full, and writes a snapshot to disk. The project connects a sharded hash map, a heap for expiry times, a cache policy, an ordered structure for sorted sets, and a file format.

**Modules used.** 8 (hash map), 9 (LRU and LFU), 14 (heap), 11 to 13 or 32 (sorted sets), 34 (`ShardedMap`).

**Where to put it.**

```text
capstone/kvstore/
  README.md
  cmd/kvstore/main.go     subcommands: serve, cli, bench
  server.go               TCP listener, one goroutine for each connection
  protocol.go             parse command lines, format replies
  store.go                sharded map, expiry heap, eviction
  zset.go                 sorted sets
  snapshot.go             write and load snapshots
  store_test.go, protocol_test.go, bench_test.go
```

**Command-line structure.**

```text
kvstore serve [flags]
  --addr string                  listen address (default ":6380")
  --shards int                   number of shards (default 16)
  --max-memory string            memory limit such as 64MB; 0 means no limit (default "0")
  --policy string                eviction policy: lru or lfu (default "lru")
  --snapshot string              snapshot file path; empty means no snapshot
  --snapshot-interval duration   write a snapshot at this interval; 0 means only on SAVE and on shutdown

kvstore cli [--addr :6380]
  Read command lines from standard input, send them to the server, print the replies.

kvstore bench [flags]
  --addr string        server address (default ":6380")
  --clients int        number of parallel connections (default 50)
  --duration duration  length of the run (default 10s)
  --keys int           size of the key space (default 100000)
  --read-ratio float   share of GET commands, from 0 to 1 (default 0.9)
  --value-size int     size of each value in bytes (default 64)
```

**Input: the protocol.** The protocol is text over TCP. A request is one line that ends with `\n`. The server also accepts `\r\n`. Command names are not case-sensitive. A key has no spaces. For `SET`, the value is the rest of the line after the key, so a value can contain spaces.

| Command | Meaning | Reply |
|---|---|---|
| `SET key value` | Store a value. Clears any expiry. | `OK` |
| `GET key` | Read a value. | `"value"` or `(nil)` |
| `DEL key [key ...]` | Delete keys. | `(integer) N`, the number of keys deleted |
| `EXPIRE key seconds` | Set a time to live. | `(integer) 1`, or `(integer) 0` if the key does not exist |
| `TTL key` | Read the remaining time to live. | `(integer) N`, `-1` for no expiry, `-2` if the key does not exist |
| `KEYS prefix*` | List the keys with a prefix, in sorted order. `*` alone lists all keys. | an array of keys |
| `ZADD key score member` | Add a member to a sorted set, or change its score. | `(integer) 1` for a new member, `(integer) 0` for an update |
| `ZREM key member` | Remove a member. | `(integer) 1` or `(integer) 0` |
| `ZSCORE key member` | Read a score. | `"score"` or `(nil)` |
| `ZRANK key member` | Read the position from 0, ordered by score and then by member. | `(integer) N` or `(nil)` |
| `ZRANGE key start stop` | List members by position. Both ends are included. A negative number counts from the end. | an array of members |
| `SAVE` | Write a snapshot now. | `OK` |
| `INFO` | Read server counters. | an array of `name:value` lines |
| `QUIT` | Close the connection. | `OK` |

**Output: the replies.** A reply is one or more lines. A string is quoted with `strconv.Quote`, so a newline inside a value cannot break the protocol. An array has one item on each line, written as `1) "a"`. An empty array is `(empty array)`. An error is `ERR <message>`. The messages for an unknown command, a wrong number of arguments, a value that is not a number, and a key of the wrong type must be different and must start with `ERR`. `INFO` must show `keys`, `memory_bytes`, `evictions`, `expired`, and `uptime_seconds`.

```text
> SET user:1 Ada Lovelace
OK
> GET user:1
"Ada Lovelace"
> EXPIRE user:1 30
(integer) 1
> TTL user:1
(integer) 29
> ZADD scores 90 ada
(integer) 1
> ZADD scores 75 bob
(integer) 1
> ZRANGE scores 0 -1
1) "bob"
2) "ada"
> GET missing
(nil)
> FOO
ERR unknown command 'FOO'
```

**Snapshot file.** The format is yours. It must have a version number in the header. It must store the absolute expiry time of each key, not the remaining time. Write to a temporary file and rename it, so a crash never leaves a half-written snapshot. The server loads the snapshot at start and skips keys that have already expired.

**Benchmark output.** `kvstore bench` prints these lines to standard output:

```text
clients=50 duration=10s read_ratio=0.90 value_size=64
ops=1523400 throughput=152340 ops/s
latency p50=0.21ms p95=0.64ms p99=1.30ms
errors=0
```

**Requirements.**

1. Support the commands `GET`, `SET`, `DEL`, `EXPIRE`, `TTL`, and `KEYS` with a prefix pattern.
2. Support sorted set commands with your skip list or your balanced tree.
3. Remove expired keys with your heap. A key that has expired must never be returned, even before the heap removes it.
4. Limit the memory use with your LRU cache or your LFU cache.
5. Use your sharded map for the main data store.
6. Write a snapshot of the data to a file. Load the snapshot when the server starts.
7. Measure the throughput with many clients.

Answer the questions that follow in the `README.md` file:

1. Which data structure did you use for each feature? Why?
2. What is the time complexity of each command?
3. Where is the main bottleneck under load? How did you find it?

---

## Capstone 2: Route Planner

**Overview.** Build a tool that finds routes on a real road network. It loads a large graph, answers shortest path queries with three algorithms, finds the nearest points of interest, and connects a set of places with the cheapest network. It runs as a command-line tool and as an HTTP service. The project shows how graph code behaves on real data: low degree, long paths, and hundreds of thousands of vertices.

**Modules used.** 14 (heap), 18 (DSU), 19 (graph), 21 (shortest paths), 22 (MST).

**Where to put it.**

```text
capstone/routeplanner/
  README.md
  cmd/routeplanner/main.go   subcommands: route, nearest, connect, serve, stats
  load.go                    read DIMACS files (and optional OSM XML)
  graph.go                   compact graph: arrays of offsets, targets, and weights
  route.go                   Dijkstra, bidirectional Dijkstra, A*
  poi.go                     points of interest and nearest search
  connect.go                 cheapest network for a set of points
  server.go                  HTTP handlers
  testdata/tiny.gr, tiny.co, tiny_poi.csv
```

**Command-line structure.**

```text
routeplanner route --graph FILE.gr --from ID --to ID [flags]
  --coords FILE.co                 coordinates (needed for astar)
  --algo dijkstra|bidir|astar      algorithm (default "dijkstra")
  --json                           print JSON

routeplanner nearest --graph FILE.gr --poi FILE.csv (--vertex ID | --x X --y Y) [flags]
  --coords FILE.co                 needed with --x and --y
  --k int                          number of results (default 5)
  --category string                only points of this category
  --json                           print JSON

routeplanner connect --graph FILE.gr (--points ID,ID,... | --points-file FILE) [--json]

routeplanner serve --graph FILE.gr [--coords FILE.co] [--poi FILE.csv] [--addr :8080]

routeplanner stats --graph FILE.gr
  Print the number of vertices and edges, the average degree, and the memory use.
```

**Input.**

- Graph file (DIMACS `.gr`). A line that starts with `c` is a comment. The line `p sp N M` gives the number of vertices and arcs. Each arc is `a U V W`: a directed edge from vertex `U` to vertex `V` with weight `W`. Vertices are numbered from 1.
- Coordinate file (DIMACS `.co`). Each vertex is `v ID X Y`.
- Points of interest (CSV with a header line): `id,name,category,vertex`.
- Optional: an OpenStreetMap extract in XML format (`.osm`), loaded with `--format osm`. Use the `<node>` elements and the `<way>` elements that have a `highway` tag. The weight of an edge is its length in meters. A way is two-way unless it has `oneway=yes`.
- A bad line is an error. Report the file name and the line number and exit with code 1.

**Output: route (text).** The first line is a summary. The second line is the list of vertices.

```text
algo=astar from=1 to=4821 distance=18342 hops=57 settled=1204 time=3.1ms
path: 1 17 204 ... 4821
```

**Output: route (JSON).**

```json
{"algo":"astar","from":1,"to":4821,"distance":18342,"hops":57,"settled":1204,"elapsed_ms":3.1,"path":[1,17,204,4821]}
```

If no route exists, print `no route` to standard error and exit with code 3. For `--json`, print `{"error":"no route"}` to standard output.

**Output: nearest (text).** The distance is the shortest path distance in the graph, not the straight-line distance.

```text
RANK  POI   NAME            CATEGORY  VERTEX  DISTANCE
1     12    Central Cafe    food      830     412
2     7     North Pharmacy  health    1190    655
```

**Output: connect (text).** The tool finds the shortest path between each pair of points. It builds a complete graph on the points with these distances and takes its minimum spanning tree. This gives a network whose cost is at most twice the cost of the best one (a 2-approximation of the Steiner tree).

```text
total_cost=5120
1 -> 5   cost=1800
5 -> 9   cost=3320
```

**HTTP interface.**

| Request | Success reply | Errors |
|---|---|---|
| `GET /route?from=1&to=4821&algo=astar` | `200` with the route JSON above | `400` bad input, `404` no route |
| `GET /nearest?vertex=830&k=5&category=food` | `200` with `{"vertex":830,"results":[{"poi":12,"name":"Central Cafe","vertex":830,"distance":412}]}` | `400` bad input |
| `POST /connect` with `{"points":[1,5,9]}` | `200` with `{"total_cost":5120,"edges":[{"from":1,"to":5,"cost":1800}]}` | `400` bad input |
| `GET /healthz` | `200` with `ok` | |

An error body is `{"error":"message"}`.

**Requirements.**

1. Load a road network from an OpenStreetMap extract or from the DIMACS data set.
2. Find the shortest route between two points with Dijkstra, bidirectional Dijkstra, and A*.
3. Find the k nearest points of interest to a location.
4. Find the cheapest network that connects a given set of locations.
5. Serve route requests over HTTP. Return the route as JSON.

Answer the questions that follow in the `README.md` file:

1. How much memory does your graph use for each vertex and each edge?
2. Which algorithm is fastest for long routes? For short routes? Why?
3. Which preprocessing step can make queries faster? What does it cost?

---

## Capstone 3: Autocomplete Service

**Overview.** Build an HTTP service that gives word suggestions while a user types. The service must answer in a few milliseconds, even for one-letter prefixes. It ranks words by how often they are used, accepts one spelling error, and learns from the choices of users without a rebuild.

**Modules used.** 14 (heap and `TopK`), 15 (`RadixTree`), 29 (`EditDistance`), 33 (`CountMinSketch`), 9 (cache).

**Where to put it.**

```text
capstone/autocomplete/
  README.md
  cmd/autocomplete/main.go   subcommands: serve, suggest, bench
  index.go                   load words, build the radix tree
  suggest.go                 top-k search, fuzzy search, ranking
  cache.go                   cache for frequent prefixes
  server.go                  HTTP handlers
  testdata/words.tsv, queries.txt
```

**Command-line structure.**

```text
autocomplete serve --words FILE.tsv [flags]
  --addr string        listen address (default ":8081")
  --k int              default number of suggestions (default 10)
  --cache-size int     number of cached prefixes (default 10000)
  --max-edits int      spelling errors allowed, 0 or 1 (default 1)

autocomplete suggest --words FILE.tsv --prefix TEXT [--k 10] [--fuzzy] [--json]
  Answer one query and exit. Use it for tests and for scripts.

autocomplete bench --addr URL --queries FILE [flags]
  --concurrency int    number of parallel clients (default 16)
  --duration duration  length of the run (default 10s)
```

**Input.**

- Word list: a UTF-8 file with one entry on each line, `word<TAB>count`. The count is a positive integer. Blank lines and lines that start with `#` are skipped. A word that appears twice gets the sum of its counts. A bad line is an error with its line number.
- Query file for `bench`: one prefix on each line.

**Output: suggest (text).**

```text
PREFIX "pre"  k=3
1  press     9210  exact
2  present   8870  exact
3  prefer    4120  exact
```

**HTTP interface.**

| Request | Reply |
|---|---|
| `GET /suggest?q=pre&k=10&fuzzy=true` | `200` with the JSON below |
| `POST /select` with `{"word":"press"}` | `204`. Records that a user chose the word. |
| `GET /stats` | `200` with counters: `words`, `cache_hits`, `cache_misses`, `selections`, `memory_bytes` |
| `GET /healthz` | `200` with `ok` |

```json
{"query":"pre","k":10,"cached":false,"took_us":182,
 "suggestions":[{"word":"press","count":9210,"score":9210,"match":"exact"}]}
```

The field `match` is `exact` for a word that starts with the prefix. It is `fuzzy` for a word that is found with one spelling error. An exact match always comes before a fuzzy match. An empty `q` returns the top `k` words of the whole list. A `k` that is not a number from 1 to 100 gives `400` with `{"error":"..."}`.

**Output: bench.**

```text
concurrency=16 duration=10s
requests=412300 throughput=41230 req/s
latency p50=0.18ms p95=0.52ms p99=1.10ms
errors=0
```

**Requirements.**

1. Load a word list with frequencies.
2. Store the words in your radix tree.
3. Return the k most frequent words for a prefix. Use your heap.
4. Accept spelling errors of one edit. Use your edit distance function.
5. Count the frequency of queries with your count-min sketch. Update the ranking from these counts.
6. Add a cache for frequent prefixes.
7. Measure the latency at the 50th, 95th, and 99th percentiles.

Answer the questions that follow in the `README.md` file:

1. How did you keep the latency low for short prefixes?
2. How does the service update the ranking without a full rebuild?
3. How much memory does the service use for one million words?

---

## Capstone 4: Log Analytics Tool

**Overview.** Build a command-line tool that reads large log files and answers questions about them: the most frequent paths, the number of distinct users, the 95th percentile of latency in each time window, and the number of errors between two times. The tool must handle files larger than memory. It offers an exact mode and an approximate mode that uses little memory, and the README shows the trade-off.

**Modules used.** 6 (deque), 14 (heap), 17 (Fenwick tree), 24 (external sort), 26 (sliding window), 33 (`CountMinSketch`, `HyperLogLog`).

**Where to put it.**

```text
capstone/logstat/
  README.md
  cmd/logstat/main.go    subcommands: top, uniq, window, range, sort, summary
  parse.go               parse one log line
  top.go                 exact and approximate top-k
  uniq.go                exact and approximate distinct count
  window.go              sliding window metrics
  rangeq.go              time range counts
  extsort.go             external merge sort by time
  testdata/sample.log
```

**Command-line structure.**

```text
logstat <command> [flags] [FILE ...]
  Read the files in order. With no file, or with "-", read standard input.

Global flags
  --json        print JSON
  --strict      stop with exit code 1 at the first malformed line (default: skip and count it)

logstat top --field NAME [--k 10] [--mode exact|approx]
logstat uniq --field NAME [--mode exact|approx]
logstat window --metric count|max|p95|p99 --size 5m [--step 1m] [--field NAME]
logstat range --from TIME --to TIME [--level LEVEL] [--service NAME]
logstat sort --out FILE [--mem-limit 64MB]
logstat summary
```

**Input: the log format.** Each line is a UTC time in RFC 3339 format, a level, a service name, and then any number of `key=value` fields. A value that has spaces is in double quotes.

```text
2026-03-01T12:00:03Z INFO api latency_ms=42 status=200 path=/users/1 user=u123
2026-03-01T12:00:04Z ERROR api latency_ms=950 status=500 path=/orders user=u981 msg="db timeout"
```

`--field` names a `key=value` field, or one of the names `level` and `service`. `--metric p95` and `--metric max` need a numeric `--field`, for example `latency_ms`. A line that does not match the format is malformed. The tool prints `skipped N malformed lines` to standard error at the end of the run.

**Output: top.**

```text
RANK  VALUE      COUNT
1     /users     10432
2     /orders    8120
```

In approximate mode, each count has a `~` in front of it, and a footer line gives the error bound, for example `error <= 0.1% of 5000000 lines, confidence 99%`. JSON: `{"field":"path","mode":"exact","results":[{"value":"/users","count":10432}]}`.

**Output: uniq.**

```text
distinct(user)=48213
```

In approximate mode: `distinct(user)~48390 (standard error 0.8%)`. JSON: `{"field":"user","mode":"approx","distinct":48390}`.

**Output: window.** One line for each window. A window `[start, end)` that has no lines is skipped for `max`, `p95`, and `p99`, and is printed with the value 0 for `count`.

```text
WINDOW_START          WINDOW_END            VALUE
2026-03-01T12:00:00Z  2026-03-01T12:05:00Z  118
2026-03-01T12:01:00Z  2026-03-01T12:06:00Z  131
```

**Output: range.** The tool counts the lines in the half-open time range `[from, to)`. The answer is exact at minute boundaries. The tool rounds each time down to the minute and says so on standard error. It prints one number, `errors=1204`, or in JSON `{"from":"...","to":"...","count":1204}`.

**Output: sort.** The tool writes the lines sorted by time to `--out`. Lines with equal times stay in their input order (a stable sort). It prints one line to standard output: `sorted 12000000 lines in 8.2s, peak memory 61MB, 14 runs`.

**Output: summary.** The number of lines, the first and last time, the lines for each level, and the lines for each service.

**Requirements.**

1. Parse a log line without allocating a new string for each field, where possible.
2. `top` in exact mode uses a map and a heap. In approximate mode it uses a `CountMinSketch` and a heap of candidates.
3. `uniq` in approximate mode uses a `HyperLogLog`.
4. `window` supports counts, the maximum with a monotonic deque, and exact percentiles with a Fenwick tree or a balanced tree over latency buckets.
5. `range` builds a Fenwick tree over one-minute buckets in one pass and answers each query in O(log n).
6. `sort` sorts a file that is larger than `--mem-limit`. Use your external merge sort.
7. Generate a test log of 10,000,000 lines with a generator command or a test helper, and measure each command.

Answer the questions that follow in the `README.md` file:

1. How far are the approximate results from the exact results? Show the numbers for three input sizes.
2. How much memory does each mode use for one million distinct values?
3. Which command is limited by the speed of the parser, and which by the data structure? How did you find out?

---

## Capstone 5: Full-Text Search Engine

**Overview.** Build a search engine for a folder of text files. The `index` command reads the files and writes an inverted index: for each word, the list of documents that contain it and the positions in them. The `query` command and the HTTP service search the index and rank the results. The project connects text processing, compact data structures for lists of document numbers, and ranking.

**Modules used.** 8 (hash map), 14 (heap), 15 (trie), 24 (sorting), 29 (`EditDistance`), 30 (`AhoCorasick`), 31 (`BitSet` and compressed bitmap).

**Where to put it.**

```text
capstone/minisearch/
  README.md
  cmd/minisearch/main.go   subcommands: index, query, serve, stats
  tokenize.go              split text into terms
  index.go                 build the inverted index, write and read the index file
  postings.go              posting lists and set operations
  query.go                 parse and run a query
  rank.go                  BM25 scoring and top-k
  snippet.go               snippets with highlighted terms
  server.go                HTTP handlers
  testdata/docs/*.txt
```

**Command-line structure.**

```text
minisearch index --dir DIR --out FILE [flags]
  --ext string         file extensions to read, comma separated (default ".txt,.md")
  --stopwords FILE     file with one stop word on each line (default: none)

minisearch query --index FILE [flags] QUERY...
  --k int              number of results (default 10)
  --json               print JSON

minisearch serve --index FILE [--addr :8082]

minisearch stats --index FILE
  Print the number of documents, the number of terms, the number of postings, and the file size.
```

**Input.**

- Documents: UTF-8 text files in the folder `--dir`, including subfolders. The document name is the path relative to `--dir`. A file that is not valid UTF-8 is skipped with a warning.
- Tokens: convert the text to lower case and split it on every character that is not a letter or a digit (use `unicode`). A stop word is not indexed.
- Query language: words are joined with AND. `a OR b` means either word. `-word` means the word must not appear. `"two words"` is a phrase: the words must be next to each other in this order. `pre*` matches every term that starts with `pre`.
- The index file: your own format, in one file, with a version number in the header. The `query` command must not read the documents.

**Output: query (text).** One block for each result. The first line has the rank, the score, and the document. The second line is a snippet with each matched term between `**`.

```text
1  7.31  docs/go/slices.md
   ...use **append** to grow a **slice** by one element...
2  5.02  docs/go/maps.md
   ...a **slice** cannot be a map key...
```

If there is no result, print `no results` to standard error and exit with code 3. If a query term is not in the index, add the line `did you mean: slice` with the closest term (edit distance 1 or 2).

**Output: query (JSON).**

```json
{"query":"append slice","total":2,"suggestion":"",
 "results":[{"doc":"docs/go/slices.md","score":7.31,"snippet":"...use **append** to grow a **slice**..."}]}
```

**HTTP interface.** `GET /search?q=append+slice&k=10` replies with the JSON above. A missing or empty `q` gives `400` with `{"error":"..."}`. `GET /healthz` replies `ok`.

**Ranking.** Use BM25 with `k1 = 1.2` and `b = 0.75`. The score of a document is the sum of the term scores. Each term score is `idf * tf * (k1 + 1) / (tf + k1 * (1 - b + b * dl / avgdl))`, where `idf = ln(1 + (N - n + 0.5) / (n + 0.5))`. Here `N` is the number of documents, `n` is the number of documents that contain the term, `tf` is the number of times the term appears in the document, `dl` is the length of the document, and `avgdl` is the average length. Break ties by the document name. Keep the best `k` documents with a heap.

**Requirements.**

1. Build an inverted index with positions, so that phrase queries work.
2. Keep the term dictionary in your trie or radix tree, so that `pre*` queries work.
3. Store the lists of document numbers in a compact form. Use your `BitSet`, your compressed bitmap, or delta-encoded integers. Compare at least two.
4. Run AND, OR, and NOT with set operations on the posting lists.
5. Rank with BM25. Return the top `k` with a heap, not a full sort.
6. Create the snippets with your `AhoCorasick` type, so that all matched terms are highlighted in one pass.
7. Suggest a corrected term with your edit distance function.

Answer the questions that follow in the `README.md` file:

1. Which posting list format uses the least memory for common words? For rare words?
2. What is the cost of a phrase query compared with an AND query?
3. How large is the index compared with the original text? Where is most of the space used?

---

## Capstone 6: API Gateway with Rate Limiting

**Overview.** Build an HTTP gateway that stands in front of backend servers. It routes each request by its path, limits the request rate of each client, caches answers, and spreads the load over several backends. A gateway is a good test for a data structure because every request touches it, so the structures must be fast and safe for many goroutines.

**Modules used.** 8 (consistent hash ring), 9 (LRU cache), 15 (router), 26 (rate limiters), 33 (Bloom filter and `HyperLogLog`), 34 (concurrent structures).

**Where to put it.**

```text
capstone/gateway/
  README.md
  cmd/gateway/main.go    subcommands: serve, check, fake-upstream, loadtest
  config.go              read and check the configuration
  router.go              route table on your radix tree
  limiter.go             rate limiters for each route and client
  cache.go               response cache
  balancer.go            round robin and consistent hash
  blocklist.go           Bloom filter blocklist
  metrics.go             counters and latency percentiles
  proxy.go               the handler that connects everything
  testdata/gateway.json
```

**Command-line structure.**

```text
gateway serve --config FILE.json [--addr :8080]
  Start the gateway. A value in --addr replaces "listen" in the file.

gateway check --config FILE.json
  Check the file. Print "ok" and exit 0, or print each problem and exit 2.

gateway fake-upstream [--addr :9001] [--delay 5ms] [--fail-rate 0]
  A test backend. It replies with its address and the request path. Use it in tests and in loadtest.

gateway loadtest --url URL [flags]
  --clients int        parallel clients (default 100)
  --duration duration  length of the run (default 10s)
  --key-count int      number of different client keys (default 1000)
```

**Input: the configuration file.**

```json
{
  "listen": ":8080",
  "client_key_header": "X-API-Key",
  "blocklist": ["stolen-key-1", "stolen-key-2"],
  "routes": [
    {
      "pattern": "/api/users/:id",
      "methods": ["GET", "PUT"],
      "upstreams": ["http://127.0.0.1:9001", "http://127.0.0.1:9002"],
      "balance": "hash",
      "rate_limit": {"limit": 100, "window": "1s", "algo": "counter"},
      "cache_ttl": "30s"
    }
  ]
}
```

- `pattern` uses `:name` for one path segment and `*rest` for the end of the path.
- `balance` is `round_robin` or `hash`. With `hash`, the same client key always goes to the same upstream while the upstream list does not change.
- `algo` is `log` or `counter`, as in Module 26.
- The client key is the value of `client_key_header`. If the header is missing, use the client IP address.
- `check` reports: a duplicate pattern, a pattern that conflicts with another one, an empty upstream list, a bad duration, and an unknown algorithm.

**Output: responses.**

| Case | Status | Headers and body |
|---|---|---|
| Normal request | the upstream status | `X-Upstream: <address>`, `X-Cache: HIT` or `MISS`, `X-RateLimit-Limit`, `X-RateLimit-Remaining` |
| Client over the limit | `429` | `Retry-After: <seconds>`, body `{"error":"rate limit exceeded","retry_after_ms":340}` |
| Key in the blocklist | `403` | body `{"error":"blocked"}` |
| No route for the path | `404` | body `{"error":"no route"}` |
| Method not allowed on the route | `405` | `Allow: GET, PUT` |
| Upstream down or too slow | `502` | body `{"error":"upstream unavailable"}` |

Only `GET` responses with status `200` are cached. The cache key is the method, the path, and the query string.

**Output: metrics.** `GET /_gateway/metrics` replies with JSON:

```json
{"requests":120450,"rate_limited":3120,"blocked":12,"cache_hits":50210,"cache_misses":8001,
 "distinct_clients":987,"latency_ms":{"p50":1.2,"p95":4.8,"p99":9.5},
 "routes":{"/api/users/:id":{"requests":120450,"rate_limited":3120}}}
```

`distinct_clients` uses your `HyperLogLog`, so the memory does not grow with the number of clients.

**Output: loadtest.**

```text
clients=100 duration=10s key_count=1000
requests=812000 throughput=81200 req/s
status 200=790120 429=21400 502=480
latency p50=1.1ms p95=4.9ms p99=11.0ms
```

**Requirements.**

1. Build the route table on your radix tree. Support `:name` and `*rest`.
2. Limit the rate for each route and each client key with your sliding window log or your sliding window counter. Make the limiters safe for many goroutines. Remove the state of clients that have been idle for a long time.
3. Keep a response cache with your concurrent LRU cache.
4. Spread the load over the upstreams with a round robin and with your consistent hash ring. When an upstream fails, remove it for a short time and retry on another one.
5. Check the blocklist with your Bloom filter before any other work. Explain what happens on a false positive and how you handle it.
6. Count the distinct clients with your `HyperLogLog` and report the latency percentiles.
7. Run `go test -race` on all the packages of the project without a warning.

Answer the questions that follow in the `README.md` file:

1. What is the cost of the limiter for each request, and how much memory does it use for 1,000,000 clients?
2. What happens to the hit ratio of the cache and to the load on the upstreams when one upstream is removed, with round robin and with the hash ring?
3. A Bloom filter can give a false positive. What is the effect on a real client, and how can you reduce it?

---

## Capstone 7: Order Book Matching Engine

**Overview.** Build the core of a stock exchange for one instrument. Orders arrive one by one. The engine keeps a book of waiting buy and sell orders and matches new orders against it, with the rule price first and then time. The project needs an ordered structure for the prices, a list for each price that gives first-in first-out order, and a map that finds an order by its number. A cancel must be fast.

**Modules used.** 2 (doubly linked list), 8 (hash map), 12 or 13 (AVL or red-black tree).

**Where to put it.**

```text
capstone/orderbook/
  README.md
  cmd/orderbook/main.go   subcommands: replay, gen, bench
  book.go                 the order book: price levels, orders, best price
  match.go                matching rules
  parse.go                read commands
  events.go               format events
  gen.go                  generate random order streams
  testdata/session1.in, session1.out
```

**Command-line structure.**

```text
orderbook replay [flags] [FILE]
  Read commands from FILE or standard input. Write events.
  --out FILE        write events to FILE (default: standard output)
  --depth int       print this many price levels on each side at the end (default 5; 0 prints none)
  --json            write each event as one JSON object on a line

orderbook gen [flags]
  Write a random but valid command stream to standard output.
  --orders int         number of commands (default 100000)
  --seed int           random seed (default 1)
  --cancel-ratio float share of cancel commands (default 0.2)
  --mid int            middle price in ticks (default 10000)
  --spread int         spread of prices around the middle (default 50)

orderbook bench [--orders 1000000] [--seed 1]
  Generate a stream in memory, replay it, and print the throughput.
```

**Input: commands.** One command on each line, with comma-separated fields. Prices and quantities are positive integers. A price is a whole number of ticks, never a floating point number. An order number is a positive integer and must be unique. The order of the lines is the order of time.

| Command | Meaning |
|---|---|
| `LIMIT,id,BUY\|SELL,price,qty` | A limit order. It trades while a better or equal price exists. The rest waits in the book. |
| `MARKET,id,BUY\|SELL,qty` | It trades at any price. The rest, if any, is canceled. |
| `CANCEL,id` | Remove a waiting order. |
| `AMEND,id,new_qty` | Change the quantity of a waiting order. A lower quantity keeps the place of the order in the queue. A higher quantity moves the order to the end of the queue for its price. |

**Matching rules.**

- A buy order matches the lowest sell price first. A sell order matches the highest buy price first.
- Orders with the same price are matched in the order they arrived (price-time priority).
- A trade happens at the price of the waiting order (the maker), not at the price of the new order (the taker).
- An order that is fully filled leaves the book. A partly filled order stays with the quantity that is left, and it keeps its place.

**Output: events.** The engine writes one line for each event, in order.

| Event | Meaning |
|---|---|
| `ACK,id` | The order was accepted. |
| `TRADE,taker_id,maker_id,price,qty` | A trade. |
| `CANCELED,id,remaining_qty` | The order was canceled, or the rest of a market order was dropped. |
| `AMENDED,id,new_qty` | The quantity was changed. |
| `REJECT,id,reason` | The command was refused. The reasons are `duplicate_id`, `unknown_id`, `bad_qty`, and `bad_price`. |

At the end, `replay` prints the book for `--depth` levels: first the sell side, with the highest price at the top, and then the buy side. Each line is `BOOK,ASK|BID,price,total_qty`. With `--json`, an event is an object such as `{"event":"TRADE","taker":3,"maker":1,"price":100,"qty":10}`.

Example input:

```text
LIMIT,1,SELL,100,10
LIMIT,2,SELL,101,5
LIMIT,3,BUY,100,4
LIMIT,4,BUY,101,20
CANCEL,2
CANCEL,9
```

Example output (`--depth 2`):

```text
ACK,1
ACK,2
ACK,3
TRADE,3,1,100,4
ACK,4
TRADE,4,1,100,6
TRADE,4,2,101,5
REJECT,2,unknown_id
REJECT,9,unknown_id
BOOK,BID,101,9
```

In this example, order 4 trades 6 against order 1 and 5 against order 2. Its remaining quantity of 9 waits in the book at the price 101. The sell side is empty, so it prints no line. The `CANCEL,2` command arrives after order 2 is fully filled, so it is refused as `unknown_id`. The same is true for order 9, which never existed. The book prints only the levels that exist. Write your own session files in `testdata/` and compare the output line by line.

**Requirements.**

1. Keep the price levels in your AVL or red-black tree. Find the best price in O(log P), or in O(1) with a cached pointer.
2. Keep the orders of one price in your doubly linked list, so that cancel is O(1) after you find the order.
3. Find an order by its number with your hash map.
4. Remove a price level when its last order leaves.
5. Write a property test: after any random stream, the total quantity in each level equals the sum of its orders, the best bid is lower than the best ask, and no order number appears twice.
6. Compare the engine with a simple version that keeps each side in a sorted slice. Measure at 100,000 and at 1,000,000 commands.

Answer the questions that follow in the `README.md` file:

1. What is the time complexity of each command?
2. Why is a doubly linked list a better choice than a slice for the orders at one price?
3. How many orders per second does the engine process? Which operation takes the most time?

---

## Capstone 8: Mini Version Control System

**Overview.** Build a small version control system in the style of Git. It stores snapshots of a folder, records the history as a graph of commits, shows differences between versions, and merges two branches with a three-way merge. The project uses hashing for storage, graph algorithms for history, and the longest common subsequence for diff and merge.

**Modules used.** 8 (hash map), 15 (trie), 19 (graph, BFS), 20 (topological sort), 29 (`LCS` and diff).

**Where to put it.**

```text
capstone/minivcs/
  README.md
  cmd/minivcs/main.go   subcommands: init, add, commit, log, diff, branch, checkout, merge, status
  store.go              content-addressed object store
  commit.go             commit objects and the history graph
  index.go              the staging area
  diff.go               line diff and unified output
  merge.go              merge base and three-way merge
  refs.go               branches and HEAD
  idprefix.go           abbreviated object ids on a trie
  testdata/
```

**Command-line structure.**

```text
minivcs init
  Create the folder .minivcs in the current folder.

minivcs add PATH...
  Add files, or all files in a folder, to the staging area.

minivcs commit -m MESSAGE
  Save the staged files as a new commit on the current branch.

minivcs status
  Show staged, changed, and new files.

minivcs log [--oneline] [--graph]
  Show the history of the current branch, newest first.

minivcs diff [REV [REV]]
  No revision: compare the working folder with the staging area.
  One revision: compare the working folder with that commit.
  Two revisions: compare the two commits.

minivcs branch [NAME]
  No name: list the branches. With a name: create a branch at the current commit.

minivcs checkout NAME
  Switch to a branch and write its files into the working folder.

minivcs merge NAME
  Merge the branch NAME into the current branch.
```

**Input.**

- The working folder: ordinary text files. A binary file (a file with a zero byte) is stored, but `diff` and `merge` report `binary file` and do not compare it.
- A revision is a branch name, `HEAD`, or an object id. An object id can be abbreviated to at least 4 characters. If the prefix is not unique, the command fails with `ambiguous id` and lists the matches.
- The message of a commit is the text after `-m`. An empty message is an error (exit code 2).

**Storage layout.**

```text
.minivcs/
  HEAD                       "ref: refs/heads/main"
  index                      the staging area: one line "path<TAB>blob_id" for each file
  objects/<sha256 hex>       blobs and commits, named by the hash of their content
  refs/heads/<branch>        one commit id on one line
```

A blob is the content of a file. A commit is a text file:

```text
parent <commit_id>        (zero, one, or two lines)
time <unix seconds>
files <count>
<path><TAB><blob_id>      (one line for each file, sorted by path)

<message>
```

Use `crypto/sha256` from the standard library. The id of an object is the SHA-256 hash of its bytes. Two equal files are stored once.

**Output: commit and status.**

```text
[main 3fa9c1e] Add parser
 2 files changed
```

```text
On branch main
Staged:   cmd/main.go
Modified: parse.go
New:      notes.txt
```

**Output: log.** Each commit has the full id, the time in UTC, and the message.

```text
commit 3fa9c1e84b0d...  (HEAD -> main)
time   2026-03-01T12:00:03Z

    Add parser
```

`--oneline` prints `3fa9c1e Add parser`. `--graph` adds a drawing of the branches with `*`, `|`, `/`, and `\`. Order the commits so that a commit always comes before its parents (topological order, newest first).

**Output: diff.** Use the unified format, the same as `diff -u`.

```text
--- a/parse.go
+++ b/parse.go
@@ -10,3 +10,4 @@
 func Parse(s string) int {
-	return 0
+	n, _ := strconv.Atoi(s)
+	return n
 }
```

If nothing differs, `diff` prints nothing and exits with code 0.

**Output: merge.**

- If the current commit is an ancestor of the other one, move the branch forward (a fast-forward). Print `Fast-forward`.
- Otherwise, find the merge base: the nearest common ancestor of the two commits. Merge each file with a three-way merge. If it succeeds, create a merge commit with two parents and print `Merge made by three-way merge`.
- If two changes touch the same lines, write the file with conflict markers, do not commit, print `CONFLICT in <path>` for each file, and exit with code 3.

```text
<<<<<<< HEAD
the line on the current branch
=======
the line on the other branch
>>>>>>> feature
```

**Requirements.**

1. Store files in a content-addressed store. Check that an equal file is stored once.
2. Keep the history as a graph of commits. A commit has zero, one, or two parents. Find the ancestors with a BFS and print the log in topological order.
3. Find the merge base of two commits with graph code. Explain what happens when there is more than one best common ancestor.
4. Compute the line diff with your `LCS` or Myers code. Print the unified format with 3 lines of context.
5. Merge three versions of a file line by line. Report each conflict.
6. Resolve abbreviated ids with your trie.
7. Write an integration test that runs a full session in a temporary folder: init, add, commit, branch, change, merge, and a conflict.

Answer the questions that follow in the `README.md` file:

1. How much disk space do 100 small commits of the same large file use? What would a better storage design change?
2. What is the time complexity of finding the merge base and of the diff? Where is the memory limit?
3. Why does the hash of a commit change when its parent changes, and what does this give you?
