# 5. Phase 3: Trees

## Module 10: Binary Tree

**Objective:** Implement a generic binary tree and all standard traversals.

**Go files:**

- Implementation: [`ds/binarytree/binarytree.go`](../ds/binarytree/binarytree.go)
- Tests: [`ds/binarytree/binarytree_test.go`](../ds/binarytree/binarytree_test.go)
- LeetCode solutions: [`problems/m10/`](../problems/m10/), with notes in [`README.md`](../problems/m10/README.md)

### Part A: Implementation

Implement a generic type `Tree[T]` and a generic type `Node[T]` in the package `ds/binarytree`.

Implement the operations that follow:

1. `FromLevelOrder`: build a tree from a slice in the LeetCode level-order format. Use a pointer or an `ok` flag for empty positions.
2. `ToLevelOrder`: convert a tree to the same format.
3. `PreOrder`, `InOrder`, and `PostOrder`: return iterators. Write a recursive version and an iterative version of each traversal.
4. `LevelOrder`: return an iterator over the levels.
5. `MorrisInOrder`: an in-order traversal that uses O(1) extra space.
6. `Height`, `Size`, `CountLeaves`, and `Width`.
7. `IsBalanced`, `IsComplete`, `IsFull`, and `IsPerfect`.
8. `Mirror`: change the tree into its mirror image.
9. `Equal` and `IsSymmetric`.
10. `LowestCommonAncestor`.
11. `PathTo`: return the path from the root to a given node.
12. `Diameter`.
13. `BuildFromPreIn`: build a tree from a pre-order list and an in-order list.
14. `BuildFromPostIn`: build a tree from a post-order list and an in-order list.
15. `Serialize` and `Deserialize`: convert a tree to a string and back.
16. `RightView`, `LeftView`, `TopView`, and `BottomView`.
17. `ZigZagOrder` and `VerticalOrder`.
18. `Clone` and `String`. `String` must draw the tree as text in more than one line.

### Part B: Tests and Benchmarks

1. Test each operation on these trees: an empty tree, a tree with one node, a left-skewed tree, a right-skewed tree, and a perfect tree.
2. Test that each iterator stops correctly when the caller stops early.
3. Test that `Deserialize` of the output of `Serialize` gives an equal tree. Use a fuzz test.
4. Benchmark the recursive traversals against the iterative traversals.

### Part C: Design Questions

1. Which traversal order do you use to copy a tree? To delete a tree? To print an expression tree?
2. What is the maximum recursion depth of each traversal? When is this a problem in Go?
3. How does the Morris traversal change the tree during its work? Why is it safe?
4. Why can a pre-order list and a post-order list not always build a unique tree?
5. How does a push iterator (`iter.Seq`) compare to a pull iterator (`iter.Pull`) for a tree traversal?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 94 | Binary Tree Inorder Traversal | Easy |  | [`p94.go`](../problems/m10/p94.go) |
| 2 | 144 | Binary Tree Preorder Traversal | Easy |  | [`p144.go`](../problems/m10/p144.go) |
| 3 | 104 | Maximum Depth of Binary Tree | Easy |  | [`p104.go`](../problems/m10/p104.go) |
| 4 | 226 | Invert Binary Tree | Easy |  | [`p226.go`](../problems/m10/p226.go) |
| 5 | 543 | Diameter of Binary Tree | Easy |  | [`p543.go`](../problems/m10/p543.go) |
| 6 | 102 | Binary Tree Level Order Traversal | Medium |  | [`p102.go`](../problems/m10/p102.go) |
| 7 | 236 | Lowest Common Ancestor of a Binary Tree | Medium |  | [`p236.go`](../problems/m10/p236.go) |
| 8 | 105 | Construct Binary Tree from Preorder and Inorder Traversal | Medium |  | [`p105.go`](../problems/m10/p105.go) |
| 9 | 297 | Serialize and Deserialize Binary Tree | Hard |  | [`p297.go`](../problems/m10/p297.go) |
| 10 | 124 | Binary Tree Maximum Path Sum | Hard |  | [`p124.go`](../problems/m10/p124.go) |

### Part E: Stretch Challenge

Implement a function that compares two trees for equal in-order sequences. Use `iter.Pull` on two in-order iterators. Stop at the first difference.

**Why it matters:** Collecting both trees into slices and comparing the slices costs O(n) memory and always visits every node. Lazy iterators stop at the first difference and use O(h) memory.

**Approach:**

1. Get the two in-order iterators from your trees. Convert each one with `iter.Pull`: `next1, stop1 := iter.Pull(t1.InOrder())`.
2. Loop: call `next1()` and `next2()`. If the `ok` values differ or the values differ, return false. If both are done, return true.
3. Call both `stop` functions with `defer`. If you do not, the iterator keeps its resources until the program ends.
4. Add a counter to your iterator to count visited nodes in the tests.

**Measure and verify:**

- Test: two trees of different shapes with the same sequence are equal.
- Test: two big trees that differ at the first element visit only a few nodes.
- Benchmark against the slice version. Note that `iter.Pull` has a cost for each element.

**Where to put it:** `stretch/m10/`

---

## Module 11: Binary Search Tree

**Objective:** Implement a generic binary search tree with ordered operations.

**Go files:**

- Implementation: [`ds/bst/bst.go`](../ds/bst/bst.go)
- Tests: [`ds/bst/bst_test.go`](../ds/bst/bst_test.go)
- LeetCode solutions: [`problems/m11/`](../problems/m11/), with notes in [`README.md`](../problems/m11/README.md)

### Part A: Implementation

Implement a generic type `BST[K, V]` in the package `ds/bst`. Use `cmp.Ordered` for the key. Supply a second constructor that accepts a comparison function.

Implement the operations that follow:

1. `Insert`: add a key and a value, or replace the value of a key.
2. `Get` and `Contains`.
3. `Delete`: handle a leaf node, a node with one child, and a node with two children.
4. `Min` and `Max`.
5. `Floor`: return the largest key that is less than or equal to a given key.
6. `Ceiling`: return the smallest key that is greater than or equal to a given key.
7. `Predecessor` and `Successor`.
8. `Rank`: return the number of keys less than a given key.
9. `Select`: return the key with a given rank. Make it run in O(h) time.
10. `Range`: return an iterator over the keys between two given keys.
11. `KthSmallest` and `KthLargest`.
12. `All` and `Backward`: return iterators in sorted order and in reverse order.
13. `Height`, `Len`, and `IsValid`.
14. `FromSorted`: build a balanced tree from a sorted slice.
15. `Rebalance`: change the tree into a balanced tree.
16. `Clear`, `Clone`, and `String`.

Implement a recursive version and an iterative version of `Insert`, `Get`, and `Delete`.

### Part B: Tests and Benchmarks

1. After each operation in the tests, call `IsValid` to check the BST property.
2. Test `Delete` for each node type, including the root.
3. Test `Floor`, `Ceiling`, `Predecessor`, and `Successor` with keys that are not in the tree.
4. Write a fuzz test that compares the tree to a sorted slice.
5. Benchmark `Insert` and `Get` with random keys and with sorted keys. Explain the difference.

### Part C: Design Questions

1. What is the height of a BST after you insert n sorted keys? What does this do to the time of each operation?
2. Why must each node keep a subtree size for `Rank` and `Select`?
3. How do you delete a node with two children? Which choices are possible?
4. How does a BST compare to a sorted slice with binary search for reads? For writes?
5. Why does the Go standard library not supply an ordered map type?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 700 | Search in a Binary Search Tree | Easy |  | [`p700.go`](../problems/m11/p700.go) |
| 2 | 108 | Convert Sorted Array to Binary Search Tree | Easy |  | [`p108.go`](../problems/m11/p108.go) |
| 3 | 701 | Insert into a Binary Search Tree | Medium |  | [`p701.go`](../problems/m11/p701.go) |
| 4 | 450 | Delete Node in a BST | Medium |  | [`p450.go`](../problems/m11/p450.go) |
| 5 | 98 | Validate Binary Search Tree | Medium |  | [`p98.go`](../problems/m11/p98.go) |
| 6 | 230 | Kth Smallest Element in a BST | Medium |  | [`p230.go`](../problems/m11/p230.go) |
| 7 | 235 | Lowest Common Ancestor of a Binary Search Tree | Medium |  | [`p235.go`](../problems/m11/p235.go) |
| 8 | 173 | Binary Search Tree Iterator | Medium |  | [`p173.go`](../problems/m11/p173.go) |
| 9 | 99 | Recover Binary Search Tree | Medium |  | [`p99.go`](../problems/m11/p99.go) |
| 10 | 1382 | Balance a Binary Search Tree | Medium |  | [`p1382.go`](../problems/m11/p1382.go) |

### Part E: Stretch Challenge

Implement a persistent BST. Each `Insert` and `Delete` must return a new version of the tree. Old versions must stay valid. Measure the memory cost of each version.

**Why it matters:** A persistent structure keeps old versions alive after an update. This is the base of version control, undo, and snapshot reads. The Go garbage collector frees an old version when nothing refers to it.

**Approach:**

1. Use path copying. `Insert` creates new nodes only on the path from the root to the new key. The new nodes point to the old subtrees that did not change.
2. `Delete` works the same way: copy the path and share the rest.
3. Make all nodes immutable. No method may change a node after it is created.
4. Keep the roots of versions v0, v1, ..., vk. After more updates, check that each old version still has its own content.

**Measure and verify:**

- New nodes for each update on a balanced tree and on a tree built from sorted keys. The second case shows that the cost is O(h).
- Memory for k versions with sharing and with a full copy of the tree for each version.
- A test that applies random operations to the tree and to a map, and compares every old version at the end.

**Where to put it:** `stretch/m11/`

---

## Module 12: AVL Tree

**Objective:** Implement a self-balancing AVL tree.

**Go files:**

- Implementation: [`ds/avl/avl.go`](../ds/avl/avl.go)
- Tests: [`ds/avl/avl_test.go`](../ds/avl/avl_test.go)
- LeetCode solutions: [`problems/m12/`](../problems/m12/), with notes in [`README.md`](../problems/m12/README.md)

### Part A: Implementation

Implement a generic type `AVL[K, V]` in the package `ds/avl`. It must supply the same API as `BST[K, V]` from Module 11.

Implement the operations that follow:

1. Left rotation and right rotation.
2. Left-right rotation and right-left rotation.
3. `Insert` with rebalance.
4. `Delete` with rebalance.
5. A height field or a balance factor field in each node.
6. A subtree size field in each node for `Rank` and `Select`.
7. `IsValid`: check the BST property, the AVL balance property, and the stored heights.
8. `Rotations`: return the number of rotations since the tree was created.

Extract an `OrderedMap[K, V]` interface. Make `BST[K, V]` and `AVL[K, V]` satisfy it.

### Part B: Tests and Benchmarks

1. Call `IsValid` after each operation in the tests.
2. Test each of the four rotation cases with a small tree.
3. Insert 1,000,000 sorted keys. Make sure that the height stays within the AVL limit.
4. Write a fuzz test that compares the tree to a sorted slice.
5. Benchmark `AVL[K, V]` against `BST[K, V]` with sorted keys and with random keys.

### Part C: Design Questions

1. What is the maximum height of an AVL tree with n nodes? Prove the limit.
2. What is the maximum number of rotations after one `Insert`? After one `Delete`?
3. Why must the tree update the subtree sizes during a rotation?
4. Which workloads make an AVL tree a better choice than a red-black tree?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 110 | Balanced Binary Tree | Easy |  | [`p110.go`](../problems/m12/p110.go) |
| 2 | 729 | My Calendar I | Medium |  | [`p729.go`](../problems/m12/p729.go) |
| 3 | 731 | My Calendar II | Medium |  | [`p731.go`](../problems/m12/p731.go) |
| 4 | 2034 | Stock Price Fluctuation | Medium |  | [`p2034.go`](../problems/m12/p2034.go) |
| 5 | 220 | Contains Duplicate III | Hard |  | [`p220.go`](../problems/m12/p220.go) |
| 6 | 315 | Count of Smaller Numbers After Self | Hard |  | [`p315.go`](../problems/m12/p315.go) |
| 7 | 327 | Count of Range Sum | Hard |  | [`p327.go`](../problems/m12/p327.go) |
| 8 | 352 | Data Stream as Disjoint Intervals | Hard |  | [`p352.go`](../problems/m12/p352.go) |
| 9 | 480 | Sliding Window Median | Hard |  | [`p480.go`](../problems/m12/p480.go) |

### Part E: Stretch Challenge

Implement `Split` and `Join` for the AVL tree. `Split` divides a tree into two trees at a key. `Join` combines two trees. All keys of the first tree must be less than all keys of the second tree. Each operation must run in O(log n) time.

**Why it matters:** `Split` and `Join` are the base operations of many balanced tree algorithms: bulk union, range delete, and sequence trees. A correct O(log n) `Join` is the difficult part.

**Approach:**

1. Store the height in each node.
2. `Join(l, k, r)`: all keys in `l` are less than `k`, and all keys in `r` are greater. If the heights differ by at most 1, make `k` the root. If `l` is taller, go down the right spine of `l` until the height is within 1 of the height of `r`, and attach `k` there with `r` as the right child. If `r` is taller, do the mirror case on the left spine of `r`. Rebalance with rotations on the way up.
3. `Split(t, k)`: if `k` is less than the root key, split the left subtree and `Join` the right part with the root and the right subtree. Do the mirror case when `k` is greater.
4. Write `Concat(l, r)` for two trees with no middle key. Remove the minimum of `r` and use it as the key for `Join`.

**Measure and verify:**

- Tests: after a random `Split`, both trees are valid AVL trees, are ordered, and together have the original keys.
- A round-trip test: `Join` of the parts of a `Split` has the original keys.
- A benchmark that shows O(log n) time for trees of 1,000 to 1,000,000 keys.
- A short proof that the cost of all `Join` calls inside `Split` is O(log n) in total, not O(log² n).

**Where to put it:** `stretch/m12/`

---

## Module 13: Red-Black Tree

**Objective:** Implement a red-black tree and compare it with the AVL tree.

**Go files:**

- Implementation: [`ds/rbtree/rbtree.go`](../ds/rbtree/rbtree.go)
- Tests: [`ds/rbtree/rbtree_test.go`](../ds/rbtree/rbtree_test.go)
- LeetCode solutions: [`problems/m13/`](../problems/m13/), with notes in [`README.md`](../problems/m13/README.md)

### Part A: Implementation

Implement a generic type `RBTree[K, V]` in the package `ds/rbtree`. It must satisfy the `OrderedMap[K, V]` interface from Module 12.

Implement the operations that follow:

1. `Insert` with color changes and rotations.
2. `Delete` with color changes and rotations.
3. A shared sentinel node for all nil leaves.
4. `IsValid`: check all five red-black properties.
5. `BlackHeight`.
6. All ordered operations from Module 11.

Implement a left-leaning red-black tree as a second version.

### Part B: Tests and Benchmarks

1. Call `IsValid` after each operation in the tests.
2. Test each case of the `Insert` fix-up and each case of the `Delete` fix-up.
3. Write a fuzz test that compares the tree to a sorted slice.
4. Benchmark `RBTree[K, V]` against `AVL[K, V]` with read-heavy and write-heavy workloads.

### Part C: Design Questions

1. What is the maximum height of a red-black tree with n nodes?
2. Why does a red-black tree do fewer rotations than an AVL tree?
3. What is the relation between a red-black tree and a 2-3-4 tree?
4. Name two real systems that use a red-black tree. Why did they choose it?

### Part D: LeetCode Problems

Use your `RBTree[K, V]` as the ordered map in each solution.

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 846 | Hand of Straights | Medium |  | [`p846.go`](../problems/m13/p846.go) |
| 2 | 855 | Exam Room | Medium |  | [`p855.go`](../problems/m13/p855.go) |
| 3 | 1348 | Tweet Counts Per Frequency | Medium |  | [`p1348.go`](../problems/m13/p1348.go) |
| 4 | 2502 | Design Memory Allocator | Medium |  | [`p2502.go`](../problems/m13/p2502.go) |
| 5 | 699 | Falling Squares | Hard |  | [`p699.go`](../problems/m13/p699.go) |
| 6 | 715 | Range Module | Hard |  | [`p715.go`](../problems/m13/p715.go) |
| 7 | 975 | Odd Even Jump | Hard |  | [`p975.go`](../problems/m13/p975.go) |
| 8 | 2276 | Count Integers in Intervals | Hard |  | [`p2276.go`](../problems/m13/p2276.go) |

### Part E: Stretch Challenge

Implement an interval tree on top of your red-black tree. Implement `Insert`, `Delete`, and a query that returns all intervals that overlap a given interval.

**Why it matters:** An interval tree answers overlap queries, for example a calendar with conflicts or a range lock table. It is an ordinary balanced tree with one extra field per node.

**Approach:**

1. Key each node by the interval start (`low`). Store in each node `max`, the largest `high` in its subtree.
2. Update `max` on the way up after `Insert` and `Delete`. Also recompute it for the two nodes that change in every rotation. This is the point where most bugs appear.
3. Query for an interval `[l, h]`: report the node if it overlaps. Go left if the left child exists and `left.max >= l`. Go right if `node.low <= h`.
4. Choose and document how touching intervals count: `[1,2]` and `[2,3]` overlap if both ends are closed.
5. Add a hook for the extra field to your `RBTree`, or copy the tree code into `stretch/m13`.

**Measure and verify:**

- A test that compares every query with a brute-force scan on random intervals.
- A test that checks `max` in each node after a long run of inserts and deletes.
- Benchmark: query time against the number of results. The cost should be about O(k log n).

**Where to put it:** `stretch/m13/`

---

## Module 14: Heap and Priority Queue

**Objective:** Implement a generic binary heap and use it as a priority queue.

**Go files:**

- Implementation: [`ds/heap/heap.go`](../ds/heap/heap.go)
- Tests: [`ds/heap/heap_test.go`](../ds/heap/heap_test.go)
- LeetCode solutions: [`problems/m14/`](../problems/m14/), with notes in [`README.md`](../problems/m14/README.md)

### Part A: Implementation

Implement a generic type `Heap[T]` in the package `ds/heap`. The constructor must accept a comparison function. Do not use `container/heap` in this type.

Implement the operations that follow:

1. `Push` and `Pop`.
2. `Peek`.
3. `Len`, `IsEmpty`, and `Clear`.
4. `Heapify`: build a heap from a slice in O(n) time.
5. `PushPop`: add a value, then remove the top value, in one operation.
6. `Replace`: remove the top value, then add a value, in one operation.
7. `Fix`: restore the heap order after the value at a given index changes.
8. `Remove`: remove the value at a given index.
9. `Merge`: combine two heaps.
10. `Sorted`: return an iterator that removes all values in priority order.

Implement the types that follow:

1. `IndexedPQ[K, P]`: a priority queue that supports `Update` and `Remove` for a key in O(log n) time.
2. `DHeap[T]`: a d-ary heap. The constructor must accept the value of d.
3. `MedianHeap[T]`: a structure that returns the median of a data stream.
4. `TopK[T]`: a structure that keeps the k largest values of a stream.

Implement a second priority queue that uses `container/heap` with a type that satisfies `heap.Interface`.

### Part B: Tests and Benchmarks

1. After each operation in the tests, check the heap property of the full slice.
2. Test `Fix` and `Remove` with the first index, the last index, and a middle index.
3. Test that `Heapify` gives a valid heap for random input.
4. Write a fuzz test that compares `Sorted` to `slices.SortFunc`.
5. Benchmark your heap against the `container/heap` version.
6. Benchmark `DHeap[T]` with d equal to 2, 4, and 8.

### Part C: Design Questions

1. Why does `Heapify` run in O(n) time and not in O(n log n) time? Prove it.
2. Why does `container/heap` use an interface and not generics? What does this cost?
3. Which value of d is fastest in your benchmark? Explain the result.
4. How does the Go runtime use a heap for its timers?
5. When is a sorted structure a better choice than a heap?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 703 | Kth Largest Element in a Stream | Easy |  | [`p703.go`](../problems/m14/p703.go) |
| 2 | 1046 | Last Stone Weight | Easy |  | [`p1046.go`](../problems/m14/p1046.go) |
| 3 | 215 | Kth Largest Element in an Array | Medium |  | [`p215.go`](../problems/m14/p215.go) |
| 4 | 347 | Top K Frequent Elements | Medium |  | [`p347.go`](../problems/m14/p347.go) |
| 5 | 973 | K Closest Points to Origin | Medium |  | [`p973.go`](../problems/m14/p973.go) |
| 6 | 621 | Task Scheduler | Medium |  | [`p621.go`](../problems/m14/p621.go) |
| 7 | 767 | Reorganize String | Medium |  | [`p767.go`](../problems/m14/p767.go) |
| 8 | 23 | Merge k Sorted Lists | Hard |  | [`p23.go`](../problems/m14/p23.go) |
| 9 | 295 | Find Median from Data Stream | Hard |  | [`p295.go`](../problems/m14/p295.go) |
| 10 | 502 | IPO | Hard |  | [`p502.go`](../problems/m14/p502.go) |

### Part E: Stretch Challenge

Implement a pairing heap. Compare its speed with your binary heap for a workload with many `Fix` operations.

**Why it matters:** A pairing heap has simple code and very good practical speed for workloads with many priority changes. Its theoretical bounds are still an open research question.

**Approach:**

1. A node has `value`, `child`, and `sibling`. `Meld(a, b)` makes the node with the larger key the first child of the other node. This is O(1).
2. `Pop` removes the root and merges its children in two passes: first meld the children in pairs from left to right, then meld the results from right to left.
3. `Fix` (decrease a key): cut the node from its parent and meld it with the root. Add a `prev` pointer to each node so that the cut is O(1).
4. Compare with your binary heap, where `Fix` sifts an element in O(log n).

**Measure and verify:**

- Benchmarks for 100,000 and 1,000,000 elements with a mix of `Push`, `Pop`, and `Fix`. Vary the share of `Fix` operations from 0% to 90%.
- The share of `Fix` operations where the pairing heap becomes faster, if there is one.
- Memory for each element in both heaps and the effect on the cache.

**Where to put it:** `stretch/m14/`

---

## Module 15: Trie

**Objective:** Implement a trie for strings and use it for prefix queries.

**Go files:**

- Implementation: [`ds/trie/trie.go`](../ds/trie/trie.go)
- Tests: [`ds/trie/trie_test.go`](../ds/trie/trie_test.go)
- LeetCode solutions: [`problems/m15/`](../problems/m15/), with notes in [`README.md`](../problems/m15/README.md)

### Part A: Implementation

Implement a type `Trie` in the package `ds/trie`. Support the full Unicode character set.

Implement the operations that follow:

1. `Insert`: add a word.
2. `Search`: return true if the trie contains a word.
3. `StartsWith`: return true if a word with a given prefix exists.
4. `Delete`: remove a word and remove nodes that are not necessary.
5. `CountWords` and `CountPrefix`.
6. `WithPrefix`: return an iterator over all words with a given prefix in sorted order.
7. `LongestCommonPrefix`.
8. `LongestPrefixOf`: return the longest word in the trie that is a prefix of a given string.
9. `MatchPattern`: return all words that match a pattern with a `.` wildcard.
10. `Len` and `All`.

Implement the types that follow:

1. A generic `TrieMap[V]` that keeps a value for each word.
2. A `RadixTree` that compresses chains of nodes with one child.
3. A `BinaryTrie` for unsigned integers that returns the maximum XOR with a given number.

### Part B: Tests and Benchmarks

1. Test with an empty string, with a word that is a prefix of a different word, and with Unicode text.
2. Test that `Delete` does not remove words that share a prefix.
3. Write a fuzz test that compares `Trie` to a map and a sorted slice.
4. Benchmark node children as a fixed array, as a map, and as a sorted slice. Use an English word list.
5. Compare the memory use of `Trie` and `RadixTree` for the same word list.

### Part C: Design Questions

1. What are the time and space costs of each storage choice for the children of a node?
2. Why does a Go string not index characters? How does this affect your trie?
3. When is a hash map a better choice than a trie for a set of strings?
4. How does a radix tree reduce memory use?
5. Which HTTP routers in Go use a radix tree? Why?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 208 | Implement Trie (Prefix Tree) | Medium |  | [`p208.go`](../problems/m15/p208.go) |
| 2 | 211 | Design Add and Search Words Data Structure | Medium |  | [`p211.go`](../problems/m15/p211.go) |
| 3 | 648 | Replace Words | Medium |  | [`p648.go`](../problems/m15/p648.go) |
| 4 | 677 | Map Sum Pairs | Medium |  | [`p677.go`](../problems/m15/p677.go) |
| 5 | 720 | Longest Word in Dictionary | Medium |  | [`p720.go`](../problems/m15/p720.go) |
| 6 | 1268 | Search Suggestions System | Medium |  | [`p1268.go`](../problems/m15/p1268.go) |
| 7 | 421 | Maximum XOR of Two Numbers in an Array | Medium |  | [`p421.go`](../problems/m15/p421.go) |
| 8 | 212 | Word Search II | Hard |  | [`p212.go`](../problems/m15/p212.go) |
| 9 | 745 | Prefix and Suffix Search | Hard |  | [`p745.go`](../problems/m15/p745.go) |
| 10 | 642 | Design Search Autocomplete System | Hard | Premium | [`p642.go`](../problems/m15/p642.go) |

### Part E: Stretch Challenge

Implement an HTTP request router on your `RadixTree`. Support static paths, named parameters, and a catch-all segment. Compare its speed with `http.ServeMux`.

**Why it matters:** A router is the standard real-world use of a radix tree. The task combines a data structure with an API that other people will use.

**Approach:**

1. Split a route into segments. A node is one of three kinds: static (`/users`), parameter (`/:id`), or catch-all (`/*path`).
2. Lookup priority: static, then parameter, then catch-all. When a static branch fails deeper in the path, go back and try the next kind.
3. API: `Handle(method, pattern, handler)` and `Lookup(method, path) (handler, params)`. Return the parameters in a slice, not a map, to avoid allocations.
4. Define the errors: two different parameter names in the same position, a catch-all that is not last, a repeated route.
5. Compare with `http.ServeMux`. Go 1.22 and newer support `{name}` and `{rest...}` patterns, so both routers can use the same routes.

**Measure and verify:**

- A route set with a few hundred routes, like the route list of a large public API.
- ns/op and allocs/op for lookup. Aim for zero allocations.
- Tests: static against parameter at the same position, trailing slash policy, an empty segment, and a very long path.

**Where to put it:** `stretch/m15/`

---

## Module 16: Segment Tree

**Objective:** Implement a segment tree for range queries and range updates.

**Go files:**

- Implementation: [`ds/segtree/segtree.go`](../ds/segtree/segtree.go)
- Tests: [`ds/segtree/segtree_test.go`](../ds/segtree/segtree_test.go)
- LeetCode solutions: [`problems/m16/`](../problems/m16/), with notes in [`README.md`](../problems/m16/README.md)

### Part A: Implementation

Implement a generic type `SegmentTree[T]` in the package `ds/segtree`. The constructor must accept a slice, an associative combine function, and an identity value.

Implement the operations that follow:

1. `Build` in O(n) time.
2. `Query`: return the combined value of a range in O(log n) time.
3. `Update`: change one value in O(log n) time.
4. A recursive version and an iterative (bottom-up) version.

Implement the types that follow:

1. `LazySegmentTree`: a segment tree that supports range add and range assign in O(log n) time.
2. `DynamicSegmentTree`: a segment tree that creates nodes only when necessary. It must support a range of 0 to 10^9.

### Part B: Tests and Benchmarks

1. Write a fuzz test that compares each tree to a simple slice model.
2. Test with sum, minimum, maximum, and greatest common divisor as combine functions.
3. Test ranges with a length of one and ranges that cover the full slice.
4. Benchmark the recursive version against the iterative version.

### Part C: Design Questions

1. Why does a segment tree need up to 4n nodes in the recursive layout?
2. Which properties must the combine function have? Why?
3. What does lazy propagation delay? When must the tree push the delayed work down?
4. When is a prefix sum array a better choice than a segment tree?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 303 | Range Sum Query - Immutable | Easy |  | [`p303.go`](../problems/m16/p303.go) |
| 2 | 307 | Range Sum Query - Mutable | Medium |  | [`p307.go`](../problems/m16/p307.go) |
| 3 | 218 | The Skyline Problem | Hard |  | [`p218.go`](../problems/m16/p218.go) |
| 4 | 493 | Reverse Pairs | Hard |  | [`p493.go`](../problems/m16/p493.go) |
| 5 | 850 | Rectangle Area II | Hard |  | [`p850.go`](../problems/m16/p850.go) |
| 6 | 1157 | Online Majority Element In Subarray | Hard |  | [`p1157.go`](../problems/m16/p1157.go) |
| 7 | 2286 | Booking Concert Tickets in Groups | Hard |  | [`p2286.go`](../problems/m16/p2286.go) |
| 8 | 2407 | Longest Increasing Subsequence II | Hard |  | [`p2407.go`](../problems/m16/p2407.go) |
| 9 | 308 | Range Sum Query 2D - Mutable | Hard | Premium | [`p308.go`](../problems/m16/p308.go) |

### Part E: Stretch Challenge

Implement a persistent segment tree. Use it to answer "kth smallest value in a range" queries.

**Why it matters:** A persistent segment tree answers questions about any earlier version. With one version for each prefix of an array, it answers range-order queries that a normal segment tree cannot.

**Approach:**

1. Compress the values to ranks `0..m-1`.
2. Build `root[0]` as an empty tree. Build `root[i+1]` from `root[i]` by adding 1 to the count at the rank of `a[i]`. Copy only the O(log m) nodes on the path.
3. For the query (`l`, `r`, `k`), walk down `root[r+1]` and `root[l]` together. Let `c = count(left of r) - count(left of l)`. If `k <= c`, go left. Otherwise subtract `c` from `k` and go right.
4. Each query takes O(log m) time. The structure uses O(n log m) memory.

**Measure and verify:**

- A test that compares every answer with sorting the sub-slice.
- Memory and build time for n = 100,000 and n = 1,000,000.
- Query time compared with sorting the range for each query.

**Where to put it:** `stretch/m16/`

---

## Module 17: Fenwick Tree

**Objective:** Implement a Fenwick tree (binary indexed tree) for prefix queries.

**Go files:**

- Implementation: [`ds/fenwick/fenwick.go`](../ds/fenwick/fenwick.go)
- Tests: [`ds/fenwick/fenwick_test.go`](../ds/fenwick/fenwick_test.go)
- LeetCode solutions: [`problems/m17/`](../problems/m17/), with notes in [`README.md`](../problems/m17/README.md)

### Part A: Implementation

Implement a generic type `Fenwick[T]` in the package `ds/fenwick`. Use a numeric type constraint.

Implement the operations that follow:

1. `Build` in O(n) time.
2. `Add`: add a value at an index.
3. `PrefixSum`: return the sum of the first i values.
4. `RangeSum`: return the sum of a range.
5. `LowerBound`: return the smallest index with a prefix sum greater than or equal to a given value.
6. A version that supports range add and point query.
7. A version that supports range add and range sum.
8. A two-dimensional version.

### Part B: Tests and Benchmarks

1. Write a fuzz test that compares each version to a simple slice model.
2. Test `LowerBound` with values less than the first sum and more than the total sum.
3. Benchmark `Fenwick[T]` against your `SegmentTree[T]` for point update and range sum.

### Part C: Design Questions

1. What does the expression `i & -i` calculate? Why is it the core of the Fenwick tree?
2. Which queries can a Fenwick tree not answer that a segment tree can answer?
3. Why does a Fenwick tree use less memory than a segment tree?
4. How do you use coordinate compression with a Fenwick tree?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 307 | Range Sum Query - Mutable | Medium | Solve it again with a Fenwick tree. | [`p307.go`](../problems/m17/p307.go) |
| 2 | 1409 | Queries on a Permutation With Key | Medium |  | [`p1409.go`](../problems/m17/p1409.go) |
| 3 | 315 | Count of Smaller Numbers After Self | Hard | Solve it again with a Fenwick tree. | [`p315.go`](../problems/m17/p315.go) |
| 4 | 493 | Reverse Pairs | Hard | Solve it again with a Fenwick tree. | [`p493.go`](../problems/m17/p493.go) |
| 5 | 1505 | Minimum Possible Integer After at Most K Adjacent Swaps On Digits | Hard |  | [`p1505.go`](../problems/m17/p1505.go) |
| 6 | 1649 | Create Sorted Array through Instructions | Hard |  | [`p1649.go`](../problems/m17/p1649.go) |
| 7 | 2179 | Count Good Triplets in an Array | Hard |  | [`p2179.go`](../problems/m17/p2179.go) |
| 8 | 2426 | Number of Pairs Satisfying Inequality | Hard |  | [`p2426.go`](../problems/m17/p2426.go) |
| 9 | 2659 | Make Array Empty | Hard |  | [`p2659.go`](../problems/m17/p2659.go) |

### Part E: Stretch Challenge

Implement an order-statistics set with a Fenwick tree and coordinate compression. Support `Insert`, `Delete`, `Rank`, and `Select`. Compare it with your AVL tree.

**Why it matters:** A Fenwick tree is small and fast, but it stores counts for a fixed universe. This task shows how far you can go with it and where the AVL tree is the better choice.

**Approach:**

1. Compress the universe: sort the values that can appear. The Fenwick tree holds one count for each rank.
2. `Insert` and `Delete` add +1 or -1 at the rank. Keep a presence array so a repeated insert does not count twice.
3. `Rank(x)` is the number of elements less than `x`. Find the rank of `x` in the sorted universe with binary search, then take the prefix sum of the ranks before it.
4. `Select(k)` uses binary lifting on the tree. Start with `pos = 0` and the largest power of two that is not more than `n`. For each power `pw` from large to small: if `pos+pw <= n` and `tree[pos+pw] < k`, then `pos += pw` and `k -= tree[pos]`. The answer is rank `pos+1`.
5. Run the same operations on your AVL tree.

**Measure and verify:**

- A test that compares both sets with a sorted slice on random operations.
- Benchmarks for insert, delete, rank, and select with 100,000 and 1,000,000 elements.
- Bytes for each element in both structures.
- The limit: the Fenwick set needs the universe in advance, and the AVL tree does not.

**Where to put it:** `stretch/m17/`

---

## Module 18: Disjoint Set Union

**Objective:** Implement a disjoint set union (union-find) structure.

**Go files:**

- Implementation: [`ds/dsu/dsu.go`](../ds/dsu/dsu.go)
- Tests: [`ds/dsu/dsu_test.go`](../ds/dsu/dsu_test.go)
- LeetCode solutions: [`problems/m18/`](../problems/m18/), with notes in [`README.md`](../problems/m18/README.md)

### Part A: Implementation

Implement a type `DSU` in the package `ds/dsu` for integer elements from 0 to n-1.

Implement the operations that follow:

1. `Find` with path compression. Write a recursive version and an iterative version.
2. `Union` by rank and `Union` by size.
3. `Connected`.
4. `Count`: return the number of sets.
5. `SetSize`: return the size of the set that contains an element.
6. `Groups`: return all sets.

Implement the types that follow:

1. A generic `DSUMap[T]` for `comparable` elements that adds elements when necessary.
2. A `WeightedDSU` that keeps a weight relation between each element and its root.
3. A `RollbackDSU` that can undo the last union operations. It must not use path compression.

### Part B: Tests and Benchmarks

1. Write a fuzz test that compares `DSU` to a simple model with a slice of labels.
2. Test that `Union` of two elements in the same set has no effect.
3. Benchmark `DSU` with and without path compression and union by rank.
4. Measure the maximum tree height in each configuration.

### Part C: Design Questions

1. What is the inverse Ackermann function? Why is it almost constant?
2. Why does `RollbackDSU` not use path compression?
3. When is a DSU a better choice than BFS or DFS for connectivity?
4. Why can a DSU not split a set?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 547 | Number of Provinces | Medium |  | [`p547.go`](../problems/m18/p547.go) |
| 2 | 684 | Redundant Connection | Medium |  | [`p684.go`](../problems/m18/p684.go) |
| 3 | 721 | Accounts Merge | Medium |  | [`p721.go`](../problems/m18/p721.go) |
| 4 | 990 | Satisfiability of Equality Equations | Medium |  | [`p990.go`](../problems/m18/p990.go) |
| 5 | 1319 | Number of Operations to Make Network Connected | Medium |  | [`p1319.go`](../problems/m18/p1319.go) |
| 6 | 1202 | Smallest String With Swaps | Medium |  | [`p1202.go`](../problems/m18/p1202.go) |
| 7 | 959 | Regions Cut By Slashes | Medium |  | [`p959.go`](../problems/m18/p959.go) |
| 8 | 685 | Redundant Connection II | Hard |  | [`p685.go`](../problems/m18/p685.go) |
| 9 | 952 | Largest Component Size by Common Factor | Hard |  | [`p952.go`](../problems/m18/p952.go) |
| 10 | 803 | Bricks Falling When Hit | Hard |  | [`p803.go`](../problems/m18/p803.go) |

### Part E: Stretch Challenge

Solve an offline dynamic connectivity problem with `RollbackDSU`. Support edge additions, edge removals, and connectivity queries in one sequence.

**Why it matters:** Plain DSU supports union but not removal. The offline trick is to treat time as another dimension. This task is a standard technique in competitive programming and in verification tools.

**Approach:**

1. Read the sequence of events: add edge, remove edge, query. Give each edge a life interval `[t_add, t_remove)`. An edge that is never removed lives to the end.
2. Build a segment tree over time. Add each edge to the O(log T) nodes that cover its interval.
3. Walk the time tree depth first. On entry, union the edges of the node and record each change on a stack. At a leaf, answer the query for that time. On exit, roll back to the saved stack size.
4. Use union by size and no path compression. Path compression cannot be undone cheaply, and `Find` takes O(log n) without it.

**Measure and verify:**

- A test that compares every answer with a brute-force version: for each query, build a new DSU from the edges that are alive at that time.
- The time for 100,000 events on a graph of 50,000 vertices.
- A note on why the total time is O((n + m log T) log n).

**Where to put it:** `stretch/m18/`