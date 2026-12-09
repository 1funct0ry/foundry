# 3. Phase 1: Linear Data Structures

## Module 1: Singly Linked List

**Objective:** Implement a generic singly linked list with a full set of operations.

**Go files:**

- Implementation: [`ds/singly/singly.go`](../ds/singly/singly.go)
- Tests: [`ds/singly/singly_test.go`](../ds/singly/singly_test.go)
- LeetCode solutions: [`problems/m01/`](../problems/m01/), with notes in [`README.md`](../problems/m01/README.md)

### Part A: Implementation

Implement a generic type `List[T]` in the package `ds/singly`. The list must keep a pointer to the head node, a pointer to the tail node, and the length.

Implement the operations that follow:

1. `PushFront`: add a value at the head.
2. `PushBack`: add a value at the tail.
3. `InsertAt`: add a value at a given index.
4. `InsertAfter`: add a value after the first node that contains a given value.
5. `InsertSorted`: add a value at the correct position in a sorted list.
6. `PopFront`: remove the head node and return its value.
7. `PopBack`: remove the tail node and return its value.
8. `RemoveAt`: remove the node at a given index.
9. `Remove`: remove the first node that contains a given value.
10. `RemoveAll`: remove all nodes that contain a given value.
11. `RemoveFunc`: remove all nodes for which a predicate function returns true.
12. `Front` and `Back`: return the head value and the tail value.
13. `Get`: return the value at a given index.
14. `Set`: replace the value at a given index.
15. `IndexOf`: return the index of the first node that contains a given value.
16. `Contains`: return true if the list contains a given value.
17. `Find`: return the first value for which a predicate function returns true.
18. `Middle`: return the middle value. Define and document the result for a list with an even length.
19. `NthFromEnd`: return the value of the nth node from the tail.
20. `Len` and `IsEmpty`.
21. `Reverse`: reverse the list in place. Write an iterative version and a recursive version.
22. `ReverseBetween`: reverse the nodes between two given indexes.
23. `RotateLeft` and `RotateRight`: rotate the list by k positions.
24. `RemoveDuplicates`: remove duplicate values from a sorted list.
25. `RemoveDuplicatesUnsorted`: remove duplicate values from an unsorted list.
26. `Split`: divide the list into two lists at a given index.
27. `Concat`: append a second list to the end of the list.
28. `Merge`: merge two sorted lists into one sorted list.
29. `Sort`: sort the list. The sort must be stable and must use O(log n) extra space or less.
30. `IsPalindrome`: return true if the values read the same forward and backward.
31. `HasCycle`: return true if the list contains a cycle.
32. `CycleStart`: return the first node of a cycle.
33. `RemoveCycle`: remove a cycle from the list.
34. `Equal`: compare two lists.
35. `Clone`: make a deep copy of the list structure.
36. `Clear`: remove all nodes.
37. `FromSlice` and `ToSlice`.
38. `All`: return an iterator over the values.
39. `Backward`: return an iterator over the values from tail to head. State its complexity.
40. `String`: return a text representation of the list.

### Part B: Tests and Benchmarks

1. Test each operation on an empty list, a list with one node, and a list with two nodes.
2. Test that the head pointer, the tail pointer, and the length are correct after each operation.
3. Test each operation that takes an index with index 0, the last index, and each invalid index.
4. Write a fuzz test that applies a random sequence of operations to your list and to a slice. Compare the two results after each operation.
5. Write benchmarks for `PushFront`, `PushBack`, `PopFront`, `Get`, and `Sort`.
6. Compare the benchmark results for `PushBack` and `PopFront` with the same operations on `container/list` and on a slice.

### Part C: Design Questions

1. Why does the list keep a tail pointer? Which operations become faster with it?
2. Which operations stay O(n) with a tail pointer? Why?
3. What is the memory cost of each node on a 64-bit system for an `int` value? For a `string` value?
4. How does a linked list affect the CPU cache when compared to a slice?
5. How does a linked list affect the work of the Go garbage collector?
6. When is a linked list a better choice than a slice in a real Go program?
7. Why can the recursive `Reverse` fail on a very long list?
8. Must `Clear` set each node pointer to nil? Give the reason for your answer.
9. Can two goroutines use your list at the same time without a data race? What must you change to make this safe?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 206 | Reverse Linked List | Easy |  | [`p206.go`](../problems/m01/p206.go) |
| 2 | 876 | Middle of the Linked List | Easy |  | [`p876.go`](../problems/m01/p876.go) |
| 3 | 21 | Merge Two Sorted Lists | Easy |  | [`p21.go`](../problems/m01/p21.go) |
| 4 | 141 | Linked List Cycle | Easy |  | [`p141.go`](../problems/m01/p141.go) |
| 5 | 160 | Intersection of Two Linked Lists | Easy |  | [`p160.go`](../problems/m01/p160.go) |
| 6 | 234 | Palindrome Linked List | Easy |  | [`p234.go`](../problems/m01/p234.go) |
| 7 | 19 | Remove Nth Node From End of List | Medium |  | [`p19.go`](../problems/m01/p19.go) |
| 8 | 142 | Linked List Cycle II | Medium |  | [`p142.go`](../problems/m01/p142.go) |
| 9 | 2 | Add Two Numbers | Medium |  | [`p2.go`](../problems/m01/p2.go) |
| 10 | 25 | Reverse Nodes in k-Group | Hard |  | [`p25.go`](../problems/m01/p25.go) |

### Part E: Stretch Challenge

Implement a second version of the list with an arena of nodes in one slice. Use integer indexes in place of pointers. Compare the memory use and the speed of the two versions.

**Why it matters:** A pointer-based list makes one heap object for each node. Each object costs an allocation and gives the garbage collector one more pointer to trace. An arena packs the nodes in one slice, so you can see what the pointers cost and what they buy.

**Approach:**

1. Store the nodes in one `[]node[T]`. A node holds `value T` and `next int32`. Use `-1` as the nil index.
2. Keep a free list of removed slots. Link the free slots through the `next` field so that `PopFront` and `Remove` reuse slots.
3. Grow the slice with `append`. An index stays valid after the slice grows. A pointer to an element does not. Explain why you must not keep element pointers.
4. Run the Module 1 tests on both versions. Move the shared operations behind an interface, or copy the table tests.

**Measure and verify:**

- Bytes for each element and allocations for each element at 1,000 and at 1,000,000 elements. Use `b.ReportAllocs()` and `runtime.ReadMemStats`.
- Time for `PushBack`, a full traversal, and `Sort`.
- The garbage collector pause time with 10,000,000 nodes. Run with `GODEBUG=gctrace=1`.
- One case where the arena loses. For example, a list that grows large, then shrinks: the slice does not shrink.

**Where to put it:** `stretch/m01/`

---

## Module 2: Doubly Linked List

**Objective:** Implement a generic doubly linked list with a full set of operations and a node-based API.

**Go files:**

- Implementation: [`ds/doubly/doubly.go`](../ds/doubly/doubly.go)
- Tests: [`ds/doubly/doubly_test.go`](../ds/doubly/doubly_test.go)
- LeetCode solutions: [`problems/m02/`](../problems/m02/), with notes in [`README.md`](../problems/m02/README.md)

### Part A: Implementation

Implement a generic type `List[T]` and a generic type `Node[T]` in the package `ds/doubly`. Use a sentinel node. A caller must be able to keep a reference to a node and use it later.

Implement the operations that follow:

1. All operations from Module 1 that apply to a doubly linked list.
2. `InsertBefore` and `InsertAfter`: add a value before or after a given node.
3. `MoveToFront` and `MoveToBack`: move a given node to the head or to the tail.
4. `MoveBefore` and `MoveAfter`: move a given node to a position next to a second node.
5. `RemoveNode`: remove a given node in O(1) time.
6. `Next` and `Prev` methods on `Node[T]`.
7. `Swap`: exchange the positions of two given nodes.
8. `Backward`: return an iterator from tail to head in O(n) time.
9. `PushBackList` and `PushFrontList`: add a copy of a second list.
10. A guard that prevents an operation on a node that belongs to a different list.

### Part B: Tests and Benchmarks

1. Test that each `next` link and each `prev` link is correct after each operation.
2. Write a helper function that checks all links of the list. Call it after each operation in the tests.
3. Test each node operation with the head node, the tail node, and a middle node.
4. Test that an operation on a node from a different list has no effect or returns an error.
5. Write a fuzz test that compares your list to a slice.
6. Compare the speed of your list with the speed of `container/list` for the same operations.

### Part C: Design Questions

1. What problem does the sentinel node solve? What does it cost?
2. Why does `container/list` store a pointer to the list in each element?
3. Which operations become O(1) with a doubly linked list but are O(n) with a singly linked list?
4. What is the memory cost of each node when compared to Module 1?
5. Why is it dangerous to return a node to a caller? How does your API prevent misuse?
6. What happens to a removed node if a caller keeps a reference to it?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 707 | Design Linked List | Medium |  | [`p707.go`](../problems/m02/p707.go) |
| 2 | 1472 | Design Browser History | Medium |  | [`p1472.go`](../problems/m02/p1472.go) |
| 3 | 430 | Flatten a Multilevel Doubly Linked List | Medium |  | [`p430.go`](../problems/m02/p430.go) |
| 4 | 92 | Reverse Linked List II | Medium |  | [`p92.go`](../problems/m02/p92.go) |
| 5 | 86 | Partition List | Medium |  | [`p86.go`](../problems/m02/p86.go) |
| 6 | 24 | Swap Nodes in Pairs | Medium |  | [`p24.go`](../problems/m02/p24.go) |
| 7 | 445 | Add Two Numbers II | Medium |  | [`p445.go`](../problems/m02/p445.go) |
| 8 | 138 | Copy List with Random Pointer | Medium |  | [`p138.go`](../problems/m02/p138.go) |
| 9 | 426 | Convert Binary Search Tree to Sorted Doubly Linked List | Medium | Premium | [`p426.go`](../problems/m02/p426.go) |
| 10 | 2296 | Design a Text Editor | Hard |  | [`p2296.go`](../problems/m02/p2296.go) |

### Part E: Stretch Challenge

Implement an XOR linked list with integer indexes in an arena. Each node must keep one link field only. Explain why a pointer-based XOR list is not safe in Go.

**Why it matters:** An XOR list keeps `prev XOR next` in one field, so each node has one link and not two. The trick shows what a doubly linked list really needs, and it shows why the Go runtime cannot allow the trick with real pointers.

**Approach:**

1. Use an arena. Each node holds `value T` and `link uint32`. Reserve index 0 as the nil index.
2. To walk forward, keep two indexes: the previous node and the current node. The next index is `link ^ prev`. Walk backward the same way from the tail.
3. Implement `PushFront`, `PushBack`, `PopFront`, `PopBack`, and an O(1) `Reverse` that swaps the head and the tail.
4. Implement `Remove` for a node when you know one neighbor. Explain why you cannot remove a node when you hold only the node itself.
5. Write the explanation for Go. An XOR of two pointers in a `uintptr` hides the pointers from the garbage collector. The collector can free a node that is still in the list. The rules for `unsafe.Pointer` also forbid keeping a pointer as an integer.

**Measure and verify:**

- Bytes for each node compared with Module 2.
- A fuzz test that compares your list with a slice.
- A short note on which Module 2 operations you lose. `RemoveNode` in O(1) from a node reference is the main one.

**Where to put it:** `stretch/m02/`

---

## Module 3: Circular Linked List

**Objective:** Implement a circular singly linked list and a circular doubly linked list.

**Go files:**

- Implementation: [`ds/circular/circular.go`](../ds/circular/circular.go)
- Tests: [`ds/circular/circular_test.go`](../ds/circular/circular_test.go)
- LeetCode solutions: [`problems/m03/`](../problems/m03/), with notes in [`README.md`](../problems/m03/README.md)

### Part A: Implementation

Implement two generic types in the package `ds/circular`: `SinglyList[T]` and `DoublyList[T]`. Keep only one external pointer in `SinglyList[T]`, a pointer to the tail node.

Implement the operations that follow for each type:

1. `PushFront`, `PushBack`, `PopFront`, and `PopBack`.
2. `InsertAt`, `RemoveAt`, and `Remove`.
3. `Get`, `IndexOf`, and `Contains`.
4. `Len` and `IsEmpty`.
5. `Rotate`: move the start position by k nodes in O(k) time.
6. `Split`: divide the list into two circular lists of equal size.
7. `Josephus`: remove each kth node until one node stays. Return the order of removal.
8. `IsCircular`: a function that checks if a given linked list is circular.
9. `All`: return an iterator that stops after one full cycle.
10. `Cycle`: return an iterator that does not stop. The caller must stop it.
11. `Reverse`, `Clone`, `Equal`, `Clear`, `FromSlice`, `ToSlice`, and `String`.

### Part B: Tests and Benchmarks

1. Test that the last node always links to the first node after each operation.
2. Test each operation on a list with one node. The node must link to itself.
3. Test that `All` stops after exactly one cycle.
4. Test that a caller can stop `Cycle` early.
5. Test `Josephus` with known results for small inputs.
6. Write a fuzz test that compares each list to a slice.

### Part C: Design Questions

1. Why is a tail pointer enough to get O(1) access to the head and to the tail?
2. How can an infinite loop occur in a circular list? How does your code prevent it?
3. Name three real systems that use a circular structure.
4. What is the difference between a circular linked list and a ring buffer?
5. What does the Go garbage collector do with a circular list that a program does not use any more?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 202 | Happy Number | Easy |  | [`p202.go`](../problems/m03/p202.go) |
| 2 | 61 | Rotate List | Medium |  | [`p61.go`](../problems/m03/p61.go) |
| 3 | 143 | Reorder List | Medium |  | [`p143.go`](../problems/m03/p143.go) |
| 4 | 328 | Odd Even Linked List | Medium |  | [`p328.go`](../problems/m03/p328.go) |
| 5 | 287 | Find the Duplicate Number | Medium |  | [`p287.go`](../problems/m03/p287.go) |
| 6 | 457 | Circular Array Loop | Medium |  | [`p457.go`](../problems/m03/p457.go) |
| 7 | 622 | Design Circular Queue | Medium |  | [`p622.go`](../problems/m03/p622.go) |
| 8 | 1823 | Find the Winner of the Circular Game | Medium |  | [`p1823.go`](../problems/m03/p1823.go) |
| 9 | 708 | Insert into a Sorted Circular Linked List | Medium | Premium | [`p708.go`](../problems/m03/p708.go) |

### Part E: Stretch Challenge

Implement a round-robin scheduler with your circular list. The scheduler must add tasks, remove tasks, and give each task a time slot in turn.

**Why it matters:** A circular list fits any problem where the next item after the last item is the first item. A scheduler tests this well because it must remove the current item while it walks the list.

**Approach:**

1. Model a task as `Task{ID, Remaining}`. Keep the tasks in your circular list and keep a cursor to the current task.
2. Write `Tick(quantum)`. It runs the current task for `min(quantum, Remaining)`, subtracts that time, removes the task when `Remaining` is zero, and moves the cursor to the next task.
3. Add a new task just before the cursor. The new task then runs at the end of the current round.
4. Make removal of the current task safe. The scheduler must not skip the next task.
5. Use a simulated clock and not `time.Sleep`. The tests are then fast and exact.

**Measure and verify:**

- Tests for: one task, tasks that finish in the middle of a round, a task added during a round, a task removed during a round, and an empty scheduler.
- A printed timeline (one line for each time slot) for three tasks.
- The average wait time for quantum values of 1, 2, 4, and 8. Explain the trend.

**Where to put it:** `stretch/m03/`

---

## Module 4: Stack

**Objective:** Implement a generic stack with two different storage types.

**Go files:**

- Implementation: [`ds/stack/stack.go`](../ds/stack/stack.go)
- Tests: [`ds/stack/stack_test.go`](../ds/stack/stack_test.go)
- LeetCode solutions: [`problems/m04/`](../problems/m04/), with notes in [`README.md`](../problems/m04/README.md)

### Part A: Implementation

Implement two generic types in the package `ds/stack`: `SliceStack[T]` and `ListStack[T]`. Use a slice for `SliceStack[T]`. Use your singly linked list for `ListStack[T]`.

Implement the operations that follow for each type:

1. `Push`: add a value to the top.
2. `Pop`: remove the top value and return it with an `ok` result.
3. `Peek`: return the top value without removal.
4. `Len`, `IsEmpty`, and `Clear`.
5. `All`: return an iterator from the top to the bottom.
6. `String`.

Implement the types that follow:

1. `MinStack[T]`: a stack that returns the minimum value in O(1) time.
2. `MaxStack[T]`: a stack that returns and removes the maximum value.
3. `BoundedStack[T]`: a stack with a fixed capacity. `Push` must return an error when the stack is full.

Implement the functions that follow with your stack:

1. A function that checks if brackets in a string are balanced.
2. A function that converts an infix expression to postfix notation.
3. A function that calculates the result of a postfix expression.
4. A function that sorts a stack with one extra stack only.

### Part B: Tests and Benchmarks

1. Test the order of values after a sequence of `Push` and `Pop` operations.
2. Test `Pop` and `Peek` on an empty stack.
3. Test that `SliceStack[T]` does not keep references to removed values.
4. Benchmark `Push` and `Pop` for both types. Compare the results and the allocations.
5. Write a fuzz test for the expression functions.

### Part C: Design Questions

1. Why must `Pop` on `SliceStack[T]` set the removed slot to the zero value?
2. When does the slice in `SliceStack[T]` shrink? Must it shrink?
3. Which type is faster in your benchmarks? Explain the result.
4. How does the Go runtime use a stack for each goroutine? How does it grow?
5. Why can a recursive function fail with a stack overflow? How can an explicit stack prevent this?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 20 | Valid Parentheses | Easy |  | [`p20.go`](../problems/m04/p20.go) |
| 2 | 232 | Implement Queue using Stacks | Easy |  | [`p232.go`](../problems/m04/p232.go) |
| 3 | 225 | Implement Stack using Queues | Easy |  | [`p225.go`](../problems/m04/p225.go) |
| 4 | 155 | Min Stack | Medium |  | [`p155.go`](../problems/m04/p155.go) |
| 5 | 150 | Evaluate Reverse Polish Notation | Medium |  | [`p150.go`](../problems/m04/p150.go) |
| 6 | 71 | Simplify Path | Medium |  | [`p71.go`](../problems/m04/p71.go) |
| 7 | 394 | Decode String | Medium |  | [`p394.go`](../problems/m04/p394.go) |
| 8 | 735 | Asteroid Collision | Medium |  | [`p735.go`](../problems/m04/p735.go) |
| 9 | 224 | Basic Calculator | Hard |  | [`p224.go`](../problems/m04/p224.go) |
| 10 | 32 | Longest Valid Parentheses | Hard |  | [`p32.go`](../problems/m04/p32.go) |

### Part E: Stretch Challenge

Implement a stack that is safe for concurrent use with a mutex. Then implement a lock-free stack with `sync/atomic`. Compare the speed of the two stacks with many goroutines. Explain the ABA problem and how Go affects it.

**Why it matters:** Shared stacks are a common source of contention. This exercise compares a lock with an atomic compare-and-swap loop, and it shows how a garbage-collected language changes a classic lock-free bug.

**Approach:**

1. Write `MutexStack[T]`. It wraps `SliceStack[T]` with a `sync.Mutex`.
2. Write a Treiber stack. Keep the head in an `atomic.Pointer[node[T]]`. `Push` reads the head, sets `new.next`, and calls `CompareAndSwap(old, new)` in a loop. `Pop` does the same with `old.next`.
3. Benchmark both stacks with `b.RunParallel` for 1, 4, 16, and 64 goroutines. Use a mix of pushes and pops.
4. Explain the ABA problem. A thread reads head `A` and stops. Other threads pop `A`, pop `B`, and push `A` again. The compare-and-swap of the first thread succeeds, but `A.next` is old. In Go the collector does not reuse the memory of a node while a goroutine holds a pointer to it. So the problem does not occur with fresh allocations.
5. Show that the problem returns when you recycle nodes yourself with a free list or `sync.Pool`. Fix it with a version counter next to the pointer.

**Measure and verify:**

- Operations per second for each stack and each goroutine count.
- A clean run of `go test -race` on both stacks.
- A test that finds the ABA bug in the recycling version. A test that passes after the fix.

**Where to put it:** `stretch/m04/`

---

## Module 5: Queue

**Objective:** Implement a generic FIFO queue with three different storage types.

**Go files:**

- Implementation: [`ds/queue/queue.go`](../ds/queue/queue.go)
- Tests: [`ds/queue/queue_test.go`](../ds/queue/queue_test.go)
- LeetCode solutions: [`problems/m05/`](../problems/m05/), with notes in [`README.md`](../problems/m05/README.md)

### Part A: Implementation

Implement three generic types in the package `ds/queue`:

1. `SliceQueue[T]`: a queue on a slice.
2. `RingQueue[T]`: a queue on a ring buffer that grows when it is full.
3. `StackQueue[T]`: a queue with two stacks from Module 4.

Implement the operations that follow for each type:

1. `Enqueue`: add a value at the back.
2. `Dequeue`: remove the front value and return it with an `ok` result.
3. `Front` and `Back`: return the front value and the back value.
4. `Len`, `IsEmpty`, and `Clear`.
5. `All`: return an iterator from the front to the back.
6. `String`.

Implement the types that follow:

1. `BoundedQueue[T]`: a ring buffer with a fixed capacity. `Enqueue` must return an error when the queue is full.
2. `OverwriteQueue[T]`: a ring buffer with a fixed capacity that replaces the oldest value when it is full.
3. A queue on a buffered channel. Document its limits.

### Part B: Tests and Benchmarks

1. Test the order of values after a sequence of `Enqueue` and `Dequeue` operations.
2. Test `RingQueue[T]` when the front index wraps around the end of the buffer.
3. Test `RingQueue[T]` when it grows while the front index is not 0.
4. Test that `SliceQueue[T]` does not leak memory after many operations.
5. Benchmark all queue types with the same workload. Compare the results and the allocations.

### Part C: Design Questions

1. What memory problem occurs when a slice queue removes values with `q = q[1:]`?
2. Why is the capacity of a ring buffer often a power of two?
3. What is the amortized cost of `Dequeue` in `StackQueue[T]`? Prove it.
4. When is a buffered channel a good queue? When is it a bad queue?
5. How does a ring buffer improve the use of the CPU cache?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 933 | Number of Recent Calls | Easy |  | [`p933.go`](../problems/m05/p933.go) |
| 2 | 1700 | Number of Students Unable to Eat Lunch | Easy |  | [`p1700.go`](../problems/m05/p1700.go) |
| 3 | 2073 | Time Needed to Buy Tickets | Easy |  | [`p2073.go`](../problems/m05/p2073.go) |
| 4 | 346 | Moving Average from Data Stream | Easy | Premium | [`p346.go`](../problems/m05/p346.go) |
| 5 | 649 | Dota2 Senate | Medium |  | [`p649.go`](../problems/m05/p649.go) |
| 6 | 950 | Reveal Cards In Increasing Order | Medium |  | [`p950.go`](../problems/m05/p950.go) |
| 7 | 994 | Rotting Oranges | Medium |  | [`p994.go`](../problems/m05/p994.go) |
| 8 | 752 | Open the Lock | Medium |  | [`p752.go`](../problems/m05/p752.go) |
| 9 | 1670 | Design Front Middle Back Queue | Medium |  | [`p1670.go`](../problems/m05/p1670.go) |
| 10 | 362 | Design Hit Counter | Medium | Premium | [`p362.go`](../problems/m05/p362.go) |

### Part E: Stretch Challenge

Implement a bounded blocking queue for many producers and many consumers. Use `sync.Mutex` and `sync.Cond`. Then implement the same queue with channels only. Compare the two implementations.

**Why it matters:** A bounded blocking queue is the base of every worker pool. The two implementations make different trade-offs, and the difference shows when you need timeouts and cancellation.

**Approach:**

1. Condition version: one `sync.Mutex`, two `sync.Cond` values (`notEmpty`, `notFull`), and a ring buffer. Wait inside a `for` loop, not an `if`. Call `Signal` after each change.
2. Channel version: a buffered `chan T`. Define what `Close` means when many producers exist. Use a done channel and `sync.Once`, because a send on a closed channel panics.
3. Add a context to `Put` and `Get`. This is easy with channels because you can use `select`. Explain why it is hard with `sync.Cond`, which you cannot use in a `select`.
4. Test with N producers and M consumers. Check that each item arrives exactly once and that no goroutine leaks after `Close`.

**Measure and verify:**

- Throughput for capacities 1, 16, and 1,024 and for 1, 4, and 16 producers and consumers.
- A clean run of `go test -race`.
- A short table that compares the two versions: lines of code, cancellation support, throughput, and fairness.

**Where to put it:** `stretch/m05/`

---

## Module 6: Deque

**Objective:** Implement a generic double-ended queue and use it for sliding window problems.

**Go files:**

- Implementation: [`ds/deque/deque.go`](../ds/deque/deque.go)
- Tests: [`ds/deque/deque_test.go`](../ds/deque/deque_test.go)
- LeetCode solutions: [`problems/m06/`](../problems/m06/), with notes in [`README.md`](../problems/m06/README.md)

### Part A: Implementation

Implement a generic type `Deque[T]` in the package `ds/deque`. Use a ring buffer that grows and shrinks.

Implement the operations that follow:

1. `PushFront`, `PushBack`, `PopFront`, and `PopBack`.
2. `Front` and `Back`.
3. `At`: return the value at a given index in O(1) time.
4. `Set`: replace the value at a given index.
5. `Insert` and `Remove` at a given index.
6. `Rotate`: rotate the deque by k positions.
7. `Len`, `Cap`, `IsEmpty`, and `Clear`.
8. `Grow`: make sure that the deque has space for n more values.
9. `All` and `Backward`.
10. `String`.

Implement a second version of `Deque[T]` on your doubly linked list from Module 2.

Implement a type `MonotonicDeque[T]` that keeps its values in decreasing order. It must return the maximum value of a sliding window in O(1) amortized time.

### Part B: Tests and Benchmarks

1. Test all operations when the front index wraps around the end of the buffer.
2. Test that the deque shrinks when its length becomes small.
3. Test `At` with each valid index and each invalid index.
4. Write a fuzz test that compares your deque to a slice.
5. Benchmark the two versions of `Deque[T]`. Compare the results.

### Part C: Design Questions

1. Why is a deque a better choice than a slice for a work-stealing scheduler?
2. When must the deque shrink? How do you prevent repeated grow and shrink operations at one size?
3. Why is the total work of `MonotonicDeque[T]` O(n) for n values?
4. How does Python `collections.deque` store its values? How does your design compare?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 1047 | Remove All Adjacent Duplicates In String | Easy |  | [`p1047.go`](../problems/m06/p1047.go) |
| 2 | 641 | Design Circular Deque | Medium |  | [`p641.go`](../problems/m06/p641.go) |
| 3 | 918 | Maximum Sum Circular Subarray | Medium |  | [`p918.go`](../problems/m06/p918.go) |
| 4 | 1438 | Longest Continuous Subarray With Absolute Diff Less Than or Equal to Limit | Medium |  | [`p1438.go`](../problems/m06/p1438.go) |
| 5 | 1696 | Jump Game VI | Medium |  | [`p1696.go`](../problems/m06/p1696.go) |
| 6 | 1871 | Jump Game VII | Medium |  | [`p1871.go`](../problems/m06/p1871.go) |
| 7 | 239 | Sliding Window Maximum | Hard |  | [`p239.go`](../problems/m06/p239.go) |
| 8 | 862 | Shortest Subarray with Sum at Least K | Hard |  | [`p862.go`](../problems/m06/p862.go) |
| 9 | 1499 | Max Value of Equation | Hard |  | [`p1499.go`](../problems/m06/p1499.go) |
| 10 | 2398 | Maximum Number of Robots Within Budget | Hard |  | [`p2398.go`](../problems/m06/p2398.go) |

### Part E: Stretch Challenge

Implement a work-stealing scheduler. Give each worker goroutine its own deque. A worker that has no work must take work from the other end of the deque of a different worker.

**Why it matters:** A work-stealing scheduler is the design behind the Go runtime scheduler and many fork-join libraries. The deque is the central part: the owner uses one end and the thieves use the other end.

**Approach:**

1. Give each worker a `Deque[func()]` with its own mutex. The owner pushes and pops at the back, so the newest task runs first and its data is still in the cache.
2. A worker with an empty deque picks a random victim and takes one task from the victim's front. The front holds the oldest task, which is usually the largest piece of work.
3. When a worker finds no task after some attempts, it parks. Wake parked workers when new work arrives.
4. Track the number of unfinished tasks with an atomic counter. Stop the workers when the counter reaches zero.
5. Use a recursive workload for the test: a parallel Fibonacci or a parallel sum of a tree. Each task adds its subtasks to its own deque.

**Measure and verify:**

- Speedup for 1, 2, 4, and 8 workers compared with one shared queue behind one mutex.
- The number of steals for each run.
- A note on what a lock-free Chase-Lev deque would change. You do not need to implement it.

**Where to put it:** `stretch/m06/`

---

## Module 7: Monotonic Stack

**Objective:** Use a monotonic stack to solve "next greater" and "previous smaller" problems in linear time.

**Go files:**

- Implementation: [`algo/monotonic/monotonic.go`](../algo/monotonic/monotonic.go)
- Tests: [`algo/monotonic/monotonic_test.go`](../algo/monotonic/monotonic_test.go)
- LeetCode solutions: [`problems/m07/`](../problems/m07/), with notes in [`README.md`](../problems/m07/README.md)

### Part A: Implementation

Implement the generic functions that follow in the package `algo/monotonic`:

1. `NextGreater`: return the index of the next greater value for each value in a slice.
2. `NextSmaller`: return the index of the next smaller value for each value.
3. `PrevGreater`: return the index of the previous greater value for each value.
4. `PrevSmaller`: return the index of the previous smaller value for each value.
5. `NextGreaterCircular`: do the same as `NextGreater` for a circular slice.
6. `SpanLengths`: return the number of consecutive previous values that are smaller than or equal to each value.

Each function must run in O(n) time. Each function must use a stack from Module 4.

### Part B: Tests and Benchmarks

1. Compare each function to a simple O(n²) reference function in a fuzz test.
2. Test each function with equal values. Document how each function handles equal values.
3. Test each function with an empty slice, a sorted slice, and a reverse-sorted slice.
4. Benchmark each function against its O(n²) reference function.

### Part C: Design Questions

1. Why does each index enter and leave the stack at most one time?
2. When must the stack keep values in increasing order? When in decreasing order?
3. How does the handling of equal values change the result of a "sum of subarray minimums" problem?
4. Why does a circular problem need two passes over the slice?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 496 | Next Greater Element I | Easy |  | [`p496.go`](../problems/m07/p496.go) |
| 2 | 503 | Next Greater Element II | Medium |  | [`p503.go`](../problems/m07/p503.go) |
| 3 | 739 | Daily Temperatures | Medium |  | [`p739.go`](../problems/m07/p739.go) |
| 4 | 901 | Online Stock Span | Medium |  | [`p901.go`](../problems/m07/p901.go) |
| 5 | 907 | Sum of Subarray Minimums | Medium |  | [`p907.go`](../problems/m07/p907.go) |
| 6 | 402 | Remove K Digits | Medium |  | [`p402.go`](../problems/m07/p402.go) |
| 7 | 316 | Remove Duplicate Letters | Medium |  | [`p316.go`](../problems/m07/p316.go) |
| 8 | 42 | Trapping Rain Water | Hard |  | [`p42.go`](../problems/m07/p42.go) |
| 9 | 84 | Largest Rectangle in Histogram | Hard |  | [`p84.go`](../problems/m07/p84.go) |
| 10 | 85 | Maximal Rectangle | Hard |  | [`p85.go`](../problems/m07/p85.go) |

### Part E: Stretch Challenge

Find a different solution for Problem 42 that does not use a stack. Compare the time, the space, and the clarity of the two solutions.

**Why it matters:** Problem 42 (Trapping Rain Water) has several correct solutions. Comparing them shows that a stack is one tool among several and that the best tool depends on the constraints.

**Approach:**

1. Write the two-pointer solution. Keep `left`, `right`, `leftMax`, and `rightMax`. Move the pointer on the side with the lower maximum. This uses O(1) extra space.
2. Write the prefix and suffix maximum solution. It uses two arrays and is the easiest to read.
3. Keep your monotonic stack solution. It adds water in horizontal layers.
4. Write a fuzz test that checks that all three solutions return the same answer.

**Measure and verify:**

- Benchmarks on 1,000,000 values for random data, a rising slope, and a deep valley.
- A table of time, extra space, and your own opinion on clarity.
- Two sentences for each solution that explain why it is correct.

**Where to put it:** `stretch/m07/`