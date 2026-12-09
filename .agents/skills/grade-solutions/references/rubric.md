# Grading rubric

## Module rubric (100 points)

A module is the package in `ds/` or `algo/`, its tests, the LeetCode solutions in `problems/mNN/`, and the Part C answers in `problems/mNN/README.md`.

### Part A: Implementation (30 points)

| Item | Points | How to score |
|---|---|---|
| Completeness | 15 | Count the numbered operations in Part A of the module spec. An operation counts when an exported function or method exists for it and its code does what the item says. Score = 15 x (operations present / operations required). A numbered item that names several operations (for example "`Front` and `Back`") counts as one operation and is present only if all of them are. A stub, a `panic("TODO")`, or an empty body does not count |
| Correctness | 15 | Start at 15 and subtract: 3 for each operation with a wrong result or a broken invariant that you can show from the code or from a failing test (maximum 15). A test that fails in `go test` costs 2 for each failing test, up to the same limit, and is not counted again with the same operation |

### Part B: Tests and benchmarks (20 points)

| Item | Points | How to score |
|---|---|---|
| Table-driven tests | 4 | 4 if most operations are tested with table-driven tests. 2 if some are. 0 if none |
| States and boundaries | 4 | Empty, one-element, and two-element states and valid and invalid boundary indexes are tested. 4 for all, 2 for some, 0 for none |
| Fuzz test | 4 | 4 if a fuzz test compares the structure with a simple reference model. 2 if a fuzz test exists but has no reference model. 0 if none. If you ran `--fuzz` and it found a failure, 0 |
| Benchmarks | 4 | 2 for benchmarks of the main operations, plus 2 if they report allocations (`ReportAllocs` or `-benchmem` use shown in the code). 0 if none |
| Coverage | 4 | 0 below 60%. 4 at 90% or more. Linear in between: 4 x (coverage - 60) / 30 |

A test that never checks a result does not count toward any item.

### Part C: Design answers (15 points)

Let Q be the number of questions in Part C of the spec.

| Item | Points | How to score |
|---|---|---|
| Answered | 5 | 5 x (questions with a real answer / Q) |
| Accuracy | 7 | 7 x (answers that are correct / Q). An answer that is partly right counts as half |
| Reasoning | 3 | 3 if the answers give reasons or numbers. 1.5 if some do. 0 if they are bare statements |

### Part D: LeetCode problems (25 points)

For each of the problems in the Part D table, with N = the number of problems in the table, each problem is worth 25 / N points:

| Item | Share of the problem | How to score |
|---|---|---|
| Correct | 60% | The solution file exists, has a test, and the tests pass. Half credit if the test exists and passes, but it uses fewer than the examples of the problem statement. 0 if the file is a stub or the test fails |
| Header and complexity | 20% | The file has a comment with the problem number, the title, and the LeetCode link (10%), and a comment with the time and space complexity (10%) |
| Optimal | 20% | The solution is optimal for the problem constraints, or the file also has a second solution that is. 10% if it is correct but clearly not optimal and there is no second solution |

### S: Standards (10 points)

| Item | Points | How to score |
|---|---|---|
| `go vet` | 2 | 2 if clean, 0 if it reports anything |
| `staticcheck` | 2 | 2 if clean, 0 if it reports anything, "not verified" if the tool could not run (see below) |
| `go test -race` | 2 | 2 if clean and passing, 0 otherwise |
| `gofmt` | 1 | 1 if `gofmt -l` prints nothing |
| API design and documentation | 3 | Sample five exported names. For each: a doc comment (standard 2.2.2), the complexity stated (2.2.3), and the concurrency statement (2.2.4) when the type holds state. Give 3 x (checks passed / checks made). Also subtract 1 for a global mutable variable or for an exported internal field, to a minimum of 0 |

**Not verified.** When a tool cannot run, do not award or deduct its points. Compute the score on the points that could be checked, and rescale to 100: score = points awarded x 100 / (100 - points not verified). Write both the rescaled score and the list of what was not verified.

### Part E: Stretch challenge (bonus, up to 5 points)

Not part of the 100. Add to the score, up to a total of 100.

| Result | Bonus |
|---|---|
| No code in `stretch/mNN/` | 0 |
| Code exists and builds, but it does not do what the challenge asks, or it has no tests | 1 |
| It does what the challenge asks and has tests | 3 |
| It also has the measurements the challenge asks for (benchmarks or results) and a short written explanation | 5 |

## Grade scale

| Score | Grade |
|---|---|
| 90 to 100 | A |
| 80 to 89 | B |
| 70 to 79 | C |
| 60 to 69 | D |
| Below 60 | F |

If nothing is started (no Part A code, no tests, no answers, no solutions), report "Not started" and no grade.

## Completion bar

The course says that a module is not complete if one standard is not satisfied. So completion is separate from the score. A module meets the completion bar only when all of these are true:

1. Every operation in Part A is present, and no test fails.
2. Table-driven tests, the three states, boundary indexes, a fuzz test with a reference model, and benchmarks with allocations all exist.
3. Statement coverage is 90 percent or more.
4. `go vet`, `staticcheck`, `go test -race`, and `gofmt` report nothing.
5. Every Part C question has an answer.
6. Every Part D problem has a passing solution with a test, a header, and a complexity comment.

Report each item as met, not met, or not verified. If any item is not met, the completion bar is NOT MET, whatever the score is. If an item is only not verified, the completion bar is NOT VERIFIED.

Part E is optional and is never part of the completion bar.

## LeetCode problem set only

When the user asks to grade only the LeetCode solutions, or one problem, use the Part D rubric alone. Report the score out of 25 (or out of 25 / N for one problem). Do not give a letter grade.

## Capstone rubric (100 points)

The spec is the capstone's section in `course/capstones.md`. The work is the folder `capstone/<name>/`.

| Part | Points | How to score |
|---|---|---|
| Specification | 40 | 20 for the requirements: 20 x (numbered requirements that work / requirements listed). 10 for the command-line structure: each subcommand and flag in the spec exists with the default in the spec, and exit codes follow the rules in "Rules for all capstones". 10 for the input and output formats: they match the examples in the spec |
| Tests | 20 | 8 for unit tests of the main features that pass (no skipped `TODO` tests count). 6 for at least one integration or end-to-end test that runs the program or a full session. 6 for a clean `go test -race` |
| Benchmarks and measurements | 10 | 5 for benchmarks of the main operations with allocations. 5 for measurements that the spec asks for (for example throughput with many clients or latency percentiles) and that are reported in the README |
| README | 15 | 3 for build and run steps that work. 4 for a design-choices section with a reason for each choice. 5 for answers to the capstone's questions (see Part C scoring: answered, accurate, reasoned). 3 for a benchmark results table with the machine described |
| Quality and rules | 15 | 5 for use of the learner's own packages from `ds/` and `algo/` where the spec says to use them, and only the standard library otherwise. 4 for `go vet`, `staticcheck`, and `gofmt` clean. 3 for doc comments on exported names. 3 for sensible structure (library code separate from `cmd/`, no dead scaffold TODOs left) |

Use the same grade scale. The completion bar for a capstone: all requirements work, the tests pass with `-race`, the README has all four parts, and no `TODO` marker or `not implemented` message is left.
