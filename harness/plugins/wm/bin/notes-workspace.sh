#!/usr/bin/env bash
# Give one writer of a notes store its own jj workspace, and land its commits.
#
#   notes-workspace.sh add <name> [<notes-dir>]        print the workspace dir; create it on the trunk tip
#   notes-workspace.sh land <ws-dir> [-m <message>]    commit what is left, land, forget, remove the dir
#   notes-workspace.sh commit <ws-dir> [-m <message>]  commit and land; keep the workspace
#   notes-workspace.sh sync [<notes-dir>]              rebase the workspace @ onto the trunk tip
#   notes-workspace.sh list [<notes-dir>]              every workspace of the store, with its unlanded commits
#   notes-workspace.sh prune [<notes-dir>]             drop clean workspaces untouched for 24 hours
#
# <notes-dir> defaults to the nearest .notes at or above the cwd. Name a subagent
# workspace `<agent>-<id>`, for example `implementer-S1-3`. The trunk is the jj
# bookmark `notes`. Exit 2 = a conflicted commit was not landed.
# See code:ref-jj-notes.md § Workspaces. Tool index: wm:TOOLS.md
set -euo pipefail

# shellcheck source=notes-store.sh
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/notes-store.sh"

usage() {
  sed -e '1d' -e '/^[^#]/,$d' -e 's/^# \{0,1\}//' "${BASH_SOURCE[0]}"
  exit "${1:-0}"
}

main() {
  command -v jj >/dev/null 2>&1 || { echo "notes-workspace: jj is not installed" >&2; exit 1; }
  local cmd="${1:-}"
  [[ -z "$cmd" ]] && usage 1
  shift
  case "$cmd" in
    add)    cmd_add "$@" ;;
    land)   cmd_land "$@" ;;
    commit) cmd_commit "$@" ;;
    sync)   notes_sync "$(notes_arg "${1:-}")" ;;
    list)   cmd_list "$(notes_arg "${1:-}")" ;;
    prune)  cmd_prune "$(notes_arg "${1:-}")" ;;
    -h|--help) usage 0 ;;
    *) echo "notes-workspace: unknown command $cmd" >&2; usage 1 ;;
  esac
}

cmd_add() {
  local name="${1:-}"
  [[ -n "$name" ]] || { echo "notes-workspace add: a workspace name is required" >&2; exit 1; }
  notes_workspace_add "$(notes_arg "${2:-}")" "$name"
}

cmd_land() {
  local ws message
  ws=$(ws_arg "${1:-}")
  message=$(message_arg "${@:2}")
  notes_workspace_drop "$ws" "$message"
  # The caller's own workspace sees the landed commits at once.
  local own
  own=$(notes_find_dir "$PWD") && notes_sync "$own" || true
}

cmd_commit() {
  local ws message
  ws=$(ws_arg "${1:-}")
  message=$(message_arg "${@:2}")
  notes_commit "$ws" "$message"
  notes_land "$ws"
}

cmd_list() {
  local notes="$1" main
  main=$(notes_main_dir "$notes")
  jj -R "$main" workspace list -T 'name ++ "\t" ++ self.target().change_id().short() ++ "\n"' 2>/dev/null |
    while IFS=$'\t' read -r name _; do
      local unlanded
      unlanded=$(jj -R "$main" log --no-graph -r "($NOTES_TRUNK..$name@) ~ empty()" -T "\"x\\n\"" 2>/dev/null | wc -l | tr -d ' ')
      printf '%s\t%s unlanded\n' "$name" "$unlanded"
    done
}

cmd_prune() {
  local notes="$1" main store dir
  main=$(notes_main_dir "$notes")
  store="${main#"$(cd "$(notes_store_root)" && pwd -P)"/}"
  dir="$(notes_workspace_root)/$store"
  [[ -d "$dir" ]] || return 0
  find "$dir" -mindepth 1 -maxdepth 1 -type d -mtime +0 | while read -r ws; do
    local changed
    changed=$(jj -R "$ws" log --no-graph -r "($NOTES_TRUNK..@) ~ empty()" -T '"x"' 2>/dev/null)
    [[ -n "$changed" ]] && { echo "kept $ws: unlanded work"; continue; }
    notes_workspace_drop "$ws" && echo "pruned $ws"
  done
}

notes_arg() {
  local dir="${1:-}"
  [[ -n "$dir" ]] && { (cd "$dir" && pwd); return 0; }
  notes_find_dir "$PWD" || { echo "notes-workspace: no .notes jj repo at or above $PWD" >&2; exit 3; }
}

ws_arg() {
  local ws="${1:-}"
  [[ -d "$ws/.jj" ]] || { echo "notes-workspace: $ws is not a jj workspace" >&2; exit 1; }
  (cd "$ws" && pwd)
}

message_arg() {
  [[ "${1:-}" == "-m" ]] && echo "${2:-}"
  return 0
}

main "$@"
