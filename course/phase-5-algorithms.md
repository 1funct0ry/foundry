# 7. Phase 5: Algorithms

## Module 24: Sorting

**Objective:** Implement the standard sort algorithms and compare them with the Go standard library.

**Go files:**

- Implementation: [`algo/sorting/sorting.go`](../algo/sorting/sorting.go)
- Tests: [`algo/sorting/sorting_test.go`](../algo/sorting/sorting_test.go)
- LeetCode solutions: [`problems/m24/`](../problems/m24/), with notes in [`README.md`](../problems/m24/README.md)

### Part A: Implementation

Implement the generic functions that follow in the package `algo/sorting`. Each function must accept a slice and a comparison function. Supply a second form for `cmp.Ordered` types.

1. `BubbleSort` with early exit.
2. `SelectionSort`.
3. `InsertionSort`.
4. `ShellSort`.
5. `MergeSort`: a top-down version and a bottom-up version.
6. `QuickSort`: with Lomuto partition, with Hoare partition, and with three-way partition.
7. `HeapSort`: use the heap operations from Module 14 in place.
8. `CountingSort` for integers in a known range.
9. `RadixSort` for unsigned integers and for strings.
10. `BucketSort` for floating point values in the range 0 to 1.
11. `IntroSort`: a hybrid of quick sort, heap sort, and insertion sort.
12. `TimSort`: a simplified version with natural runs and merges.
13. `ParallelMergeSort`: use goroutines for large slices.
14. `QuickSelect`: return the kth smallest value in O(n) average time.
15. `IsSorted` and `IsStable`.

### Part B: Tests and Benchmarks

1. Write one table of test cases. Run it against all sort functions.
2. Test each function with an empty slice, one value, all equal values, sorted values, and reverse-sorted values.
3. Test stability for each function that you document as stable.
4. Write a fuzz test that compares each function to `slices.SortFunc`.
5. Benchmark all functions with 10, 1,000, and 1,000,000 values.
6. Benchmark with random, sorted, reverse-sorted, and many-duplicate input.
7. Compare your fastest sort with `slices.Sort` and `sort.Slice`.

### Part C: Design Questions

1. Which algorithm does `slices.Sort` use? Why did the Go team choose it?
2. Why is `slices.Sort` faster than `sort.Slice`?
3. Which sort functions are stable? Which use O(1) extra space?
4. What input makes a quick sort run in O(n²) time? How does `IntroSort` prevent it?
5. What is the lower limit for a comparison sort? Prove it.
6. When does `ParallelMergeSort` become faster than `MergeSort` on your computer? Why?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 88 | Merge Sorted Array | Easy |  | [`p88.go`](../problems/m24/p88.go) |
| 2 | 912 | Sort an Array | Medium |  | [`p912.go`](../problems/m24/p912.go) |
| 3 | 75 | Sort Colors | Medium |  | [`p75.go`](../problems/m24/p75.go) |
| 4 | 148 | Sort List | Medium |  | [`p148.go`](../problems/m24/p148.go) |
| 5 | 147 | Insertion Sort List | Medium |  | [`p147.go`](../problems/m24/p147.go) |
| 6 | 56 | Merge Intervals | Medium |  | [`p56.go`](../problems/m24/p56.go) |
| 7 | 179 | Largest Number | Medium |  | [`p179.go`](../problems/m24/p179.go) |
| 8 | 274 | H-Index | Medium |  | [`p274.go`](../problems/m24/p274.go) |
| 9 | 164 | Maximum Gap | Medium |  | [`p164.go`](../problems/m24/p164.go) |
| 10 | 324 | Wiggle Sort II | Medium |  | [`p324.go`](../problems/m24/p324.go) |

### Part E: Stretch Challenge

Implement an external merge sort. It must sort a file that is ten times larger than the memory limit you set for the process.

**Why it matters:** Sorting data that does not fit in memory is a daily task in databases and big-data tools. The algorithm is a clean example of designing around the cost of I/O.

**Approach:**

1. Phase 1, run creation: read up to `M` bytes of records, sort them in memory, and write them to a temporary file. This gives a number of sorted runs.
2. Phase 2, merge: read from all runs with buffered readers and merge them with your heap from Module 14. If there are more runs than the fan-in, merge in several passes.
3. Choose a record format: lines of text, or fixed-size binary records.
4. Create a test file that is ten times larger than the limit. Use `debug.SetMemoryLimit` and check the peak with `runtime.ReadMemStats`.
5. Remove the temporary files with `defer`, also on error.

**Measure and verify:**

- The output is sorted, and it has the same records as the input. Check with a checksum that does not depend on the order, for example a sum of hashes.
- Time for different buffer sizes and fan-in values.
- The number of runs and passes for each run of the program.

**Where to put it:** `stretch/m24/`

---

## Module 25: Binary Search

**Objective:** Implement binary search and its variants without off-by-one errors.

**Go files:**

- Implementation: [`algo/search/search.go`](../algo/search/search.go)
- Tests: [`algo/search/search_test.go`](../algo/search/search_test.go)
- LeetCode solutions: [`problems/m25/`](../problems/m25/), with notes in [`README.md`](../problems/m25/README.md)

### Part A: Implementation

Implement the generic functions that follow in the package `algo/search`.

1. `Search`: return the index of a value, or -1.
2. `LowerBound`: return the first index with a value greater than or equal to a target.
3. `UpperBound`: return the first index with a value greater than a target.
4. `EqualRange`: return the first index and the last index of a target.
5. `SearchFunc`: return the first index for which a monotonic predicate returns true.
6. `SearchRotated`: search a sorted slice that was rotated.
7. `FindPeak`: return the index of a peak value.
8. `SearchMatrix`: search a matrix with sorted rows and sorted columns.
9. `IntSqrt`: return the integer square root of a number.
10. `SearchAnswer`: return the smallest integer in a range for which a monotonic predicate returns true.
11. `ExponentialSearch`: search a sorted sequence with an unknown length.
12. `FloatSearch`: return a root of a monotonic function to a given precision.

### Part B: Tests and Benchmarks

1. Write a fuzz test that compares each function to a linear search.
2. Compare `LowerBound` to `slices.BinarySearch` and `sort.Search`.
3. Test with slices of length 0, 1, and 2.
4. Test with the maximum value and the minimum value of the integer type.
5. Benchmark binary search against linear search for slice lengths from 8 to 1,000,000.

### Part C: Design Questions

1. Why can the expression `(lo + hi) / 2` overflow? Which expression is safe?
2. What is a loop invariant? Write the loop invariant of your `LowerBound`.
3. For which slice length is a linear search faster than a binary search on your computer? Why?
4. What property must a predicate have for "binary search on the answer"?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 704 | Binary Search | Easy |  | [`p704.go`](../problems/m25/p704.go) |
| 2 | 35 | Search Insert Position | Easy |  | [`p35.go`](../problems/m25/p35.go) |
| 3 | 34 | Find First and Last Position of Element in Sorted Array | Medium |  | [`p34.go`](../problems/m25/p34.go) |
| 4 | 33 | Search in Rotated Sorted Array | Medium |  | [`p33.go`](../problems/m25/p33.go) |
| 5 | 153 | Find Minimum in Rotated Sorted Array | Medium |  | [`p153.go`](../problems/m25/p153.go) |
| 6 | 162 | Find Peak Element | Medium |  | [`p162.go`](../problems/m25/p162.go) |
| 7 | 74 | Search a 2D Matrix | Medium |  | [`p74.go`](../problems/m25/p74.go) |
| 8 | 875 | Koko Eating Bananas | Medium |  | [`p875.go`](../problems/m25/p875.go) |
| 9 | 1011 | Capacity To Ship Packages Within D Days | Medium |  | [`p1011.go`](../problems/m25/p1011.go) |
| 10 | 4 | Median of Two Sorted Arrays | Hard |  | [`p4.go`](../problems/m25/p4.go) |

### Part E: Stretch Challenge

Implement an Eytzinger layout for a sorted slice. Compare the speed of its search with a normal binary search for 100,000,000 values.

**Why it matters:** A normal binary search jumps around a large array and causes a cache miss at almost every step. The Eytzinger layout puts the first levels of the search tree next to each other in memory.

**Approach:**

1. Build the layout: take the sorted array and place its values into an implicit tree in the order of an in-order walk. The root is at index 1, and the children of `k` are at `2k` and `2k+1`.
2. Search without a branch: `k = 1; for k <= n { k = 2*k + b2i(a[k] < x) }`. Then find the answer by removing the trailing one bits: `k >>= bits.TrailingZeros(^k) + 1`.
3. Verify against `sort.Search` for random queries, including values that are not in the array.
4. Use `int32` values. 100,000,000 values of `int64` need 800 MB, so check the memory of your machine first.

**Measure and verify:**

- Search time for 1,000, 100,000, 10,000,000, and 100,000,000 values. The Eytzinger version should start to win when the array is larger than the CPU cache.
- A note on why. Go has no prefetch instruction, so say what the layout still gives.
- The cost of building the layout.

**Where to put it:** `stretch/m25/`

---

## Module 26: Two Pointers and Sliding Window

**Objective:** Solve array and string problems in linear time with two indexes.

**Go files:**

- Implementation: [`algo/window/window.go`](../algo/window/window.go)
- Tests: [`algo/window/window_test.go`](../algo/window/window_test.go)
- LeetCode solutions: [`problems/m26/`](../problems/m26/), with notes in [`README.md`](../problems/m26/README.md)

### Part A: Implementation

Implement the generic functions that follow in the package `algo/window`.

1. `PairWithSum`: return two indexes of a sorted slice with a given sum.
2. `Dedup`: remove duplicate values from a sorted slice in place.
3. `ReverseInPlace` and `IsPalindrome`.
4. `PartitionInPlace`: move all values for which a predicate returns true to the front.
5. `MaxSumWindow`: return the maximum sum of a window with a fixed size.
6. `LongestWindow`: return the longest window for which a given condition stays true.
7. `ShortestWindow`: return the shortest window for which a given condition becomes true.
8. `CountSubarraysAtMostK`: return the number of subarrays with at most k distinct values.

Define the condition of `LongestWindow` and `ShortestWindow` as an interface with `Add`, `Remove`, and `Valid` methods.

### Part B: Tests and Benchmarks

1. Compare each function to an O(n²) reference function in a fuzz test.
2. Test with an empty slice and with a window size larger than the slice.
3. Benchmark each function against its reference function.

### Part C: Design Questions

1. Which property of a condition allows a sliding window solution?
2. Why does "exactly k" often equal "at most k" minus "at most k-1"?
3. Why does a sliding window fail for the maximum sum subarray with negative values?
4. How does the Go `strings` package use two indexes in its functions?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 26 | Remove Duplicates from Sorted Array | Easy |  | [`p26.go`](../problems/m26/p26.go) |
| 2 | 167 | Two Sum II - Input Array Is Sorted | Medium |  | [`p167.go`](../problems/m26/p167.go) |
| 3 | 15 | 3Sum | Medium |  | [`p15.go`](../problems/m26/p15.go) |
| 4 | 11 | Container With Most Water | Medium |  | [`p11.go`](../problems/m26/p11.go) |
| 5 | 3 | Longest Substring Without Repeating Characters | Medium |  | [`p3.go`](../problems/m26/p3.go) |
| 6 | 424 | Longest Repeating Character Replacement | Medium |  | [`p424.go`](../problems/m26/p424.go) |
| 7 | 438 | Find All Anagrams in a String | Medium |  | [`p438.go`](../problems/m26/p438.go) |
| 8 | 209 | Minimum Size Subarray Sum | Medium |  | [`p209.go`](../problems/m26/p209.go) |
| 9 | 76 | Minimum Window Substring | Hard |  | [`p76.go`](../problems/m26/p76.go) |
| 10 | 992 | Subarrays with K Different Integers | Hard |  | [`p992.go`](../problems/m26/p992.go) |

### Part E: Stretch Challenge

Implement a rate limiter with a sliding window log and a second rate limiter with a sliding window counter. Compare their accuracy and memory use.

**Why it matters:** Both limiters appear in API gateways. The choice is a trade-off between exact results and the memory per client.

**Approach:**

1. Log limiter: keep the time of each accepted request in a `Deque` (Module 6). Remove times that are older than the window. Allow a request if the deque has fewer than `limit` items. It is exact. It uses O(limit) memory for each client.
2. Counter limiter: keep the count for the current window and for the previous window. Estimate with `prev * (1 - elapsed/window) + current`. It is approximate and uses O(1) memory.
3. Inject a clock, `func() time.Time`. Then the tests are exact and do not sleep.
4. Replay the same traces on both limiters: steady traffic, a burst at a window edge, and random traffic.

**Measure and verify:**

- The largest difference in accepted requests between the two limiters for each trace.
- Bytes for each client for 1,000,000 clients.
- A note on which limiter you would choose for which use.

**Where to put it:** `stretch/m26/`

---

## Module 27: Recursion and Backtracking

**Objective:** Generate combinatorial objects and solve constraint problems with backtracking.

**Go files:**

- Implementation: [`algo/backtrack/backtrack.go`](../algo/backtrack/backtrack.go)
- Tests: [`algo/backtrack/backtrack_test.go`](../algo/backtrack/backtrack_test.go)
- LeetCode solutions: [`problems/m27/`](../problems/m27/), with notes in [`README.md`](../problems/m27/README.md)

### Part A: Implementation

Implement the generic functions that follow in the package `algo/backtrack`. Each function must return an iterator so that a caller can stop early.

1. `Subsets`: all subsets of a slice.
2. `SubsetsUnique`: all unique subsets of a slice with duplicate values.
3. `Permutations`: all permutations of a slice.
4. `PermutationsUnique`: all unique permutations of a slice with duplicate values.
5. `NextPermutation`: change a slice into the next permutation in lexicographic order.
6. `Combinations`: all combinations of k values.
7. `CombinationSum`: all combinations with a given sum.
8. `NQueens`: all solutions for an n-by-n board.
9. `SudokuSolve`: solve a Sudoku puzzle.
10. `WordSearch`: return true if a word exists in a grid of letters.
11. `Partitions`: all partitions of an integer.
12. `GrayCode`: the n-bit Gray code sequence.

### Part B: Tests and Benchmarks

1. Check the number of results of each function against the known formula.
2. Test that each iterator stops when the caller stops it.
3. Test that each function does not change the input slice.
4. Benchmark each function with and without pruning.

### Part C: Design Questions

1. Why must a backtracking function copy a result before it yields it?
2. What is pruning? Give one example from your code and measure its effect.
3. How does the shape of the recursion tree relate to the time complexity?
4. How do you convert a recursive backtracking function into an iterative function?
5. When does Go grow a goroutine stack during deep recursion? What does it cost?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 78 | Subsets | Medium |  | [`p78.go`](../problems/m27/p78.go) |
| 2 | 90 | Subsets II | Medium |  | [`p90.go`](../problems/m27/p90.go) |
| 3 | 46 | Permutations | Medium |  | [`p46.go`](../problems/m27/p46.go) |
| 4 | 47 | Permutations II | Medium |  | [`p47.go`](../problems/m27/p47.go) |
| 5 | 39 | Combination Sum | Medium |  | [`p39.go`](../problems/m27/p39.go) |
| 6 | 40 | Combination Sum II | Medium |  | [`p40.go`](../problems/m27/p40.go) |
| 7 | 17 | Letter Combinations of a Phone Number | Medium |  | [`p17.go`](../problems/m27/p17.go) |
| 8 | 79 | Word Search | Medium |  | [`p79.go`](../problems/m27/p79.go) |
| 9 | 51 | N-Queens | Hard |  | [`p51.go`](../problems/m27/p51.go) |
| 10 | 37 | Sudoku Solver | Hard |  | [`p37.go`](../problems/m27/p37.go) |

### Part E: Stretch Challenge

Implement Knuth's Algorithm X with dancing links. Use it to solve Sudoku and N-Queens. Compare its speed with your solutions from Part A.

**Why it matters:** Algorithm X with dancing links is the best known way to solve exact cover problems. It uses the fact that you can remove a node from a doubly linked list and put it back in O(1).

**Approach:**

1. Store the sparse matrix as circular doubly linked lists in four directions (`L`, `R`, `U`, `D`) in arrays of integers. Each column has a header with a size counter.
2. Write `cover(c)` and `uncover(c)`. `uncover` must undo `cover` in the opposite order.
3. Search: choose the column with the smallest size, try each row in it, cover the columns of the row, recurse, then undo.
4. Encode Sudoku as 324 columns and up to 729 rows: one column each for cell, row-digit, column-digit, and box-digit.
5. Encode N-Queens with secondary columns for the diagonals. These columns may stay uncovered. Write this detail in your code comments.

**Measure and verify:**

- Solve a set of hard Sudoku puzzles and count all solutions for N = 8 to 12.
- Time compared with your solutions from Part A.
- A short note on the link to Module 3, where you built circular lists.

**Where to put it:** `stretch/m27/`

---

## Module 28: Greedy Algorithms

**Objective:** Solve optimization problems with greedy choices and prove that the choices are correct.

**Go files:**

- Implementation: [`algo/greedy/greedy.go`](../algo/greedy/greedy.go)
- Tests: [`algo/greedy/greedy_test.go`](../algo/greedy/greedy_test.go)
- LeetCode solutions: [`problems/m28/`](../problems/m28/), with notes in [`README.md`](../problems/m28/README.md)

### Part A: Implementation

Implement the functions that follow in the package `algo/greedy`.

1. `ActivitySelection`: return the maximum set of intervals that do not overlap.
2. `MinRooms`: return the minimum number of rooms for a set of meetings.
3. `MergeIntervals` and `InsertInterval`.
4. `FractionalKnapsack`.
5. `HuffmanCodes`: return a prefix code for each symbol from symbol frequencies.
6. `HuffmanEncode` and `HuffmanDecode`.
7. `JobSequencing`: schedule jobs with deadlines and profits.
8. `CoinChangeGreedy`: return the coins for a given amount. Document when the result is not optimal.
9. `MinPlatforms`: return the minimum number of platforms for a train schedule.

### Part B: Tests and Benchmarks

1. Compare each greedy function to a brute-force function on small random inputs.
2. Find a coin system where `CoinChangeGreedy` is not optimal. Add it as a test.
3. Test that `HuffmanDecode` of the output of `HuffmanEncode` gives the original data. Use a fuzz test.

### Part C: Design Questions

1. What is the greedy choice property? What is the optimal substructure property?
2. How do you prove a greedy algorithm with an exchange argument? Use `ActivitySelection` as the example.
3. Why does a greedy solution fail for the 0/1 knapsack problem?
4. Which Go standard library packages use Huffman codes?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 55 | Jump Game | Medium |  | [`p55.go`](../problems/m28/p55.go) |
| 2 | 45 | Jump Game II | Medium |  | [`p45.go`](../problems/m28/p45.go) |
| 3 | 134 | Gas Station | Medium |  | [`p134.go`](../problems/m28/p134.go) |
| 4 | 435 | Non-overlapping Intervals | Medium |  | [`p435.go`](../problems/m28/p435.go) |
| 5 | 452 | Minimum Number of Arrows to Burst Balloons | Medium |  | [`p452.go`](../problems/m28/p452.go) |
| 6 | 763 | Partition Labels | Medium |  | [`p763.go`](../problems/m28/p763.go) |
| 7 | 406 | Queue Reconstruction by Height | Medium |  | [`p406.go`](../problems/m28/p406.go) |
| 8 | 1029 | Two City Scheduling | Medium |  | [`p1029.go`](../problems/m28/p1029.go) |
| 9 | 135 | Candy | Hard |  | [`p135.go`](../problems/m28/p135.go) |
| 10 | 630 | Course Schedule III | Hard |  | [`p630.go`](../problems/m28/p630.go) |

### Part E: Stretch Challenge

Implement a command-line file compressor with your Huffman functions. Compare the compression ratio and the speed with `compress/flate`.

**Why it matters:** This task puts a data structure and a greedy algorithm into a tool that people can use. It also shows how a Huffman code compares with a real compressor.

**Approach:**

1. Write a command with `compress` and `decompress` subcommands.
2. Store a canonical Huffman code. The header then needs only the code length of each byte value, not the whole tree.
3. Write a bit writer and a bit reader on top of `bufio`. Store the original size so the reader ignores the padding bits at the end.
4. Handle the edge cases: an empty file, and a file with only one distinct byte (give its code a length of 1).
5. Add a fuzz test: `decompress(compress(x)) == x`.

**Measure and verify:**

- Compression ratio and speed on four inputs: English text, Go source code, random bytes, and an already compressed file. Compare with `compress/flate`.
- A note on why `flate` is better on text. It adds matches against earlier data (LZ77) before the Huffman step.
- One input where your output is larger than the input.

**Where to put it:** `stretch/m28/`

---

## Module 29: Dynamic Programming

**Objective:** Solve problems with overlapping subproblems with memoization and with tabulation.

**Go files:**

- Implementation: [`algo/dp/dp.go`](../algo/dp/dp.go)
- Tests: [`algo/dp/dp_test.go`](../algo/dp/dp_test.go)
- LeetCode solutions: [`problems/m29/`](../problems/m29/), with notes in [`README.md`](../problems/m29/README.md)

### Part A: Implementation

Implement the functions that follow in the package `algo/dp`. For each function, write a top-down version with memoization and a bottom-up version with a table. Then write a version with reduced space where this is possible.

1. `Fibonacci`.
2. `ClimbStairs` with a given set of step sizes.
3. `MinCoins` and `CountCoinWays`.
4. `Knapsack01`: return the maximum value and the selected items.
5. `UnboundedKnapsack`.
6. `LIS`: return the longest increasing subsequence in O(n log n) time.
7. `LCS`: return the longest common subsequence.
8. `EditDistance`: return the distance and the list of edit operations.
9. `MatrixChainOrder`: return the minimum cost and the order of multiplication.
10. `LongestPalindromicSubsequence`.
11. `WordBreak`: return all ways to divide a string into dictionary words.
12. `UniquePaths` on a grid with obstacles.
13. `MaxSubarray`: the maximum subarray sum.
14. `RodCutting`.
15. `TSP`: the travelling salesman problem with bitmask DP for up to 20 cities.

Write a generic `Memo[K, V]` helper type that wraps a function with a cache.

### Part B: Tests and Benchmarks

1. Compare the top-down version and the bottom-up version of each function in a fuzz test.
2. Compare each function to a brute-force function on small inputs.
3. Test that the reconstructed solutions (items, operations, order) give the reported optimal value.
4. Benchmark the top-down version against the bottom-up version.

### Part C: Design Questions

1. What are the two properties that a problem must have for dynamic programming?
2. How do you find the state and the transition for a new problem?
3. When is the top-down version faster than the bottom-up version?
4. Why does the space-reduced version of a two-dimensional table often lose the ability to rebuild the solution?
5. Why is a Go map a slow memo for small integer keys? What is a better choice?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 70 | Climbing Stairs | Easy |  | [`p70.go`](../problems/m29/p70.go) |
| 2 | 198 | House Robber | Medium |  | [`p198.go`](../problems/m29/p198.go) |
| 3 | 322 | Coin Change | Medium |  | [`p322.go`](../problems/m29/p322.go) |
| 4 | 300 | Longest Increasing Subsequence | Medium |  | [`p300.go`](../problems/m29/p300.go) |
| 5 | 1143 | Longest Common Subsequence | Medium |  | [`p1143.go`](../problems/m29/p1143.go) |
| 6 | 72 | Edit Distance | Medium |  | [`p72.go`](../problems/m29/p72.go) |
| 7 | 416 | Partition Equal Subset Sum | Medium |  | [`p416.go`](../problems/m29/p416.go) |
| 8 | 62 | Unique Paths | Medium |  | [`p62.go`](../problems/m29/p62.go) |
| 9 | 312 | Burst Balloons | Hard |  | [`p312.go`](../problems/m29/p312.go) |
| 10 | 10 | Regular Expression Matching | Hard |  | [`p10.go`](../problems/m29/p10.go) |

### Part E: Stretch Challenge

Implement a line-based diff tool. Use your `LCS` function or the Myers diff algorithm. Print the output in unified diff format.

**Why it matters:** A diff tool is the best known use of the longest common subsequence. The work is in the details: hunks, context lines, and a format that other tools accept.

**Approach:**

1. Split both files into lines. Compute an edit script with `LCS` (a table of O(n*m) is fine for small files) or with the Myers algorithm.
2. Turn the script into hunks. Merge changes that are close together and add 3 lines of context.
3. Print the unified format: the `---` and `+++` header lines, then `@@ -start,count +start,count @@` for each hunk. Mind the special case of a count of 0.
4. A table of O(n*m) is too large for big files. Note this limit. The linear-space variant of Myers and Hirschberg's method for LCS both remove it.

**Measure and verify:**

- Apply your output with `patch` or `git apply`. The result must equal the new file. Your hunks can differ from `diff -u` because a diff is not unique, so test with apply, not with text compare.
- Test: empty files, no change, only additions, only deletions, and a missing newline at the end of the file.
- Time on two files of 10,000 lines with few changes and with many changes.

**Where to put it:** `stretch/m29/`

---

## Module 30: String Algorithms

**Objective:** Implement string search algorithms that run in linear time.

**Go files:**

- Implementation: [`algo/strs/strs.go`](../algo/strs/strs.go)
- Tests: [`algo/strs/strs_test.go`](../algo/strs/strs_test.go)
- LeetCode solutions: [`problems/m30/`](../problems/m30/), with notes in [`README.md`](../problems/m30/README.md)

### Part A: Implementation

Implement the functions that follow in the package `algo/strs`. Each function must operate on bytes. Write a second version that operates on runes where the result can be different.

1. `NaiveSearch`: return all positions of a pattern in a text.
2. `PrefixFunction`: return the prefix function of a string.
3. `KMPSearch`: return all positions of a pattern with the Knuth-Morris-Pratt algorithm.
4. `ZFunction`: return the Z array of a string.
5. `ZSearch`: return all positions of a pattern with the Z function.
6. `RabinKarp`: return all positions of a pattern with a rolling hash.
7. `Manacher`: return the longest palindromic substring in O(n) time.
8. `MinRotation`: return the smallest rotation of a string in lexicographic order.
9. `SuffixArray`: build the suffix array of a string in O(n log n) time.
10. `LCPArray`: build the longest common prefix array from a suffix array.
11. `AhoCorasick`: a type that finds all positions of many patterns in one pass.

### Part B: Tests and Benchmarks

1. Compare each search function to `NaiveSearch` in a fuzz test.
2. Compare your `SuffixArray` to the `index/suffixarray` package.
3. Test with an empty pattern, a pattern longer than the text, and a text of one repeated character.
4. Test `RabinKarp` with input that causes hash collisions.
5. Benchmark all search functions against `strings.Index`.

### Part C: Design Questions

1. Which algorithm does `strings.Index` use? Why does it change its algorithm for different inputs?
2. Why does `RabinKarp` need a verification step?
3. What does the prefix function value at position i mean?
4. When must you operate on runes and not on bytes in Go?
5. Which real tools use the Aho-Corasick algorithm?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 28 | Find the Index of the First Occurrence in a String | Easy |  | [`p28.go`](../problems/m30/p28.go) |
| 2 | 459 | Repeated Substring Pattern | Easy |  | [`p459.go`](../problems/m30/p459.go) |
| 3 | 796 | Rotate String | Easy |  | [`p796.go`](../problems/m30/p796.go) |
| 4 | 5 | Longest Palindromic Substring | Medium |  | [`p5.go`](../problems/m30/p5.go) |
| 5 | 187 | Repeated DNA Sequences | Medium |  | [`p187.go`](../problems/m30/p187.go) |
| 6 | 686 | Repeated String Match | Medium |  | [`p686.go`](../problems/m30/p686.go) |
| 7 | 214 | Shortest Palindrome | Hard |  | [`p214.go`](../problems/m30/p214.go) |
| 8 | 1392 | Longest Happy Prefix | Hard |  | [`p1392.go`](../problems/m30/p1392.go) |
| 9 | 1044 | Longest Duplicate Substring | Hard |  | [`p1044.go`](../problems/m30/p1044.go) |
| 10 | 2223 | Sum of Scores of Built Strings | Hard |  | [`p2223.go`](../problems/m30/p2223.go) |

### Part E: Stretch Challenge

Implement a small `grep` command. It must accept many fixed patterns and use your `AhoCorasick` type. Compare its speed with the `grep -F` command.

**Why it matters:** A loop that calls `bytes.Contains` for each pattern gets slower as the pattern count grows. Aho-Corasick searches for all patterns in one pass.

**Approach:**

1. Take patterns from the command line or from a file with `-f`. Build the automaton once: a trie, failure links, and output links.
2. Read the input with `bufio.Reader` and process lines as `[]byte`. Do not convert to `string`, because that copies.
3. Support `-n` (line numbers), `-c` (count), and `-i` (case-insensitive for ASCII).
4. Compare with `grep -F -f patterns.txt file`. On macOS the default `grep` is the BSD version. Install GNU grep (`ggrep`) for a fair test.

**Measure and verify:**

- The output of your tool equals the output of `grep -F` on the same input.
- Time on a file of several hundred MB with 1, 100, and 10,000 patterns. Your time should grow slowly with the pattern count.
- Time of a simple loop with `bytes.Contains` for the same patterns, to show the difference.

**Where to put it:** `stretch/m30/`

---

## Module 31: Bit Manipulation

**Objective:** Use bitwise operations to solve problems with small memory and high speed.

**Go files:**

- Implementation: [`algo/bits/bits.go`](../algo/bits/bits.go)
- Tests: [`algo/bits/bits_test.go`](../algo/bits/bits_test.go)
- LeetCode solutions: [`problems/m31/`](../problems/m31/), with notes in [`README.md`](../problems/m31/README.md)

### Part A: Implementation

Implement the items that follow in the package `algo/bits`. Use the `math/bits` package only to verify your results in tests.

1. `PopCount`: count the set bits. Write three different versions.
2. `IsPowerOfTwo`.
3. `LowestSetBit` and `ClearLowestSetBit`.
4. `ReverseBits`.
5. `NextPowerOfTwo`.
6. `Swap` of two integers without a temporary variable.
7. `SubsetsOfMask`: return an iterator over all subsets of a bitmask.
8. `GrayCode` and `GrayToBinary`.
9. A type `BitSet` with `Set`, `Clear`, `Test`, `Flip`, `Count`, `Union`, `Intersection`, `Difference`, and `All`.

### Part B: Tests and Benchmarks

1. Compare each function to the equal function in `math/bits` in a fuzz test.
2. Test with 0, 1, the maximum value, and the minimum value of each integer type.
3. Benchmark your `BitSet` against a `map[int]bool` and a `[]bool` for set operations.

### Part C: Design Questions

1. What is the difference between the `>>` operator on signed integers and on unsigned integers in Go?
2. What does the `&^` operator do in Go?
3. Why are the functions in `math/bits` faster than your versions?
4. How does a bitmask make dynamic programming over subsets possible?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 136 | Single Number | Easy |  | [`p136.go`](../problems/m31/p136.go) |
| 2 | 191 | Number of 1 Bits | Easy |  | [`p191.go`](../problems/m31/p191.go) |
| 3 | 338 | Counting Bits | Easy |  | [`p338.go`](../problems/m31/p338.go) |
| 4 | 190 | Reverse Bits | Easy |  | [`p190.go`](../problems/m31/p190.go) |
| 5 | 268 | Missing Number | Easy |  | [`p268.go`](../problems/m31/p268.go) |
| 6 | 137 | Single Number II | Medium |  | [`p137.go`](../problems/m31/p137.go) |
| 7 | 260 | Single Number III | Medium |  | [`p260.go`](../problems/m31/p260.go) |
| 8 | 371 | Sum of Two Integers | Medium |  | [`p371.go`](../problems/m31/p371.go) |
| 9 | 201 | Bitwise AND of Numbers Range | Medium |  | [`p201.go`](../problems/m31/p201.go) |
| 10 | 1915 | Number of Wonderful Substrings | Medium |  | [`p1915.go`](../problems/m31/p1915.go) |

### Part E: Stretch Challenge

Implement a compressed bitmap with run-length containers. Compare its memory use with your `BitSet` for sparse data and for dense data.

**Why it matters:** A plain bit set uses memory for the whole range of values, even when it is nearly empty. Roaring bitmaps solve this by choosing a different container for each part of the range.

**Approach:**

1. Split a 32-bit value into the high 16 bits (the container key) and the low 16 bits (the value in the container).
2. Use three container kinds: an array (a sorted `[]uint16`, up to 4,096 values), a bitmap (1,024 `uint64` words), and a run container (a list of start and length pairs).
3. Convert a container when its size crosses a threshold. For example, an array with more than 4,096 values becomes a bitmap.
4. Implement `Add`, `Contains`, `Remove`, `Cardinality`, `And`, `Or`, and an `Optimize` step that turns suitable containers into run containers.

**Measure and verify:**

- A test that compares the bitmap with `map[uint32]struct{}` on random operations.
- Memory compared with your `BitSet` for three data sets: sparse (1,000,000 random values in the full 32-bit range), dense (half of a small range), and runs (long ranges of consecutive values).
- Time for `And` and `Or` on each data set.

**Where to put it:** `stretch/m31/`