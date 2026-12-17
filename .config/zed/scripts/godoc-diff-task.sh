#!/usr/bin/env bash
# Usage: godoc-diff-task.sh package|module
# Asks for a git tag or commit, then opens the Go doc page that marks each change since it.
set -euo pipefail

scope=${1:?usage: godoc-diff-task.sh package|module}
pkg_dir=$(dirname "$ZED_FILE")
cd "$pkg_dir"

latest=$(git describe --tags --abbrev=0 2>/dev/null || echo HEAD)
prompt="Compare the Go doc with a git tag or commit"
if ! ref=$(osascript -e "text returned of (display dialog \"$prompt\" default answer \"$latest\")" 2>/dev/null); then
  exit 0
fi
[[ -z "$ref" ]] && exit 0

case "$scope" in
  package) target=. ;;
  module) target="$(go list -m -f '{{.Dir}}')/..." ;;
  *) echo "godoc-diff-task: unknown scope $scope, want package or module" >&2; exit 2 ;;
esac

page=$("$HOME/.local/bin/godoc-diff" -base "$ref" "$target")
open "$page"
