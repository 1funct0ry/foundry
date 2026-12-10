# Foundry: Practical Data Structures and Algorithms in Idiomatic Go

A hands-on course for developers who are already familiar [Go Programming Language](https://go.dev/). In this course you wil be building data structures and algorithm groups from scratch, use them to solve LeetCode problems, and finish with capstone projects.

The Go files in this repository are your workspace: you fill them in.

## Start here

1. Read [COURSE.md](COURSE.md). It is the index of the course.
2. Read [About This Course](course/about.md) and [Engineering Standards](course/standards.md). Your code must obey the standards.
3. Start with [Module 1](course/phase-1-linear.md#module-1-singly-linked-list). Do the modules in order, because later modules use the packages from earlier modules.

### Prerequisites

- Go (the version in [go.mod](go.mod) or a later one). Check with `go version`.
- Good knowledge of generics, interfaces, slices, maps, pointers, and the `testing` package.
- [`staticcheck`](https://staticcheck.dev): `go install honnef.co/go/tools/cmd/staticcheck@latest`.
- `make`. It comes with the Xcode command line tools on macOS and with `build-essential` on Debian and Ubuntu.

## What is in the repository

| Path | Contents |
|---|---|
| [COURSE.md](COURSE.md) | The index: all phases, all 34 modules, and the capstones, with links |
| [course/](course/) | The course text: one file for each phase, plus the standards, the capstones, and the progress checklist |
| `ds/<package>/` | Your data structures, for example `ds/singly/singly.go` and `ds/singly/singly_test.go` |
| `algo/<package>/` | Your algorithm packages, for example `algo/sorting/sorting.go` |
| `problems/mNN/` | The LeetCode solutions of module `NN` (`pNNN.go` and its test), and a `README.md` for your Part C answers |
| `capstone/<name>/` | The starting point of each capstone project. See [capstone/README.md](capstone/README.md) |
| `stretch/mNN/` | Optional. Where the Part E stretch challenge of module `NN` goes. Create the folder when you need it |
| [Makefile](Makefile) | Shortcuts for tests, benchmarks, checks, and the capstones |
| [scripts/](scripts/) | `module-report.sh` (facts about one module or capstone) and `sync-skills.sh` (keeps the agent skills identical) |
| `.agents/skills/` | The agent skills for reviewing and grading. `.claude/skills/` and `.cursor/skills/` hold copies |
| `bin/` | Built capstone binaries. It is created by `make build-capstones` and ignored by git |

Each module in the course text has a **Go files** block that links to its implementation file, its test file, and its `problems/` folder. The module list in [COURSE.md](COURSE.md) shows the package of each module.

## How to work through a module

Do these steps in order. They are the same as section 1.4 of [About This Course](course/about.md).

1. **Read the objective** of the module in its phase file.
2. **Part A, implementation.** Write the code in the package that the module names, for example `ds/avl`. The files `ds/` and `algo/` start almost empty.
3. **Part B, tests and benchmarks.** Write them next to the code, in the same directory. Run them with `make test-m N=<module>`.
4. **Part C, design questions.** Write short answers in `problems/mNN/README.md`, under the heading **Notes (Part C)**.
5. **Part D, LeetCode problems.** Put each solution in `problems/mNN/p<number>.go`, with a test. The table in the module links to each file.
6. **Part E, stretch challenge.** This part is optional. Put the code in `stretch/mNN/`.
7. **Mark the module** in the [progress checklist](course/checklist.md).

A module is complete only when it meets all of the [Engineering Standards](course/standards.md): table-driven tests, a fuzz test, benchmarks with allocations, 90 percent statement coverage, and clean `go vet`, `staticcheck`, and `go test -race` runs. The commands for these checks are in the section below.

### Module numbers

| Phase | Modules |
|---|---|
| [Phase 1: Linear Data Structures](course/phase-1-linear.md) | 1 Singly Linked List, 2 Doubly Linked List, 3 Circular Linked List, 4 Stack, 5 Queue, 6 Deque, 7 Monotonic Stack |
| [Phase 2: Hash-Based Data Structures](course/phase-2-hash.md) | 8 Hash Map, 9 LRU and LFU Cache |
| [Phase 3: Trees](course/phase-3-trees.md) | 10 Binary Tree, 11 BST, 12 AVL, 13 Red-Black, 14 Heap, 15 Trie, 16 Segment Tree, 17 Fenwick Tree, 18 Disjoint Set Union |
| [Phase 4: Graphs](course/phase-4-graphs.md) | 19 Graph, BFS, DFS, 20 Topological Sort, 21 Shortest Paths, 22 MST, 23 Advanced Graph Algorithms |
| [Phase 5: Algorithms](course/phase-5-algorithms.md) | 24 Sorting, 25 Binary Search, 26 Two Pointers and Sliding Window, 27 Backtracking, 28 Greedy, 29 Dynamic Programming, 30 Strings, 31 Bit Manipulation |
| [Phase 6: Advanced Data Structures](course/phase-6-advanced.md) | 32 Skip List, 33 Bloom Filter and Probabilistic Structures, 34 Concurrent Data Structures |

## Capstone projects

After all modules, do at least two of the eight capstones in [course/capstones.md](course/capstones.md). Each one has an overview, a command-line specification, input and output formats, and requirements.

The folders in `capstone/` are a starting point. Each project builds, and its tests pass, but the feature tests are skipped and every subcommand prints `not implemented`. Replace the `TODO` skips with real tests as you write each feature. Details are in [capstone/README.md](capstone/README.md).

## Using the Makefile

Run `make` or `make help` to list the targets. Variables go after the target name, for example `make test-m N=12`.

| Command | What it does |
|---|---|
| `make test` | Run all tests in the repository |
| `make test-m N=12` | Test one module and its LeetCode solutions. `N` is the module number from 1 to 34. For module 12 this runs `./ds/avl/...` and `./problems/m12/...` |
| `make test-capstone P=kvstore` | Test one capstone |
| `make race` | Run all tests with the race detector. Use it for module 34, for the concurrent stretch challenges (modules 4, 5, 6, 9, and 32), and for the gateway capstone |
| `make bench` | Run only the benchmarks, with memory allocations |
| `make vet` | Run `go vet` |
| `make fmt` | List files that `gofmt` would change. It fails if there are any |
| `make build-capstones` | Build every capstone binary into `bin/` |
| `make run C=kvstore ARGS="serve --addr :6380"` | Run a capstone from source. `C` is the capstone name. `ARGS` is passed to the program |
| `make skills` | Copy the agent skills from `.agents/skills/` to the Claude Code and Cursor folders |
| `make skills-check` | Fail if a copy of a skill differs from `.agents/skills/` |
| `make clean` | Remove `bin/` |

An unknown `N`, `P`, or `C` prints the valid values and exits with code 2.

### Commands that are not in the Makefile

These checks are part of the engineering standards. Run them directly:

```bash
staticcheck ./...                                  # static analysis
go test -cover ./ds/avl/...                        # statement coverage of one package
go test -run '^$' -bench . -benchmem ./ds/avl/...  # benchmarks of one package
go test -fuzz FuzzAVL ./ds/avl/                    # one fuzz test (name your own fuzz tests Fuzz...)
go tool cover -html=cover.out                      # view coverage (after -coverprofile=cover.out)
```

### A good loop for one module

```bash
make test-m N=12      # the module and its problems
make race             # before you mark a module complete
make vet && make fmt  # then fix what they report
staticcheck ./...
```

## The capstones from the command line

```bash
make build-capstones                    # build all eight programs into bin/
make run C=kvstore ARGS="--help"        # show the commands of one program
make test-capstone P=orderbook          # test one capstone
```

The capstone names are `kvstore`, `routeplanner`, `autocomplete`, `logstat`, `minisearch`, `gateway`, `orderbook`, and `minivcs`. The Makefile finds them from the `capstone/*/cmd/*` folders, so a new capstone appears without a change to the Makefile.

## Agent skills: review and grading

Two skills let an AI coding agent check your work. They follow the rules of the course: they report problems and do not write solutions or edit your files.

| Skill | Use it to | Output |
|---|---|---|
| `review-solutions` | Get review comments on a module, a LeetCode solution, your Part C answers, a stretch challenge, or a capstone | Comments with a file and line, a severity (Blocker, Major, Minor, Nit, Good), and a question that points at the cause. No fixes |
| `grade-solutions` | Get a score on a fixed 100-point rubric | A score, a letter grade, a pass or fail on the completion bar, and the evidence for each point lost. The rubric is in [.agents/skills/grade-solutions/references/rubric.md](.agents/skills/grade-solutions/references/rubric.md) |

Both skills first run `scripts/module-report.sh`, which collects the facts: files, exported API, test and benchmark counts, coverage, `go vet`, `gofmt`, `staticcheck`, `go test -race`, and the state of Parts C, D, and E. You can run it yourself:

```bash
scripts/module-report.sh 12             # module 12
scripts/module-report.sh 12 --fuzz      # also run each fuzz test for 5 seconds
scripts/module-report.sh kvstore        # a capstone
```

`--fuzz` is off by default, because a failing fuzz test writes a file into your package.

### Where each tool reads the skills

| Tool | Folder | Notes |
|---|---|---|
| Codex | `.agents/skills/` | This is the source of truth |
| Antigravity | `.agents/skills/` | The same folder as Codex. Older versions read `.agent/skills/` |
| Claude Code | `.claude/skills/` | A copy |
| Cursor | `.cursor/skills/` | A copy |

If your version of Codex reads `.codex/skills/` and not `.agents/skills/`, copy the skill folders there.

Edit the skills only in `.agents/skills/`. Then run `make skills` to update the copies. `make skills-check` fails if a copy is different, so you can use it in a check before a commit.

### How to use them

Ask in your agent, in plain words, or call the skill by name where your tool supports it:

```text
Review my module 12.
Grade module 12.
Review my solution to LeetCode 110 in problems/m12.
Grade the kvstore capstone.
Is module 5 complete?
```

Run `staticcheck` with the same Go version as the course. If `scripts/module-report.sh` says staticcheck was built with an older Go, reinstall it with `go install honnef.co/go/tools/cmd/staticcheck@latest`.

## Rules that are easy to forget

- Keep the whole course in one Go module (`foundry`). Import your own packages as `foundry/ds/heap` and similar.
- Put the test file next to the source file.
- Name LeetCode files `p<number>.go`. Write the number, the title, and the LeetCode link in comments at the top of each file.
- Write the time and space complexity of each LeetCode solution in a comment.
- Write a doc comment for each exported name, with its time complexity, space complexity, and whether it is safe for concurrent use.
- A capstone uses only your own packages and the Go standard library. It needs tests, benchmarks, and a `README.md` with your design choices and the answers to its questions.
- If you edit the [Makefile](Makefile), indent recipes with tabs, not spaces.

## Course website

The course renders as a static site (Astro + Tailwind) from the markdown in `course/` and the Go files in this repo. Nothing is copied by hand.

```bash
make site-dev     # local dev server
make site-build   # production build into site/dist (includes the search index)
```

Pushing to `main` deploys it through `.github/workflows/pages.yml`. In the repository settings, set Pages > Source to "GitHub Actions" once.
