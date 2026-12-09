#!/usr/bin/env bash
# Commit of the .notes jj repo. The Stop hook runs it at the end of every turn;
# Codex calls it at route end. Acts only when a
# .notes/.jj repo exists (walks up from cwd, same as notes-locate.sh).
# No-op when: jj absent, no .notes/.jj, or the working copy has no changes.
set -euo pipefail

command -v jj >/dev/null 2>&1 || exit 0

INPUT=$(cat)
CWD=$(echo "$INPUT" | jq -r '.cwd // ""' 2>/dev/null) || exit 0
[[ -z "$CWD" || ! -d "$CWD" ]] && exit 0

lib="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/notes-store.sh"
# shellcheck source=notes-store.sh
source "$lib"
notes=$(notes_find_dir "$CWD") || exit 0

# $notes is this session's own workspace: the store for the main checkout, or
# the `wt-<name>` workspace for a linked worktree. Agent workspaces land through
# notes-workspace.sh. The fallback message names the changed basenames, since
# the hook cannot know the intent.
notes_commit "$notes" || true
notes_land "$notes" || true
exit 0
