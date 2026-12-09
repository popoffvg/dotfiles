#!/usr/bin/env bash
# UserPromptSubmit hook: tell the model where the wm ADRs + spec live,
# and recall the spec's current phase + that phase's rule.
# The .notes dir may sit in cwd or in any parent folder — walk up to find it.
# Emits one context line on stdout when found; silent otherwise.
set -euo pipefail

INPUT=$(cat)
CWD=$(echo "$INPUT" | jq -r '.cwd // ""' 2>/dev/null) || exit 0
[[ -z "$CWD" || ! -d "$CWD" ]] && exit 0

# A declared .notes symlink follows the branch: point it at the branch store when
# one was declared, else at the repo store. Runs before the walk-up so the line
# below names the notes this prompt will actually use. No-op on a real .notes dir.
# shellcheck source=notes-store.sh
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/notes-store.sh"
notes_reconcile "$CWD" || true
# Bring the commits other workspaces landed into this session's working copy.
if command -v jj >/dev/null 2>&1 && own=$(notes_find_dir "$CWD"); then
  notes_sync "$own" 2>/dev/null || true
fi

dir="$CWD"
while :; do
  if [[ -d "$dir/.notes" ]]; then
    notes="$dir/.notes"
    where="cwd"
    [[ "$dir" != "$CWD" ]] && where="parent ($dir)"
    line="wm notes at $notes ($where)."
    if [[ -f "$notes/spec.md" ]]; then
      line="$line spec: $notes/spec.md."
      # Recall the spec phase: read the `status:` key from the YAML frontmatter block.
      status=$(grep -m1 '^status:' "$notes/spec.md" 2>/dev/null | sed 's/^status:[[:space:]]*//' | awk '{print $1}') || true
      [[ -n "${status:-}" ]] && line="$line PHASE: ${status}."
    fi
    [[ -d "$notes/adr" ]] && line="$line adr: $notes/adr/."
    streams=("$notes"/stream-*/todos)
    [[ -d "${streams[0]}" ]] && line="$line streams: $notes/stream-*/todos/."
    echo "$line"
    exit 0
  fi
  parent=$(dirname "$dir")
  [[ "$parent" == "$dir" ]] && break   # reached filesystem root
  dir="$parent"
done

exit 0
