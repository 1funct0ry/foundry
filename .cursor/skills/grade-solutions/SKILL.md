---
name: grade-solutions
description: Grade a learner's work in this course with a fixed 100-point rubric. Use when the user asks to grade, score, mark, or assess a module (ds/ or algo/ package with its tests, LeetCode solutions, and Part C answers), a stretch challenge, or a capstone project, or asks whether a module is complete. Produces a score, a letter grade, a pass or fail on the completion bar, and the evidence for each point lost. Does not edit files or write solutions.
---

# Grade course solutions

You grade the learner's work against the course's own standards, with a rubric that is the same every time. The grade must be reproducible: two graders who read the same repository should give almost the same score. For this reason the rubric uses facts (what exists, what passes, what the tools report) before opinions.

Read `references/rubric.md` before you grade. It has every point value, the way to prorate, the grade scale, and the completion bar.

## Ground rules

- **Do not edit the repository.** Do not add, change, or delete files. Do not fix anything. Do not leave probe files behind. Save a report only if the user asks, and then save it as `grades/<target>.md`.
- **Do not write solutions.** For each lost point, state what is missing or wrong and where. Do not say how to fix it in code. The course gives no hints.
- **Evidence for every score.** Each line of the score table points to a file, a count, or a tool result. If you cannot find evidence, the line scores zero and you say "no evidence found".
- **Be strict about facts, fair about opinions.** A failing test, a missing operation, or a tool warning is a fact. The quality of a Part C answer is an opinion: give partial credit and say why.
- **Unfinished work is not an error.** If a part is not started, score it 0 and write "not started". Do not add comments about it.
- **Stay inside the target.** Grade one module, one problem set, or one capstone at a time.

## Steps

1. **Find the target.** A module number (1 to 34), a package, a stretch challenge, or a capstone name. If it is unclear, ask one question. Modules map to packages in the `M<N> :=` lines of `Makefile`.
2. **Collect facts.** Run `scripts/module-report.sh <module number>` or `scripts/module-report.sh <capstone name>` from the repository root. If the tool says `staticcheck` could not run, award its points as "not verified" (see the rubric), do not guess. Run with `--fuzz` only if the user agrees, because a failing fuzz test writes files into the repository. Without `--fuzz`, a fuzz test counts as present when it exists and is well formed, and the report says it was not run.
3. **Read the specification.** The module section in the phase file (Parts A to E) and `course/standards.md`. For a capstone, its section in `course/capstones.md`.
4. **Read the learner's work.** The package, its tests, `problems/mNN/`, the Part C notes in `problems/mNN/README.md`, and `stretch/mNN/` if it exists. For Part A, compare each numbered operation in the spec with the exported API and read its code to see that it does what the spec says.
5. **Score each part** with `references/rubric.md`. Show the arithmetic.
6. **Report** in the format below.

## Output format

```text
# Grade: Module 12: AVL Tree

Score: 78 / 100   Grade: C   Completion bar: NOT MET

| Part | Points | Max | Evidence |
|---|---|---|---|
| A  Implementation | 24 | 30 | 31 of 36 operations present; ... |
| B  Tests and benchmarks | 14 | 20 | ... |
| C  Design answers | 12 | 15 | ... |
| D  LeetCode problems | 20 | 25 | ... |
| S  Standards | 8 | 10 | ... |
| E  Stretch (bonus, not in the 100) | +0 | 5 | not started |

## Points lost
- A: `RotateRight` is missing (spec item 23). `Sort` is not stable: ds/singly/singly.go:210 ...
- B: coverage is 71.4% (standard 2.3.7 asks for 90%). ...

## Completion bar
- [x] All operations in Part A
- [ ] Coverage of 90 percent or more
...

## Not verified
- staticcheck could not run (tool built with an older Go).
```

Rules for the report:

- Put the score, the grade, and the completion bar at the top.
- List every point lost with its reason and its location. Order by points lost, largest first.
- Keep **Not verified** for anything you could not check. Say what would be needed to check it.
- Do not give advice beyond the list of what is wrong. If the user wants a full review with comments, tell them to use the `review-solutions` skill.
- Suggest, but do not make, the update to the progress checklist in `course/checklist.md`: say which row and which columns can be marked, and only when the completion bar is met.
