# 8. Phase 6: Advanced Data Structures

## Module 32: Skip List

**Objective:** Implement a probabilistic ordered structure.

**Go files:**

- Implementation: [`ds/skiplist/skiplist.go`](../ds/skiplist/skiplist.go)
- Tests: [`ds/skiplist/skiplist_test.go`](../ds/skiplist/skiplist_test.go)
- LeetCode solutions: [`problems/m32/`](../problems/m32/), with notes in [`README.md`](../problems/m32/README.md)

### Part A: Implementation

Implement a generic type `SkipList[K, V]` in the package `ds/skiplist`. It must satisfy the `OrderedMap[K, V]` interface from Module 12.

Implement the operations that follow:

1. `Insert`, `Get`, `Delete`, and `Contains`.
2. `Min`, `Max`, `Floor`, and `Ceiling`.
3. `Range`: return an iterator over a range of keys.
4. `Rank` and `Select` in O(log n) expected time.
5. A configurable maximum level and level probability.
6. A random source that a test can replace with a fixed seed.
7. `String`: print all levels of the list.

### Part B: Tests and Benchmarks

1. Write a fuzz test that compares the skip list to a sorted slice.
2. Test with a fixed random seed so that the structure is the same in each run.
3. Measure the average number of levels per node. Compare it with the expected value.
4. Benchmark `SkipList[K, V]` against `AVL[K, V]` and `RBTree[K, V]`.

### Part C: Design Questions

1. What is the expected height of a skip list with n nodes?
2. Why is a skip list easier to make safe for concurrent use than a balanced tree?
3. Which databases use a skip list? For which part of the database?
4. What happens to the speed if the random source is not random?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 2336 | Smallest Number in Infinite Set | Medium |  | [`p2336.go`](../problems/m32/p2336.go) |
| 2 | 1845 | Seat Reservation Manager | Medium |  | [`p1845.go`](../problems/m32/p1845.go) |
| 3 | 2349 | Design a Number Container System | Medium |  | [`p2349.go`](../problems/m32/p2349.go) |
| 4 | 729 | My Calendar I | Medium | Solve it again with your skip list. | [`p729.go`](../problems/m32/p729.go) |
| 5 | 2034 | Stock Price Fluctuation | Medium | Solve it again with your skip list. | [`p2034.go`](../problems/m32/p2034.go) |
| 6 | 1206 | Design Skiplist | Hard |  | [`p1206.go`](../problems/m32/p1206.go) |
| 7 | 220 | Contains Duplicate III | Hard | Solve it again with your skip list. | [`p220.go`](../problems/m32/p220.go) |
| 8 | 480 | Sliding Window Median | Hard | Solve it again with your skip list. | [`p480.go`](../problems/m32/p480.go) |

### Part E: Stretch Challenge

Implement a skip list that is safe for concurrent use. Use one lock for each node or use atomic operations. Measure the throughput with many goroutines.

**Why it matters:** A skip list suits concurrency better than a balanced tree because an update touches only a few nodes and needs no global rotation.

**Approach:**

1. Baseline: wrap your skip list with a `sync.RWMutex`.
2. Better version, the lazy skip list: find the predecessors and successors without any lock. Lock the predecessors from the bottom level up. Check that no predecessor is marked and that `pred.next[level] == succ`. If the check fails, release and retry. Then link the node and set a `fullyLinked` flag.
3. `Remove` first marks the node (a logical delete) and then unlinks it. `Contains` takes no lock. A node counts as present only if it is `fullyLinked` and not marked.
4. Put a lock in each node. Always acquire locks in the same order to avoid deadlock.

**Measure and verify:**

- Throughput for 1, 4, 16, and 64 goroutines with 90% reads and 10% writes, and with 50% and 50%. Compare with the `RWMutex` baseline.
- A stress test where each goroutine owns a range of keys. Check the final contents of the list.
- A clean run of `go test -race`.

**Where to put it:** `stretch/m32/`

---

## Module 33: Bloom Filter and Probabilistic Structures

**Objective:** Implement structures that give approximate answers with small memory.

**Go files:**

- Implementation: [`ds/probabilistic/probabilistic.go`](../ds/probabilistic/probabilistic.go)
- Tests: [`ds/probabilistic/probabilistic_test.go`](../ds/probabilistic/probabilistic_test.go)
- LeetCode solutions: [`problems/m33/`](../problems/m33/), with notes in [`README.md`](../problems/m33/README.md)

### Part A: Implementation

Implement the types that follow in the package `ds/probabilistic`.

1. `BloomFilter`: support `Add` and `MayContain`. The constructor must accept the expected number of items and the target false positive rate.
2. `CountingBloomFilter`: a Bloom filter that also supports `Remove`.
3. `CountMinSketch`: estimate the frequency of each item in a stream.
4. `HyperLogLog`: estimate the number of distinct items in a stream.
5. `ReservoirSampler[T]`: keep a uniform random sample of k items from a stream.

Use your `BitSet` from Module 31 in `BloomFilter`.

### Part B: Tests and Benchmarks

1. Measure the real false positive rate of `BloomFilter`. Compare it with the target rate.
2. Test that `BloomFilter` never gives a false negative.
3. Measure the error of `CountMinSketch` and `HyperLogLog` against exact counts.
4. Test that `ReservoirSampler[T]` gives each item an equal probability. Use a statistical test.
5. Benchmark `BloomFilter` against a `map[string]struct{}` for memory and speed.

### Part C: Design Questions

1. How do you calculate the best number of hash functions for a Bloom filter?
2. Why can a normal Bloom filter not remove an item?
3. Why does a `CountMinSketch` never under-estimate a frequency?
4. Name three real systems that use a Bloom filter.

### Part D: LeetCode Problems

LeetCode has no direct problem for these structures. For each problem, add a Bloom filter as a pre-check before the exact check. Measure the effect.

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 217 | Contains Duplicate | Easy |  | [`p217.go`](../problems/m33/p217.go) |
| 2 | 219 | Contains Duplicate II | Easy |  | [`p219.go`](../problems/m33/p219.go) |
| 3 | 349 | Intersection of Two Arrays | Easy |  | [`p349.go`](../problems/m33/p349.go) |
| 4 | 771 | Jewels and Stones | Easy |  | [`p771.go`](../problems/m33/p771.go) |
| 5 | 929 | Unique Email Addresses | Easy |  | [`p929.go`](../problems/m33/p929.go) |
| 6 | 187 | Repeated DNA Sequences | Medium | Solve it again with a Bloom filter. | [`p187.go`](../problems/m33/p187.go) |
| 7 | 535 | Encode and Decode TinyURL | Medium |  | [`p535.go`](../problems/m33/p535.go) |
| 8 | 1980 | Find Unique Binary String | Medium |  | [`p1980.go`](../problems/m33/p1980.go) |

### Part E: Stretch Challenge

Implement a cuckoo filter. Compare its memory use, its false positive rate, and its speed with your `CountingBloomFilter`.

**Why it matters:** A Bloom filter cannot delete items. A counting Bloom filter can, but it costs 4 times or more in space. A cuckoo filter supports delete at a lower cost.

**Approach:**

1. Use a table of buckets with 4 slots each. A slot holds a fingerprint of 8 or 16 bits. Keep the number of buckets a power of two.
2. Partial-key hashing: `i1 = hash(x)`, `fp = fingerprint(x)`, `i2 = i1 XOR hash(fp)`. You can compute the other bucket of a stored item from its fingerprint and one bucket.
3. `Insert`: use a free slot in `i1` or `i2`. If both buckets are full, take a random item out of one bucket, put the new item there, and move the old item to its other bucket. Repeat up to 500 times. Then report that the filter is full.
4. `Contains` checks two buckets. `Delete` removes one matching fingerprint. Say in the documentation that you may delete only items that you inserted.

**Measure and verify:**

- Memory in bits for each item, at a false positive rate of about 1%, for both filters.
- Measured false positive rate with 1,000,000 items that are not in the set.
- Maximum load factor before `Insert` fails, and time for `Insert`, `Contains`, and `Delete`.
- A note on what happens when you insert the same item many times.

**Where to put it:** `stretch/m33/`

---

## Module 34: Concurrent Data Structures

**Objective:** Make data structures safe for concurrent use and measure the cost.

**Go files:**

- Implementation: [`ds/concurrent/concurrent.go`](../ds/concurrent/concurrent.go)
- Tests: [`ds/concurrent/concurrent_test.go`](../ds/concurrent/concurrent_test.go)
- LeetCode solutions: [`problems/m34/`](../problems/m34/), with notes in [`README.md`](../problems/m34/README.md)

### Part A: Implementation

Implement the types that follow in the package `ds/concurrent`.

1. `SyncQueue[T]`: a queue with a mutex.
2. `LockFreeQueue[T]`: the Michael-Scott queue with `sync/atomic`.
3. `ShardedMap[K, V]`: a map with a configurable number of shards. Each shard must have its own `sync.RWMutex`.
4. `ConcurrentLRU[K, V]`: a sharded version of your LRU cache from Module 9.
5. `WorkerPool`: run tasks on a fixed number of goroutines. Support cancellation with `context.Context`.
6. `ParallelBFS`: a BFS on your `Graph[V]` that processes each level with many goroutines.
7. `Pipeline`: connect stages with channels. Each stage must stop when the context is canceled.

### Part B: Tests and Benchmarks

1. Run all tests with the race detector.
2. Write stress tests with many goroutines. Check that no value is lost and no value appears two times.
3. Test that `WorkerPool` and `Pipeline` stop all goroutines after a cancel. Check for goroutine leaks.
4. Benchmark each type with 1, 2, 4, 8, 16, and 64 goroutines.
5. Compare `ShardedMap[K, V]` with `sync.Map` for read-heavy and write-heavy workloads.

### Part C: Design Questions

1. When is `sync.Map` a better choice than a map with a mutex?
2. What is false sharing? How can it slow your `ShardedMap[K, V]`?
3. Why does the Go memory model matter for lock-free structures?
4. When is a channel a better choice than a mutex? When is it worse?
5. How do you find a goroutine leak in a test?

### Part D: LeetCode Problems

LeetCode does not accept Go for concurrency problems. Solve each problem in Go on your computer. Write a test that runs it many times with the race detector.

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 1114 | Print in Order | Easy |  | [`p1114.go`](../problems/m34/p1114.go) |
| 2 | 1279 | Traffic Light Controlled Intersection | Easy | Premium | [`p1279.go`](../problems/m34/p1279.go) |
| 3 | 1115 | Print FooBar Alternately | Medium |  | [`p1115.go`](../problems/m34/p1115.go) |
| 4 | 1116 | Print Zero Even Odd | Medium |  | [`p1116.go`](../problems/m34/p1116.go) |
| 5 | 1117 | Building H2O | Medium |  | [`p1117.go`](../problems/m34/p1117.go) |
| 6 | 1195 | Fizz Buzz Multithreaded | Medium |  | [`p1195.go`](../problems/m34/p1195.go) |
| 7 | 1226 | The Dining Philosophers | Medium |  | [`p1226.go`](../problems/m34/p1226.go) |
| 8 | 1188 | Design Bounded Blocking Queue | Medium | Premium | [`p1188.go`](../problems/m34/p1188.go) |
| 9 | 1242 | Web Crawler Multithreaded | Medium | Premium | [`p1242.go`](../problems/m34/p1242.go) |

### Part E: Stretch Challenge

Implement a concurrent skip list without locks. Compare it with `ShardedMap[K, V]` for ordered range queries.

**Why it matters:** A lock-free skip list makes `Contains` and range scans fast under load, and it avoids a global lock. Go makes the hard part (memory reclamation) easy, because the garbage collector frees nodes for you.

**Approach:**

1. Go cannot store a mark bit inside a pointer. Store each `next` link as an `atomic.Pointer[link]`, where `link` is an immutable struct `{next *node, marked bool}`. A change is one compare-and-swap with a new `link`.
2. `Insert`: link the node at the bottom level with a compare-and-swap, then link the upper levels. `Remove`: mark the links from the top level to the bottom level. A `find` that meets a marked link removes it from the list.
3. Explain why the memory reclamation problem that C implementations must solve (hazard pointers, epochs) does not exist here.
4. Add a range scan `Range(lo, hi)`. It finds `lo` in O(log n) and then follows the bottom level.
5. Compare with `ShardedMap[K, V]`. A range query on a sharded map must lock or scan all shards and then sort the results.

**Measure and verify:**

- Throughput for 1, 4, 16, and 64 goroutines for point operations.
- Latency of range queries that return 10 and 1,000 items, for both structures.
- A clean run of `go test -race` and a stress test that checks the final contents.
- A short note on the extra allocation for each compare-and-swap and how you could reduce it.

**Where to put it:** `stretch/m34/`