# 4. Phase 2: Hash-Based Data Structures

## Module 8: Hash Map

**Objective:** Implement a generic hash map with two different collision strategies.

**Go files:**

- Implementation: [`ds/hashmap/hashmap.go`](../ds/hashmap/hashmap.go)
- Tests: [`ds/hashmap/hashmap_test.go`](../ds/hashmap/hashmap_test.go)
- LeetCode solutions: [`problems/m08/`](../problems/m08/), with notes in [`README.md`](../problems/m08/README.md)

### Part A: Implementation

Implement two generic types in the package `ds/hashmap`:

1. `ChainMap[K, V]`: a hash map that uses separate chaining.
2. `OpenMap[K, V]`: a hash map that uses open addressing.

Use `hash/maphash` to calculate the hash of a key. Do not use the built-in `map` type in these two types.

Implement the operations that follow for each type:

1. `Put`: add a key and a value, or replace the value of a key.
2. `Get`: return the value of a key with an `ok` result.
3. `Delete`: remove a key.
4. `Contains`.
5. `Len`, `IsEmpty`, and `Clear`.
6. `Keys`, `Values`, and `All`: return iterators.
7. `LoadFactor`: return the current load factor.
8. Automatic growth when the load factor is more than a configured limit.
9. A constructor that accepts an initial capacity and a maximum load factor.
10. `String`.

For `OpenMap[K, V]`, implement linear probing and a delete operation that uses tombstones. Then implement Robin Hood hashing as a second probe strategy.

Implement a generic type `Set[T]` on top of `ChainMap[K, V]`. Implement `Add`, `Remove`, `Contains`, `Union`, `Intersection`, `Difference`, `IsSubset`, and `Equal`.

### Part B: Tests and Benchmarks

1. Write a fuzz test that compares each map to the built-in `map` type.
2. Test growth: add many keys, then make sure that all keys are present.
3. Test a sequence of `Put` and `Delete` operations on the same keys for `OpenMap[K, V]`.
4. Write a test with a bad hash function that returns the same hash for all keys.
5. Benchmark `Put`, `Get`, and `Delete` for both types and for the built-in `map` type.
6. Benchmark `OpenMap[K, V]` at load factors of 0.5, 0.75, and 0.9.

### Part C: Design Questions

1. What are the advantages of separate chaining? What are the advantages of open addressing?
2. Why does a delete in an open addressing map need a tombstone?
3. Why does Go randomize the iteration order of the built-in `map` type?
4. Why does Go use a random hash seed for each map? Which attack does this prevent?
5. How does the built-in `map` type of Go store its data? Which design does Go 1.24 use?
6. Why does a map not shrink in Go when you delete keys?
7. What is the worst-case time of `Get` in your two maps? When does it occur?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 1 | Two Sum | Easy |  | [`p1.go`](../problems/m08/p1.go) |
| 2 | 705 | Design HashSet | Easy |  | [`p705.go`](../problems/m08/p705.go) |
| 3 | 706 | Design HashMap | Easy |  | [`p706.go`](../problems/m08/p706.go) |
| 4 | 49 | Group Anagrams | Medium |  | [`p49.go`](../problems/m08/p49.go) |
| 5 | 128 | Longest Consecutive Sequence | Medium |  | [`p128.go`](../problems/m08/p128.go) |
| 6 | 560 | Subarray Sum Equals K | Medium |  | [`p560.go`](../problems/m08/p560.go) |
| 7 | 36 | Valid Sudoku | Medium |  | [`p36.go`](../problems/m08/p36.go) |
| 8 | 380 | Insert Delete GetRandom O(1) | Medium |  | [`p380.go`](../problems/m08/p380.go) |
| 9 | 981 | Time Based Key-Value Store | Medium |  | [`p981.go`](../problems/m08/p981.go) |
| 10 | 381 | Insert Delete GetRandom O(1) - Duplicates allowed | Hard |  | [`p381.go`](../problems/m08/p381.go) |

### Part E: Stretch Challenge

Implement a consistent hash ring with virtual nodes. Measure how many keys move when you add a node and when you remove a node.

**Why it matters:** Consistent hashing is how caches and databases spread keys over servers without a full reshuffle when the server set changes. The measurement is the important part: it shows how much better it is than `hash(key) % n`.

**Approach:**

1. Keep the ring as a sorted slice of points. A point holds a 64-bit hash and a node name. Add V virtual points for each node, for example `hash(name + "#" + i)`. Use a stable hash such as FNV-1a. Do not use `hash/maphash`, which has a random seed for each process.
2. `Get(key)` finds the first point with a hash greater than or equal to `hash(key)`. Use `sort.Search`. Wrap to the first point when none is found.
3. `Add` and `Remove` insert or delete the V points of a node and keep the slice sorted.
4. Run the experiment: 100,000 keys and 10 nodes. Record the owner of each key, add an 11th node, and count the keys whose owner changed.

**Measure and verify:**

- Fraction of moved keys when a node is added. The ideal value is about 1/11, or 9%. Compare this with `hash(key) % n`, which moves about 90%.
- Load balance (largest node load divided by the mean load) for V = 1, 10, 100, and 1,000.
- Lookup time and memory for each V.
- A short note on how to pick V.

**Where to put it:** `stretch/m08/`

---

## Module 9: LRU Cache and LFU Cache

**Objective:** Combine a hash map and a linked list to make caches with O(1) operations.

**Go files:**

- Implementation: [`ds/cache/cache.go`](../ds/cache/cache.go)
- Tests: [`ds/cache/cache_test.go`](../ds/cache/cache_test.go)
- LeetCode solutions: [`problems/m09/`](../problems/m09/), with notes in [`README.md`](../problems/m09/README.md)

### Part A: Implementation

Implement two generic types in the package `ds/cache`:

1. `LRU[K, V]`: a cache that removes the least recently used entry when it is full.
2. `LFU[K, V]`: a cache that removes the least frequently used entry when it is full. For equal frequencies, it must remove the least recently used entry.

Use your doubly linked list from Module 2. Use the built-in `map` type for the index.

Implement the operations that follow for each type:

1. `Get`: return a value and update its usage.
2. `Put`: add or replace a value.
3. `Peek`: return a value without an update of its usage.
4. `Remove`.
5. `Len`, `Cap`, and `Clear`.
6. `Resize`: change the capacity and remove entries if necessary.
7. An optional eviction callback.
8. Optional time-to-live (TTL) for each entry. Use an injected clock so that tests can control the time.
9. `Stats`: return the number of hits, misses, and evictions.

Make sure that `Get` and `Put` run in O(1) time for both types.

### Part B: Tests and Benchmarks

1. Test the eviction order with a known sequence of operations.
2. Test TTL expiry with a fake clock.
3. Test `Resize` to a smaller capacity and to a larger capacity.
4. Test that the eviction callback receives the correct key and value.
5. Write a fuzz test that compares each cache to a simple reference model.
6. Benchmark each cache with a workload of 80 percent reads and 20 percent writes.

### Part C: Design Questions

1. Why does an LRU cache need both a map and a doubly linked list?
2. How does your LFU cache find the least frequently used entry in O(1) time?
3. When is LFU a better policy than LRU? When is it worse?
4. How can you make your cache safe for concurrent use? What is the cost of one global lock?
5. How does a sharded cache reduce lock contention?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 359 | Logger Rate Limiter | Easy | Premium | [`p359.go`](../problems/m09/p359.go) |
| 2 | 146 | LRU Cache | Medium |  | [`p146.go`](../problems/m09/p146.go) |
| 3 | 355 | Design Twitter | Medium |  | [`p355.go`](../problems/m09/p355.go) |
| 4 | 1146 | Snapshot Array | Medium |  | [`p1146.go`](../problems/m09/p1146.go) |
| 5 | 1797 | Design Authentication Manager | Medium |  | [`p1797.go`](../problems/m09/p1797.go) |
| 6 | 2353 | Design a Food Rating System | Medium |  | [`p2353.go`](../problems/m09/p2353.go) |
| 7 | 1166 | Design File System | Medium | Premium | [`p1166.go`](../problems/m09/p1166.go) |
| 8 | 460 | LFU Cache | Hard |  | [`p460.go`](../problems/m09/p460.go) |
| 9 | 432 | All O`one Data Structure | Hard |  | [`p432.go`](../problems/m09/p432.go) |
| 10 | 588 | Design In-Memory File System | Hard | Premium | [`p588.go`](../problems/m09/p588.go) |

### Part E: Stretch Challenge

Implement a sharded LRU cache that is safe for concurrent use. Measure the throughput with 1, 4, 16, and 64 goroutines.

**Why it matters:** A single lock around an LRU cache becomes a bottleneck with many goroutines. Sharding splits the lock. The price is that the LRU order is no longer global.

**Approach:**

1. Use a power of two for the shard count N. Each shard has its own mutex and its own LRU from Part A. Choose the shard with `hash(key) & (N-1)`.
2. Give each shard a capacity of `total / N`. Explain why the eviction order is now approximate.
3. Use a Zipf distribution for the keys (`rand.NewZipf`), because real traffic has hot keys.
4. Run the benchmark with `b.RunParallel` and `SetParallelism` for 1, 4, 16, and 64 goroutines. Compare with the single-lock cache.
5. Pad each shard to a cache line size to avoid false sharing. Measure the difference.

**Measure and verify:**

- Throughput for each goroutine count and each shard count (1, 4, 16, 64).
- Hit ratio for each shard count. Show the cost of the approximate eviction.
- A clean run of `go test -race`.

**Where to put it:** `stretch/m09/`