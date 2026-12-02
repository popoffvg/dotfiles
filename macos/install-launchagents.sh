#!/usr/bin/env bash
# Install every *.plist in this directory as a user LaunchAgent.
# ~/Library is stow-ignored (runtime state), so LaunchAgents are copied, not
# symlinked. Idempotent: bootout before bootstrap, silent when not loaded.
set -euo pipefail

src_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
dest_dir="$HOME/Library/LaunchAgents"
mkdir -p "$dest_dir"

for plist in "$src_dir"/*.plist; do
  [ -e "$plist" ] || continue
  label=$(basename "$plist" .plist)
  cp "$plist" "$dest_dir/"
  launchctl bootout "gui/$(id -u)/$label" 2>/dev/null || true
  # bootout returns before the job is gone; an early bootstrap fails with error 5.
  while launchctl print "gui/$(id -u)/$label" >/dev/null 2>&1; do sleep 0.2; done
  launchctl bootstrap "gui/$(id -u)" "$dest_dir/$(basename "$plist")"
  echo "loaded $label"
done
