input=$(cat)

cwd=$(echo "$input" | jq -r '.workspace.current_dir // .cwd // ""')
model=$(echo "$input" | jq -r '.model.display_name // ""')
used=$(echo "$input" | jq -r '.context_window.used_percentage // empty')
session_id=$(echo "$input" | jq -r '.session_id // empty')
effort=$(echo "$input" | jq -r '.effort.level // .effort // empty' 2>/dev/null)
if [ -z "$effort" ]; then
  effort=$(jq -r '.effortLevel // empty' "$HOME/.claude/settings.json" 2>/dev/null)
fi

parts=()

if [ -n "$model" ]; then
  if [ -n "$effort" ]; then
    parts+=("$model ($effort)")
  else
    parts+=("$model")
  fi
fi

if [ -n "$used" ]; then
  parts+=("ctx: ${used%.*}%")
fi

if [ -n "$cwd" ] && branch=$(git -C "$cwd" branch --show-current 2>/dev/null); then
  [ -z "$branch" ] && branch=$(git -C "$cwd" rev-parse --short HEAD 2>/dev/null)
  git_dir=$(git -C "$cwd" rev-parse --git-dir 2>/dev/null)
  case "$git_dir" in
    */worktrees/*) parts+=("⎇ $branch [wt: ${git_dir##*/worktrees/}]") ;;
    *) parts+=("⎇ $branch") ;;
  esac
fi

pins_file="$HOME/.claude/pins/$session_id.json"
if [ -n "$session_id" ] && [ -f "$pins_file" ]; then
  pins=$(jq -r 'if type == "array" then length else (.pins // []) | length end' "$pins_file" 2>/dev/null)
  [ -n "$pins" ] && [ "$pins" != "0" ] && parts+=("📌 $pins")
fi

# wm code mode: show a segment when the current branch is under code mode.
wm_code_mode="$HOME/git/dotfiles/harness/plugins/wm/bin/wm-code-mode.sh"
if [ -n "$cwd" ] && [ -x "$wm_code_mode" ]; then
  seg=$("$wm_code_mode" status "$cwd" 2>/dev/null || true)
  [ -n "$seg" ] && parts+=("$seg")
fi

out=""
for p in "${parts[@]}"; do
  out="${out:+$out | }$p"
done
printf "%s" "$out"
