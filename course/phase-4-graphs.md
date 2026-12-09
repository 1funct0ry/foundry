# 6. Phase 4: Graphs

## Module 19: Graph Representation, BFS, and DFS

**Objective:** Implement a generic graph and the two basic graph searches.

**Go files:**

- Implementation: [`ds/graph/graph.go`](../ds/graph/graph.go)
- Tests: [`ds/graph/graph_test.go`](../ds/graph/graph_test.go)
- LeetCode solutions: [`problems/m19/`](../problems/m19/), with notes in [`README.md`](../problems/m19/README.md)

### Part A: Implementation

Implement a generic type `Graph[V]` in the package `ds/graph`. Use `comparable` for the vertex type. Support directed graphs, undirected graphs, and weighted edges.

Implement the operations that follow:

1. `AddVertex`, `RemoveVertex`, `AddEdge`, and `RemoveEdge`.
2. `HasVertex`, `HasEdge`, and `Weight`.
3. `Neighbors`: return an iterator over the neighbors of a vertex.
4. `Vertices` and `Edges`: return iterators.
5. `Order` and `Size`: return the number of vertices and the number of edges.
6. `InDegree` and `OutDegree`.
7. `Transpose`: return the graph with all edges reversed.
8. `BFS`: return an iterator over vertices in breadth-first order.
9. `DFS`: return an iterator over vertices in depth-first order. Write a recursive version and an iterative version.
10. `ShortestPathUnweighted`: return the path with the fewest edges between two vertices.
11. `HasPath`.
12. `ConnectedComponents`.
13. `HasCycle`: one version for directed graphs and one version for undirected graphs.
14. `AllPaths`: return all simple paths between two vertices.
15. `String`: print the graph in DOT format.

Implement three storage types: an adjacency list, an adjacency matrix, and an edge list. Extract a `Graph` interface that all three satisfy.

Implement a `Grid` helper type for problems with a two-dimensional grid. It must supply the neighbors of a cell.

### Part B: Tests and Benchmarks

1. Test each operation on an empty graph, a graph with one vertex, a disconnected graph, and a complete graph.
2. Test `HasCycle` with self-loops and with parallel edges.
3. Test that `BFS` and `DFS` visit each reachable vertex exactly one time.
4. Benchmark `HasEdge` and `Neighbors` for each storage type on a sparse graph and on a dense graph.

### Part C: Design Questions

1. Which storage type is best for a sparse graph? For a dense graph? Why?
2. Why does BFS find the shortest path in an unweighted graph? Prove it.
3. Why is cycle detection different for directed graphs and undirected graphs?
4. What is the maximum recursion depth of a recursive DFS? When must you use the iterative version?
5. How do you make the iteration order of your graph deterministic? Why is this important for tests?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 733 | Flood Fill | Easy |  | [`p733.go`](../problems/m19/p733.go) |
| 2 | 1971 | Find if Path Exists in Graph | Easy |  | [`p1971.go`](../problems/m19/p1971.go) |
| 3 | 200 | Number of Islands | Medium |  | [`p200.go`](../problems/m19/p200.go) |
| 4 | 695 | Max Area of Island | Medium |  | [`p695.go`](../problems/m19/p695.go) |
| 5 | 133 | Clone Graph | Medium |  | [`p133.go`](../problems/m19/p133.go) |
| 6 | 417 | Pacific Atlantic Water Flow | Medium |  | [`p417.go`](../problems/m19/p417.go) |
| 7 | 130 | Surrounded Regions | Medium |  | [`p130.go`](../problems/m19/p130.go) |
| 8 | 542 | 01 Matrix | Medium |  | [`p542.go`](../problems/m19/p542.go) |
| 9 | 797 | All Paths From Source to Target | Medium |  | [`p797.go`](../problems/m19/p797.go) |
| 10 | 127 | Word Ladder | Hard |  | [`p127.go`](../problems/m19/p127.go) |

### Part E: Stretch Challenge

Implement a bidirectional BFS. Compare its speed with a normal BFS on Problem 127.

**Why it matters:** If the branching factor is `b` and the path length is `d`, a normal search visits about `b^d` nodes. Two searches that meet in the middle visit about `2 * b^(d/2)`. The gain can be very large.

**Approach:**

1. Keep two frontier sets, one from the start word and one from the end word.
2. At each step expand the smaller frontier. Stop when a word is in both sets. The answer is the sum of the two depths.
3. Compute the neighbors with wildcard buckets: `h*t` maps to all words of the form `h?t`. Build the map once and use it in both directions.
4. Fuzz test that the bidirectional answer equals the normal BFS answer, including the case of no path.

**Measure and verify:**

- Nodes visited and time on random dictionaries of 1,000, 10,000, and 100,000 words.
- One case where it does not help: a graph with a long chain, or no path at all.
- A short note on why expanding the smaller frontier matters.

**Where to put it:** `stretch/m19/`

---

## Module 20: Topological Sort

**Objective:** Implement topological sort for directed acyclic graphs.

**Go files:**

- Implementation: [`algo/topo/topo.go`](../algo/topo/topo.go)
- Tests: [`algo/topo/topo_test.go`](../algo/topo/topo_test.go)
- LeetCode solutions: [`problems/m20/`](../problems/m20/), with notes in [`README.md`](../problems/m20/README.md)

### Part A: Implementation

Implement the functions that follow in the package `algo/topo`. Use your `Graph[V]` from Module 19.

1. `KahnSort`: a topological sort with in-degrees and a queue.
2. `DFSSort`: a topological sort with depth-first search.
3. `LexicographicSort`: return the smallest topological order in lexicographic order.
4. `AllSorts`: return all topological orders.
5. `IsUniqueOrder`: return true if only one topological order exists.
6. `LongestPath`: return the longest path in a weighted DAG.
7. `Levels`: group the vertices into levels that can run in parallel.

Each function must return an error that names a cycle when the graph is not acyclic.

### Part B: Tests and Benchmarks

1. Write a function that checks if an order is a valid topological order. Use it in all tests.
2. Test each function with a graph that has a cycle. Check that the error names a real cycle.
3. Test with an empty graph and with a graph that has no edges.
4. Benchmark `KahnSort` against `DFSSort` on a large DAG.

### Part C: Design Questions

1. Why does a topological order exist only for a DAG?
2. How do you find the cycle when the sort fails?
3. How does a build tool use a topological sort? How does the Go toolchain order package builds?
4. How does `Levels` help you run tasks in parallel?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 207 | Course Schedule | Medium |  | [`p207.go`](../problems/m20/p207.go) |
| 2 | 210 | Course Schedule II | Medium |  | [`p210.go`](../problems/m20/p210.go) |
| 3 | 310 | Minimum Height Trees | Medium |  | [`p310.go`](../problems/m20/p310.go) |
| 4 | 802 | Find Eventual Safe States | Medium |  | [`p802.go`](../problems/m20/p802.go) |
| 5 | 2115 | Find All Possible Recipes from Given Supplies | Medium |  | [`p2115.go`](../problems/m20/p2115.go) |
| 6 | 1136 | Parallel Courses | Medium | Premium | [`p1136.go`](../problems/m20/p1136.go) |
| 7 | 444 | Sequence Reconstruction | Medium | Premium | [`p444.go`](../problems/m20/p444.go) |
| 8 | 329 | Longest Increasing Path in a Matrix | Hard |  | [`p329.go`](../problems/m20/p329.go) |
| 9 | 1203 | Sort Items by Groups Respecting Dependencies | Hard |  | [`p1203.go`](../problems/m20/p1203.go) |
| 10 | 269 | Alien Dictionary | Hard | Premium | [`p269.go`](../problems/m20/p269.go) |

### Part E: Stretch Challenge

Implement a task runner. It must read tasks and dependencies from a file and run independent tasks in parallel goroutines. It must stop all tasks when one task fails. Use `context.Context` and `errgroup`.

**Why it matters:** This task turns a topological sort into a small build tool, like a tiny `make`. It combines graph code, concurrency, error handling, and cancellation.

**Approach:**

1. Define a simple file format, for example `id: dep1 dep2 | command` on each line. Report the line number for each parse error.
2. Build the graph and check for a cycle before you run anything. Print the cycle in the error.
3. Run with indegree counters. A task whose counter reaches zero goes to a ready channel. Use `errgroup.WithContext` and `SetLimit` to limit the parallel tasks.
4. When a task fails, the group context is cancelled. Run commands with `exec.CommandContext` so that running processes stop. Tasks that did not start must not start.
5. Note: `errgroup` is in `golang.org/x/sync`, which is outside the standard library. Add it with `go get golang.org/x/sync`.
6. Put the command runner behind an interface so that tests use a fake runner.

**Measure and verify:**

- Tests: dependencies run in order, independent tasks overlap in time, a failure stops the other tasks, and a cycle gives a clear error.
- A clean run of `go test -race`.
- A run on a graph of 1,000 tasks with the parallel limit set to 1, 4, and 16.

**Where to put it:** `stretch/m20/`

---

## Module 21: Shortest Paths

**Objective:** Implement the standard shortest path algorithms for weighted graphs.

**Go files:**

- Implementation: [`algo/shortest/shortest.go`](../algo/shortest/shortest.go)
- Tests: [`algo/shortest/shortest_test.go`](../algo/shortest/shortest_test.go)
- LeetCode solutions: [`problems/m21/`](../problems/m21/), with notes in [`README.md`](../problems/m21/README.md)

### Part A: Implementation

Implement the functions that follow in the package `algo/shortest`. Use your `Graph[V]` from Module 19 and your heap from Module 14.

1. `Dijkstra`: return the distances and the paths from one source.
2. `DijkstraTarget`: stop when the algorithm reaches a given target.
3. `BellmanFord`: return the distances from one source. Return an error if a negative cycle is reachable.
4. `SPFA`: the queue-based version of Bellman-Ford.
5. `FloydWarshall`: return the distances between all pairs of vertices.
6. `ZeroOneBFS`: shortest paths for edge weights of 0 and 1 only. Use your deque from Module 6.
7. `DAGShortest`: shortest paths in a DAG in O(V + E) time.
8. `AStar`: shortest path on a grid with a heuristic function as a parameter.
9. `PathTo`: rebuild the path to a vertex from the result of each function.

### Part B: Tests and Benchmarks

1. Compare the results of all single-source functions on random graphs with non-negative weights.
2. Test `BellmanFord` with a negative edge and with a negative cycle.
3. Test with an unreachable vertex.
4. Test `AStar` with a zero heuristic. The result must equal the result of `Dijkstra`.
5. Benchmark `Dijkstra` with your binary heap and with your d-ary heap.

### Part C: Design Questions

1. Why does Dijkstra fail with negative edge weights? Give an example.
2. What is the time complexity of Dijkstra with a binary heap? With an array? When is each better?
3. Why does Dijkstra with a "lazy" heap that keeps old entries still give correct results?
4. Which property must an A* heuristic have to find the shortest path?
5. How does a navigation system find routes on a graph with millions of vertices?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 743 | Network Delay Time | Medium |  | [`p743.go`](../problems/m21/p743.go) |
| 2 | 787 | Cheapest Flights Within K Stops | Medium |  | [`p787.go`](../problems/m21/p787.go) |
| 3 | 1514 | Path with Maximum Probability | Medium |  | [`p1514.go`](../problems/m21/p1514.go) |
| 4 | 1631 | Path With Minimum Effort | Medium |  | [`p1631.go`](../problems/m21/p1631.go) |
| 5 | 1334 | Find the City With the Smallest Number of Neighbors at a Threshold Distance | Medium |  | [`p1334.go`](../problems/m21/p1334.go) |
| 6 | 1976 | Number of Ways to Arrive at Destination | Medium |  | [`p1976.go`](../problems/m21/p1976.go) |
| 7 | 778 | Swim in Rising Water | Hard |  | [`p778.go`](../problems/m21/p778.go) |
| 8 | 1368 | Minimum Cost to Make at Least One Valid Path in a Grid | Hard |  | [`p1368.go`](../problems/m21/p1368.go) |
| 9 | 2290 | Minimum Obstacle Removal to Reach Corner | Hard |  | [`p2290.go`](../problems/m21/p2290.go) |
| 10 | 882 | Reachable Nodes In Subdivided Graph | Hard |  | [`p882.go`](../problems/m21/p882.go) |

### Part E: Stretch Challenge

Load a real road network from the DIMACS shortest path data set. Compare `Dijkstra`, bidirectional Dijkstra, and `AStar` on 1,000 random queries.

**Why it matters:** A synthetic graph hides many problems. A real road network has a very different shape: low degree, long paths, and a large diameter. The speed difference between the algorithms is also much larger there.

**Approach:**

1. Download one graph from the 9th DIMACS Implementation Challenge (shortest paths) road data. Start with a small region such as New York, then try a bigger one. The `.gr` file has the arcs and the `.co` file has the coordinates. Check the exact file names on the data set page.
2. Parse the files with `bufio.Scanner` and a large buffer. Do not use `fmt.Sscanf` on each line, because it is slow. The vertices are numbered from 1.
3. Write bidirectional Dijkstra. Keep the best meeting distance found so far. Stop when the sum of the two smallest queue keys is at least that distance. Stopping at the first vertex that both searches have seen gives a wrong answer.
4. For `AStar`, use the straight-line distance from the coordinates as the heuristic. It must never be larger than the real distance. Scale the coordinates so that it holds, and test the rule on a sample of edges.
5. Pick 1,000 random pairs with a fixed seed.

**Measure and verify:**

- All three algorithms return the same distance for every pair.
- Average time and average number of settled vertices for each algorithm.
- A short note on why `AStar` helps on a road network and what changes with a poor heuristic.

**Where to put it:** `stretch/m21/`

---

## Module 22: Minimum Spanning Tree

**Objective:** Implement the two standard minimum spanning tree algorithms.

**Go files:**

- Implementation: [`algo/mst/mst.go`](../algo/mst/mst.go)
- Tests: [`algo/mst/mst_test.go`](../algo/mst/mst_test.go)
- LeetCode solutions: [`problems/m22/`](../problems/m22/), with notes in [`README.md`](../problems/m22/README.md)

### Part A: Implementation

Implement the functions that follow in the package `algo/mst`.

1. `Kruskal`: use your DSU from Module 18.
2. `Prim`: use your heap from Module 14.
3. `PrimDense`: a version of Prim for an adjacency matrix in O(V²) time.
4. `MinimumSpanningForest`: return a forest for a graph that is not connected.
5. `SecondBestMST`: return the total weight of the second best spanning tree.
6. `IsMSTEdge`: return true if a given edge is in at least one minimum spanning tree.

### Part B: Tests and Benchmarks

1. Compare the total weight from `Kruskal` and `Prim` on random graphs.
2. Test with equal edge weights. Check that each result is a valid spanning tree.
3. Test with a disconnected graph.
4. Benchmark `Kruskal`, `Prim`, and `PrimDense` on sparse graphs and on dense graphs.

### Part C: Design Questions

1. State the cut property. Why does it prove that both algorithms are correct?
2. When is the minimum spanning tree unique?
3. When is `Kruskal` faster than `Prim`? When is it slower?
4. Name two real problems that you can solve with a minimum spanning tree.

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 1584 | Min Cost to Connect All Points | Medium |  | [`p1584.go`](../problems/m22/p1584.go) |
| 2 | 2492 | Minimum Score of a Path Between Two Cities | Medium |  | [`p2492.go`](../problems/m22/p2492.go) |
| 3 | 1135 | Connecting Cities With Minimum Cost | Medium | Premium | [`p1135.go`](../problems/m22/p1135.go) |
| 4 | 1102 | Path With Maximum Minimum Value | Medium | Premium | [`p1102.go`](../problems/m22/p1102.go) |
| 5 | 1489 | Find Critical and Pseudo-Critical Edges in Minimum Spanning Tree | Hard |  | [`p1489.go`](../problems/m22/p1489.go) |
| 6 | 1697 | Checking Existence of Edge Length Limited Paths | Hard |  | [`p1697.go`](../problems/m22/p1697.go) |
| 7 | 1168 | Optimize Water Distribution in a Village | Hard | Premium | [`p1168.go`](../problems/m22/p1168.go) |
| 8 | 1724 | Checking Existence of Edge Length Limited Paths II | Hard | Premium | [`p1724.go`](../problems/m22/p1724.go) |

### Part E: Stretch Challenge

Implement Borůvka's algorithm with goroutines that process components in parallel. Compare its speed with `Kruskal` on a graph with 1,000,000 edges.

**Why it matters:** Borůvka's algorithm is the MST algorithm that fits parallel hardware: every component finds its cheapest edge on its own. The number of components at least halves in each round.

**Approach:**

1. In each round, give each worker a part of the edge list. Each worker finds, for each component, the cheapest edge that leaves the component, and keeps its results in a local array.
2. Merge the local arrays. Then add the chosen edges and union the components. Repeat until one component is left. This takes O(log V) rounds.
3. Break weight ties with a fixed total order, for example `(weight, edge index)`. Without it, equal weights can make the algorithm add a cycle.
4. Generate a random connected graph with 1,000,000 edges and fixed seed.

**Measure and verify:**

- The total MST weight equals the weight from `Kruskal`.
- Time for 1, 2, 4, and 8 workers and for `Kruskal`.
- The number of components after each round, and a note on where the parallel part stops giving a gain.

**Where to put it:** `stretch/m22/`

---

## Module 23: Advanced Graph Algorithms

**Objective:** Implement algorithms for graph structure: components, bridges, and matching.

**Go files:**

- Implementation: [`algo/graphx/graphx.go`](../algo/graphx/graphx.go)
- Tests: [`algo/graphx/graphx_test.go`](../algo/graphx/graphx_test.go)
- LeetCode solutions: [`problems/m23/`](../problems/m23/), with notes in [`README.md`](../problems/m23/README.md)

### Part A: Implementation

Implement the functions that follow in the package `algo/graphx`.

1. `Kosaraju`: return the strongly connected components of a directed graph.
2. `Tarjan`: return the strongly connected components with one depth-first search.
3. `Condensation`: return the DAG of strongly connected components.
4. `Bridges`: return all bridges of an undirected graph.
5. `ArticulationPoints`: return all articulation points of an undirected graph.
6. `IsBipartite`: return true and the two parts, or false and an odd cycle.
7. `EulerPath`: return an Euler path or an Euler circuit with Hierholzer's algorithm.
8. `MaxBipartiteMatching`: return a maximum matching with the Hopcroft-Karp algorithm.
9. `MaxFlow`: return the maximum flow with the Edmonds-Karp algorithm.
10. `TwoSAT`: solve a 2-SAT problem with strongly connected components.

### Part B: Tests and Benchmarks

1. Compare `Kosaraju` and `Tarjan` on random directed graphs.
2. Test `Bridges` and `ArticulationPoints` against a simple function that removes each edge or vertex and checks connectivity.
3. Test `MaxFlow` with known small networks.
4. Test `TwoSAT` against a function that tries all assignments for small inputs.

### Part C: Design Questions

1. What does the low-link value of a vertex mean?
2. Why does Kosaraju need the transpose graph?
3. What are the conditions for an Euler path in a directed graph? In an undirected graph?
4. State the max-flow min-cut theorem. Give one real problem that it solves.
5. How does a deadlock detector in a database use strongly connected components?

### Part D: LeetCode Problems

| No. | LeetCode | Problem | Difficulty | Note | File |
|---|---|---|---|---|---|
| 1 | 785 | Is Graph Bipartite? | Medium |  | [`p785.go`](../problems/m23/p785.go) |
| 2 | 886 | Possible Bipartition | Medium |  | [`p886.go`](../problems/m23/p886.go) |
| 3 | 1557 | Minimum Number of Vertices to Reach All Nodes | Medium |  | [`p1557.go`](../problems/m23/p1557.go) |
| 4 | 1192 | Critical Connections in a Network | Hard |  | [`p1192.go`](../problems/m23/p1192.go) |
| 5 | 332 | Reconstruct Itinerary | Hard |  | [`p332.go`](../problems/m23/p332.go) |
| 6 | 753 | Cracking the Safe | Hard |  | [`p753.go`](../problems/m23/p753.go) |
| 7 | 2360 | Longest Cycle in a Graph | Hard |  | [`p2360.go`](../problems/m23/p2360.go) |
| 8 | 2127 | Maximum Employees to Be Invited to a Meeting | Hard |  | [`p2127.go`](../problems/m23/p2127.go) |
| 9 | 1568 | Minimum Number of Days to Disconnect Island | Hard |  | [`p1568.go`](../problems/m23/p1568.go) |
| 10 | 2092 | Find All People With Secret | Hard |  | [`p2092.go`](../problems/m23/p2092.go) |

### Part E: Stretch Challenge

Implement a deadlock detector for a simulated lock manager. Goroutines request locks. The detector finds cycles in the wait-for graph and stops one goroutine in each cycle.

**Why it matters:** Go detects only the case where all goroutines sleep. Real programs deadlock in parts. A lock manager with a wait-for graph is the technique that databases use.

**Approach:**

1. Write your own lock type. `sync.Mutex` does not record its owner, so you cannot build a graph from it. `Acquire(g, lock)` and `Release(g, lock)` keep the owner of each lock.
2. When goroutine `g` has to wait for a lock owned by `h`, add the edge `g -> h` to the wait-for graph. Remove the edge when the wait ends.
3. After each new edge, look for a cycle that contains `g`. Use your cycle detection from Part A.
4. Choose a victim in each cycle, for example the youngest goroutine. `Acquire` returns `ErrDeadlock` for the victim, and the manager releases its locks so the others can continue.
5. Build a simulation: the dining philosophers and the ABBA pattern (one goroutine takes A then B, another takes B then A).

**Measure and verify:**

- Tests: a deadlock is found and resolved, a long wait chain without a cycle gives no false report, and two separate cycles both get a victim.
- A clean run of `go test -race`.
- A short note on the cost of the check for each `Acquire`, and one way to reduce it.

**Where to put it:** `stretch/m23/`