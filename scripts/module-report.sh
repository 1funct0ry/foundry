#!/usr/bin/env bash
# module-report.sh: collect facts about one course module or one capstone.
#
# Usage:
#   scripts/module-report.sh <module 1-34> [--fuzz]
#   scripts/module-report.sh <capstone name>   (for example: kvstore)
#
# It only reads the repository and runs Go tools. It prints facts and does not
# judge them. The review and grading skills use this output as evidence.
#
# --fuzz runs each fuzz test of the module for 5 seconds. A failing fuzz test
# writes a file into testdata/fuzz of its package, so use this flag on purpose.

set -u
cd "$(dirname "$0")/.." || exit 1

if [ $# -lt 1 ]; then
  sed -n '2,13p' "$0"
  exit 2
fi
target=$1
fuzz=0
[ "${2:-}" = "--fuzz" ] && fuzz=1

hr() { printf '\n== %s ==\n' "$1"; }

# Print "tail" of a command's output, or "ok (no output)".
run() {
  local out
  out=$("$@" 2>&1)
  if [ -z "$out" ]; then echo "ok (no output)"; else printf '%s\n' "$out" | head -n 40; fi
}

# Exported funcs and types, and how many lack a doc comment. Args: files.
api_summary() {
  [ $# -eq 0 ] && { echo "no source files"; return; }
  awk '
    FNR == 1 { prev = "" }
    /^func (\([^)]+\) )?[A-Z]/ || /^type [A-Z]/ {
      total++
      if (prev !~ /^\/\//) { missing++; miss[missing] = FILENAME ":" FNR ": " $0 }
    }
    { prev = $0 }
    END {
      printf "exported funcs and types: %d\n", total
      printf "without a doc comment: %d\n", missing
      for (i = 1; i <= missing && i <= 15; i++) print "  " miss[i]
    }' "$@"
}

# Print the coverage line for a package, or say why there is none.
coverage_of() {
  local out
  out=$(go test -count=1 -cover "$@" 2>&1)
  if printf '%s\n' "$out" | grep -q 'coverage: [0-9.]*%'; then
    printf '%s\n' "$out" | grep -o 'coverage: [0-9.]*%'
  elif printf '%s\n' "$out" | grep -q 'no statements'; then
    echo "no statements (the package has no code yet)"
  else
    echo "no coverage figure"; printf '%s\n' "$out" | head -n 5
  fi
}

# Run staticcheck, and say clearly when the tool itself cannot run.
sc() {
  if ! command -v staticcheck >/dev/null 2>&1; then echo "not installed"; return; fi
  local out
  out=$(staticcheck "$@" 2>&1)
  if printf '%s\n' "$out" | grep -qE 'requires newer Go version|internal error in importing'; then
    echo "TOOL ERROR: staticcheck was built with an older Go than go.mod requires."
    echo "Reinstall it: go install honnef.co/go/tools/cmd/staticcheck@latest"
  elif [ -z "$out" ]; then echo "ok (no output)"; else printf '%s\n' "$out" | head -n 40; fi
}

# ---------------------------------------------------------------- capstone
capstone_report() {
  name=$1
  dir=capstone/$name
  [ -d "$dir" ] || { echo "unknown capstone '$name'. Folders: $(ls capstone | tr '\n' ' ')"; exit 2; }
  case $name in
    kvstore) cn=1;; routeplanner) cn=2;; autocomplete) cn=3;; logstat) cn=4;;
    minisearch) cn=5;; gateway) cn=6;; orderbook) cn=7;; minivcs) cn=8;; *) cn=?;;
  esac
  echo "Capstone $cn: $name"
  echo "Spec: course/capstones.md, heading 'Capstone $cn'"

  hr "Files (lines)"
  find "$dir" -type f -not -path '*/.*' | sort | while read -r f; do printf '%6d  %s\n' "$(wc -l < "$f")" "$f"; done

  hr "Unfinished work markers"
  echo "'not implemented' in cmd: $(grep -rc 'not implemented' "$dir"/cmd 2>/dev/null | awk -F: '{s+=$2} END {print s+0}')"
  echo "TODO comments in .go files: $(grep -r 'TODO' --include='*.go' "$dir" 2>/dev/null | wc -l | tr -d ' ')"
  echo "TODO lines in README.md: $(grep -c 'TODO' "$dir/README.md" 2>/dev/null)"

  hr "gofmt -l"
  run gofmt -l "$dir"
  hr "go vet"
  run go vet "./$dir/..."
  hr "staticcheck"
  sc "./$dir/..."

  hr "go test -race -cover"
  go test -race -count=1 -timeout 180s -cover "./$dir/..." 2>&1 | head -n 40
  hr "skipped tests"
  echo "SKIP count: $(go test -count=1 -v "./$dir/..." 2>&1 | grep -c -- '--- SKIP')"
  echo "tests: $(grep -rh 'func Test' --include='*_test.go' "$dir" | wc -l | tr -d ' ')  benchmarks: $(grep -rh 'func Benchmark' --include='*_test.go' "$dir" | wc -l | tr -d ' ')  fuzz: $(grep -rh 'func Fuzz' --include='*_test.go' "$dir" | wc -l | tr -d ' ')"

  hr "API documentation"
  api_summary $(find "$dir" -name '*.go' -not -name '*_test.go')
  echo
  echo "Imports outside the standard library and foundry/:"
  grep -rhE '^\s*"[a-z0-9.-]+\.[a-z]+/' --include='*.go' "$dir" | sort -u | grep -v '"foundry/' || echo "  none"
}

# ------------------------------------------------------------------ module
module_report() {
  n=$1
  pkg=$(sed -n "s/^M${n} := //p" Makefile)
  [ -n "$pkg" ] || { echo "unknown module '$n'. Use a number from 1 to 34, or a capstone name."; exit 2; }
  nn=$(printf '%02d' "$n")
  pdir=problems/m$nn
  phase=$(grep -l "^## Module ${n}:" course/phase-*.md | head -1)
  section=$(awk -v n="$n" '$0 ~ "^## Module " n ":" {p = 1; next} /^## Module /{p = 0} p' "$phase")
  part() { printf '%s\n' "$section" | awk -v h="### Part $1" '$0 ~ "^" h {p = 1; next} /^### /{p = 0} p'; }

  grep "^## Module ${n}:" "$phase" | sed 's/^## //'

  echo "Spec: $phase"
  echo "Package: $pkg"
  echo "Problems: $pdir"

  hr "Part A: required operations vs exported API"
  echo "numbered items in Part A of the spec: $(part A | grep -cE '^[0-9]+\. ')"
  src=$(ls "$pkg"/*.go 2>/dev/null | grep -v '_test.go')
  for f in $src; do printf '%6d lines  %s\n' "$(wc -l < "$f")" "$f"; done
  echo "exported functions and methods:"
  # shellcheck disable=SC2086
  [ -n "$src" ] && grep -hE '^func (\([^)]+\) )?[A-Z]' $src | sed -E 's/^func (\(([^)]+)\) )?([A-Za-z0-9_]+).*/  \2 \3/' | sort | head -n 120
  echo
  # shellcheck disable=SC2086
  api_summary $src

  hr "Part B: tests, fuzz, benchmarks"
  tfiles=$(ls "$pkg"/*_test.go 2>/dev/null)
  if [ -z "$tfiles" ]; then echo "no test files"; else
    # shellcheck disable=SC2086
    echo "Test funcs: $(grep -h 'func Test' $tfiles | wc -l | tr -d ' ')"
    # shellcheck disable=SC2086
    echo "Table-driven markers ([]struct): $(grep -h '\[\]struct' $tfiles | wc -l | tr -d ' ')"
    # shellcheck disable=SC2086
    echo "Fuzz funcs: $(grep -h 'func Fuzz' $tfiles | wc -l | tr -d ' ')"
    # shellcheck disable=SC2086
    echo "Benchmark funcs: $(grep -h 'func Benchmark' $tfiles | wc -l | tr -d ' ')"
    # shellcheck disable=SC2086
    echo "ReportAllocs calls: $(grep -h 'ReportAllocs' $tfiles | wc -l | tr -d ' ')"
  fi

  hr "Part C: design answers"
  echo "questions in the spec: $(part C | grep -cE '^[0-9]+\. ')"
  if [ -f "$pdir/README.md" ]; then
    notes=$(awk '/^## Notes \(Part C\)/{p = 1; next} p' "$pdir/README.md")
    echo "answer lines in $pdir/README.md: $(printf '%s\n' "$notes" | grep -c '[^[:space:]]')"
    echo "numbered answers: $(printf '%s\n' "$notes" | grep -cE '^[0-9]+[.)] ')"
    echo "words: $(printf '%s\n' "$notes" | wc -w | tr -d ' ')"
  else
    echo "no $pdir/README.md"
  fi

  hr "Part D: LeetCode files"
  printf '%-6s %-5s %-5s %-7s %-10s %-10s\n' number file test header complexity testfuncs
  part D | grep -E '^\| [0-9]+ \| [0-9]+ \|' | awk -F'|' '{gsub(/ /, "", $3); print $3}' | while read -r num; do
    f=$pdir/p$num.go; t=$pdir/p${num}_test.go
    hf=no; cx=no; tf=0; fe=no; te=no
    [ -f "$f" ] && fe=yes && { grep -qi 'leetcode.com' "$f" && hf=yes; grep -qE 'O\(' "$f" && cx=yes; }
    [ -f "$t" ] && te=yes && tf=$(grep -c 'func Test' "$t")
    printf '%-6s %-5s %-5s %-7s %-10s %-10s\n' "$num" "$fe" "$te" "$hf" "$cx" "$tf"
  done

  hr "Part E: stretch"
  if [ -d "stretch/m$nn" ]; then ls -1 "stretch/m$nn"; else echo "no stretch/m$nn folder"; fi

  hr "gofmt -l"
  run gofmt -l "$pkg" "$pdir"
  hr "go vet"
  run go vet "./$pkg/..." "./$pdir/..."
  hr "staticcheck"
  sc "./$pkg/..." "./$pdir/..."

  hr "go test -race -cover: $pkg"
  go test -race -count=1 -timeout 180s -cover "./$pkg/..." 2>&1 | head -n 40
  hr "go test -race -cover: $pdir"
  go test -race -count=1 -timeout 180s -cover "./$pdir/..." 2>&1 | head -n 40

  hr "Coverage of $pkg (statements)"
  coverage_of "./$pkg/..."

  if [ "$fuzz" -eq 1 ]; then
    hr "Fuzz (5 seconds each)"
    grep -rhoE 'func (Fuzz[A-Za-z0-9_]*)' --include='*_test.go' "$pkg" | awk '{print $2}' | while read -r fn; do
      echo "-- $fn"
      (cd "$pkg" && go test -run '^$' -fuzz "^${fn}\$" -fuzztime=5s . 2>&1 | tail -n 8)
    done
  fi
}

case $target in
  ''|*[!0-9]*) capstone_report "$target" ;;
  *) module_report "$target" ;;
esac
