#!/usr/bin/env bash
# TODO phase mode: check and make moves of `status:` in TODO-S<s>-<n>.md against bin/todo-moves.tsv.
# The mode is on when <notes-dir>/settings.json has `"todo_phase": true`.
#
#   todo-move.sh enabled <notes-dir>        exit 0 when the mode is on
#   todo-move.sh check <from> <to>          exit 0 when the move is a row; else print the allowed moves, exit 1
#   todo-move.sh next <from>                print one line: each allowed target and its writer
#   todo-move.sh status <file>              print the `status:` of a TODO file, or `-` when it has none
#   todo-move.sh set <file> <to>            write `status: <to>` when the move is a row; else exit 1
#
# Tool index — every .notes tool and its flags: wm:TOOLS.md
set -euo pipefail

MOVES="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/todo-moves.tsv"

main() {
  local cmd="${1:-}"
  shift || true
  case "$cmd" in
    enabled) jq -e '.todo_phase == true' "$1/settings.json" >/dev/null 2>&1 ;;
    check) check_move "$1" "$2" ;;
    next) next_moves "$1" ;;
    status) todo_status "$1" ;;
    set) set_status "$1" "$2" ;;
    *) echo "todo-move: unknown command '$cmd'; use enabled, check, next, status, or set" >&2; exit 2 ;;
  esac
}

check_move() {
  local from="$1" to="$2"
  if grep -v '^#' "$MOVES" | awk -F'\t' -v f="$from" -v t="$to" '$1 == f && $2 == t { found = 1 } END { exit !found }'; then
    return 0
  fi
  echo "todo-move: status move '$from' -> '$to' is not in the TODO status machine. Allowed from '$from': $(next_moves "$from")"
  return 1
}

next_moves() {
  local from="$1"
  grep -v '^#' "$MOVES" | awk -F'\t' -v f="$from" '$1 == f { printf "%s%s (%s)", sep, $2, $3; sep = ", " } END { print "" }'
}

todo_status() {
  local file="$1" value
  value=$(awk 'NR == 1 && $0 != "---" { exit } NR > 1 && $0 == "---" { exit } /^status:/ { print $2; exit }' "$file" 2>/dev/null || true)
  echo "${value:--}"
}

set_status() {
  local file="$1" to="$2" from
  from=$(todo_status "$file")
  [[ "$from" == "$to" ]] && return 0
  check_move "$from" "$to" || return 1
  TO="$to" perl -pi -e 'if (!$done && /^status:/) { s/^status:[ \t]*\S+/status: $ENV{TO}/; $done = 1 }' "$file"
}

main "$@"
