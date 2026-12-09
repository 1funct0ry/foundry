#!/usr/bin/env bash
# sync-skills.sh: keep the agent skills of all tools identical.
#
# The source of truth is .agents/skills/. Codex and Antigravity read that folder
# directly. This script copies each skill to the folders of the tools that read
# a different path:
#   .claude/skills/   Claude Code
#   .cursor/skills/   Cursor
#
# Usage:
#   scripts/sync-skills.sh          copy the skills (overwrites the copies)
#   scripts/sync-skills.sh --check  only compare; exit 1 if a copy is different or missing
#
# It does not delete anything. If you remove a skill from .agents/skills/,
# remove its copies by hand.

set -u
cd "$(dirname "$0")/.." || exit 1

src=.agents/skills
targets=".claude/skills .cursor/skills"
check=0
[ "${1:-}" = "--check" ] && check=1

[ -d "$src" ] || { echo "missing $src"; exit 1; }

status=0
for skill in "$src"/*/; do
  name=$(basename "$skill")
  for t in $targets; do
    dest=$t/$name
    if [ "$check" -eq 1 ]; then
      if [ ! -d "$dest" ]; then
        echo "missing:   $dest"; status=1
      elif ! diff -rq "$skill" "$dest" >/dev/null 2>&1; then
        echo "different: $dest"; status=1
      fi
    else
      mkdir -p "$dest" && cp -R "$skill". "$dest"/ && echo "synced $dest"
    fi
  done
done

if [ "$check" -eq 1 ]; then
  [ "$status" -eq 0 ] && echo "all skill copies match $src"
fi
exit "$status"
