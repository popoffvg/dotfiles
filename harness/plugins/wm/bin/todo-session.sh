#!/usr/bin/env bash
# Ties a TODO in `impl` to the Claude session that implements it, and reminds that session to write
# its traps to the TODO's `## Gotchas`.
#
#   todo-session.sh prompt   UserPromptSubmit: a prompt with `impl TODO-S<s>-<n>` stamps `session: <id>` in
#                            TODO-S<s>-<n>.md; then every `status: impl` TODO of this session gets a reminder line.
#   todo-session.sh skill    PreToolUse(Skill): the `code` / `impl` skill with `impl TODO-S<s>-<n>` args stamps it.
#                            Each stamp asks the session to pin the TODO file, spec.md, and the TODO's PRs.
#   todo-session.sh commit   PostToolUse(Bash): a `git commit --fixup` of this session gets the reminder,
#                            because a fixup means a trap was found. Reaches subagents too.
#   todo-session.sh pr       PostToolUse(Bash): `gh pr create` or a `gs` submit appends each PR link
#                            of its output to `prs:` of this session's TODO, and asks the session to pin them.
#
# The notes dir is the first `.notes` at or above cwd. Silent when no TODO matches.
set -euo pipefail

MODE="${1:-}"
INPUT=$(cat)
# A TODO id after `TODO-`: `S<stream>-<position>`, both counted from 1.
TODO_ID='S[0-9]+-[0-9]+'
field() { echo "$INPUT" | jq -r "$1 // \"\"" 2>/dev/null || true; }

SESSION=$(field .session_id)
CWD=$(field .cwd)
[[ -n "$SESSION" && -n "$CWD" && -d "$CWD" ]] || exit 0

notes=""
dir="$CWD"
while :; do
  if [[ -d "$dir/.notes" ]]; then notes="$dir/.notes"; break; fi
  parent=$(dirname "$dir")
  [[ "$parent" == "$dir" ]] && exit 0
  dir="$parent"
done
notes=$(cd "$notes" && pwd -P)

todo_file() {
  find "$notes" -path '*/stream-*/todos/TODO-'"$1"'.md' -not -path '*/archived/*' 2>/dev/null | head -1
}

# stamp_session ID: write `session: <id>` into the frontmatter of TODO-S<s>-<n>.md, after `status:`.
stamp_session() {
  local file
  file=$(todo_file "$1")
  [[ -n "$file" ]] || return 0
  SESSION="$SESSION" perl -0pi -e '
    my $id = $ENV{SESSION};
    s{\A(---\n.*?)(\n---\n)}{
      my ($head, $end) = ($1, $2);
      if ($head =~ /^session:/m) { $head =~ s/^session:[^\n]*/session: $id               # the Claude session that runs impl; written by bin\/todo-session.sh/m; }
      else { $head =~ s/^(status:[^\n]*)/$1\nsession: $id               # the Claude session that runs impl; written by bin\/todo-session.sh/m; }
      "$head$end"
    }se;
  ' "$file"
}

# session_todo: the TODO-S<s>-<n>.md whose `session:` is this session, the newest when several match.
session_todo() {
  local file newest=""
  while IFS= read -r -d '' file; do
    grep -q "^session:[[:space:]]*$SESSION" "$file" || continue
    if [[ -z "$newest" || "$file" -nt "$newest" ]]; then newest=$file; fi
  done < <(find "$notes" -path '*/stream-*/todos/TODO-*.md' -not -name '*.agent.md' -not -name '*.test.md' -not -path '*/archived/*' -print0 2>/dev/null)
  echo "$newest"
}

# append_prs FILE URL...: add each URL to `prs: [...]` in the frontmatter of FILE, once.
append_prs() {
  local file="$1"; shift
  URLS="$*" perl -0pi -e '
    my @new = split / /, $ENV{URLS};
    s{\A(---\n.*?)(\n---\n)}{
      my ($head, $end) = ($1, $2);
      my @old = $head =~ /^prs:[ \t]*\[([^\]\n]*)\]/m ? grep { length } split /[\s,]+/, $1 : ();
      my %seen; my @all = grep { !$seen{$_}++ } @old, @new;
      my $line = "prs: [" . join(", ", @all) . "]";
      if ($head =~ /^prs:/m) { $head =~ s/^prs:[ \t]*\[[^\]\n]*\]/$line/m; }
      else { $head .= "\n$line                     # PR links of this TODO; written by bin\/todo-session.sh"; }
      "$head$end"
    }se;
  ' "$file"
}

# reminder: one line per `status: impl` TODO whose `session:` is this session.
reminder() {
  local file n agent
  while IFS= read -r file; do
    [[ -n "$file" ]] || continue
    head -20 "$file" | grep -q '^status:[[:space:]]*impl' || continue
    head -20 "$file" | grep -q "^session:[[:space:]]*$SESSION" || continue
    n=$(basename "$file" .md)
    agent="${file%.md}.agent.md"
    echo "You implement $n (status impl). Write each trap you meet — a wrong assumption, a command that fails in a non-obvious way, a review finding that a rule did not prevent — to $agent ## Gotchas before the next edit (capture-gotcha skill format); squash promotes them to GOTCHAS.md."
  done < <(find "$notes" -path '*/stream-*/todos/TODO-*.md' -not -name '*.agent.md' -not -name '*.test.md' -not -path '*/archived/*' 2>/dev/null)
}

# pin_urls FILE: the links worth a pin for TODO FILE — the file, the spec, and each PR in `prs:`.
pin_urls() {
  local file="$1"
  echo "file://$file"
  [[ -f "$notes/spec.md" ]] && echo "file://$notes/spec.md"
  head -20 "$file" | grep -E '^prs:' | grep -oE 'https://[^],[:space:]]+' || true
}

# pin_text URL...: ask the session to pin each URL; a hook cannot call an MCP tool itself.
pin_text() {
  [[ $# -gt 0 ]] || return 0
  echo "Pin each link of this TODO session that the pins list does not hold: call mcp__pins__pin once per link — $*."
}

# pin_line ID: the pin request for TODO-S<s>-<n>.md, its spec, and its PRs.
pin_line() {
  local file
  file=$(todo_file "$1")
  [[ -n "$file" ]] || return 0
  pin_text $(pin_urls "$file")
}

TODO_MOVE="$(dirname "${BASH_SOURCE[0]}")/todo-move.sh"

# todo_id_in TEXT [WORD]: the first `S<s>-<n>` of a `TODO-S<s>-<n>` in TEXT, after WORD when WORD is given.
todo_id_in() {
  local prefix=""
  [[ -n "${2:-}" ]] && prefix="$2[[:space:]]+"
  grep -oE "${prefix}TODO-$TODO_ID" <<<"$1" | head -1 | sed -E 's/.*TODO-//' || true
}

# move_todo FILE TO: in TODO phase mode, move FILE to status TO; a move outside the machine is skipped.
move_todo() {
  local file="$1" to="$2"
  "$TODO_MOVE" enabled "$notes" || return 0
  [[ -n "$file" ]] || return 0
  "$TODO_MOVE" set "$file" "$to" >&2 || true
}

# deliver_todo: a prompt that asks to deliver moves the TODO it names, or this session's TODO, to `deliver`.
deliver_todo() {
  local prompt n file
  prompt=$(field .prompt)
  grep -qiE '(^|[^[:alnum:]_-])deliver([^[:alnum:]_-]|$)' <<<"$prompt" || return 0
  n=$(todo_id_in "$prompt" deliver)
  if [[ -n "$n" ]]; then file=$(todo_file "$n"); else file=$(session_todo); fi
  move_todo "$file" deliver
}

# phase_line: in TODO phase mode, the status of this session's TODO and its allowed next moves.
phase_line() {
  local file from
  "$TODO_MOVE" enabled "$notes" || return 0
  file=$(session_todo)
  [[ -n "$file" ]] || return 0
  from=$("$TODO_MOVE" status "$file")
  echo "TODO phase: $(basename "$file" .md) is $from. Next: $("$TODO_MOVE" next "$from")."
}

case "$MODE" in
  prompt)
    n=$(todo_id_in "$(field .prompt)" impl)
    if [[ -n "$n" ]]; then stamp_session "$n"; pin_line "$n"; fi
    reminder
    deliver_todo
    phase_line
    ;;
  skill)
    skill=$(field .tool_input.skill)
    case "$skill" in code|wm:code|wm:code:impl|impl|wm:impl|wm-code-impl) ;; *) exit 0 ;; esac
    n=$(todo_id_in "$(field .tool_input.args)")
    if [[ -n "$n" ]] && { [[ "$skill" == *impl* ]] || field .tool_input.args | grep -qE '^[[:space:]]*impl'; }; then
      stamp_session "$n"
      move_todo "$(todo_file "$n")" impl
      text=$(pin_line "$n")
      [[ -n "$text" ]] && jq -n --arg t "$text" \
        '{hookSpecificOutput: {hookEventName: "PreToolUse", additionalContext: $t}}'
    fi
    ;;
  commit)
    cmd=$(field .tool_input.command)
    [[ "$cmd" == *"git commit"* && ( "$cmd" == *"--fixup"* || "$cmd" == *"fixup!"* ) ]] || exit 0
    text=$(reminder)
    [[ -n "$text" ]] || exit 0
    jq -n --arg t "A fixup landed. $text" \
      '{hookSpecificOutput: {hookEventName: "PostToolUse", additionalContext: $t}}'
    ;;
  pr)
    cmd=$(field .tool_input.command)
    echo "$cmd" | grep -qE 'gh[[:space:]]+pr[[:space:]]+create|(^|[^[:alnum:]_-])gs[[:space:]]' || exit 0
    urls=$(printf '%s\n%s\n' "$(field .tool_response.stdout)" "$(field .tool_response.stderr)" \
      | grep -oE 'https://[^[:space:]]+/pull/[0-9]+' | awk '!seen[$0]++' | tr '\n' ' ' || true)
    [[ -n "${urls// /}" ]] || exit 0
    file=$(session_todo)
    [[ -n "$file" ]] || exit 0
    append_prs "$file" $urls
    jq -n --arg t "$(pin_text $urls)" \
      '{hookSpecificOutput: {hookEventName: "PostToolUse", additionalContext: $t}}'
    ;;
esac
exit 0
