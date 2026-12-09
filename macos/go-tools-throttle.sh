#!/usr/bin/env bash
# Set running gopls and golangci-lint processes to nice 10; --watch repeats every 5 s.
set -euo pipefail

throttled_tools=(gopls golangci-lint)
watch_interval_seconds=5

throttle_once() {
  local tool pid
  for tool in "${throttled_tools[@]}"; do
    for pid in $(pgrep -x "$tool" || true); do
      renice -n 10 -p "$pid" >/dev/null 2>&1 || true
    done
  done
}

if [[ "${1:-}" != "--watch" ]]; then
  throttle_once
  exit 0
fi
while true; do
  throttle_once
  sleep "$watch_interval_seconds"
done
