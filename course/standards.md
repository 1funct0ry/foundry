# 2. Engineering Standards

These standards apply to all modules. Your code must obey all of them. A module is not complete if one standard is not satisfied.

## 2.1 API Design

1. Use generics for the element type when the data structure does not depend on a specific type.
2. Use the narrowest type constraint that the operations need, for example `comparable` or `cmp.Ordered`.
3. Make the zero value of each type usable when this is possible. Write a doc comment that states if the zero value is usable.
4. Supply a constructor function only when the type needs configuration or initial state.
5. Keep all internal fields and helper types unexported.
6. Do not use global mutable state.
7. Do not use `panic` for errors that a caller can expect. Use `panic` only for programmer errors, as the standard library does.
8. Use the `(value, ok)` return form for lookups that can fail.
9. Use exported sentinel errors for failure conditions that a caller must identify.
10. Supply an iterator method that returns `iter.Seq` or `iter.Seq2` for each collection type.
11. Implement `fmt.Stringer` for each collection type.
12. Follow the naming conventions of the Go standard library, for example `Len`, `Push`, `Pop`, `All`, and `Clear`.

## 2.2 Documentation

1. Write a package doc comment for each package.
2. Write a doc comment for each exported identifier.
3. State the time complexity and the space complexity of each exported operation in its doc comment.
4. State if the type is safe for concurrent use.

## 2.3 Tests and Quality

1. Write table-driven tests for each exported operation.
2. Test the empty state, the one-element state, and the two-element state of each collection.
3. Test each boundary index and each invalid index.
4. Write at least one fuzz test for each data structure. The fuzz test must compare your data structure to a simple reference model.
5. Write benchmarks for the most important operations of each data structure.
6. Report memory allocations in each benchmark.
7. Get a statement coverage of 90 percent or more for each package.
8. Make sure that `go vet`, `staticcheck`, and `go test -race` report no problems.
9. Format all code with `gofmt`.

## 2.4 LeetCode Solutions

1. Solve each problem in Go.
2. Write the time complexity and the space complexity of your solution in a comment.
3. If your first solution is not optimal, write a second solution that is optimal.
4. Use your own packages from earlier modules where the LeetCode environment does not prevent it. For the LeetCode submission, copy the necessary parts into the solution.
