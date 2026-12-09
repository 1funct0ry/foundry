# 1. About This Course

## 1.1 Purpose

This course teaches data structures and algorithms through practical work in Go. You build each data structure from the start. Then you use it to solve problems from LeetCode.

This document contains only tasks and questions. It does not contain hints, code, or solutions. You must find the answers yourself.

## 1.2 Audience

This course is for developers with professional programming experience. You must know the Go language at a working level. You do not need prior study of data structures or algorithms.

## 1.3 Prerequisites

- Go 1.23 or a later version.
- A good knowledge of Go generics, interfaces, slices, maps, and pointers.
- A good knowledge of the `testing` package.
- The `staticcheck` tool.


## 1.4 Workflow for Each Module

Do the steps that follow for each module, in this sequence:

1. Read the objective of the module.
2. Do Part A. Implement the data structure or the algorithm.
3. Do Part B. Write the tests and the benchmarks.
4. Do Part C. Write short answers to the design questions in the `README.md` file of the module in the `problems` directory.
5. Do Part D. Solve the LeetCode problems in Go.
6. Do Part E. This part is optional.
7. Mark the module as complete in the progress checklist at the end of this document.

Do not start a module before you complete the module before it. Later modules use the packages from earlier modules.

## 1.5 Repository Layout

Use one Go module for the full course. Use the layout that follows:

- Put each data structure in a separate package in a `ds` directory.
- Put each algorithm group in a separate package in an `algo` directory.
- Put the test file next to the source file in the same directory.
- Put the LeetCode solutions in a `problems` directory. Use one subdirectory for each module. Name it `m01` to `m34`.
- Put one LeetCode problem in one file. Name the file `p<number>.go`, for example `p206.go`.
- Write the problem number, the title, and the LeetCode link in comments at the start of each file.
- Keep a `README.md` file in each module directory. It contains a table of the problems with links, and your answers to Part C.
- Write a test for each LeetCode solution. Use the examples from the problem statement as test cases.
