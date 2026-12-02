#!/bin/sh
# Set the miZed MCP address file variable, then make sure a miZed process has it.
# miZed publishes its MCP socket only when it starts with MIZED_MCP_ADDRESS_FILE set.
# macOS can reopen miZed at login before this agent runs; that copy has no variable.
# Restart only a copy that is younger than max_restart_age seconds, so no running session is closed.
set -eu

address_file="$HOME/.mized-mcp-address"
max_restart_age=180

launchctl setenv MIZED_MCP_ADDRESS_FILE "$address_file"

has_address_variable() {
	ps eww -p "$1" | grep -q 'MIZED_MCP_ADDRESS_FILE='
}

# `ps -o etime=` prints [[dd-]hh:]mm:ss; convert it to seconds.
age_seconds() {
	ps -o etime= -p "$1" | awk -F'[-:]' '{
		n = NF; s = $n + 60 * $(n - 1)
		if (n >= 3) s += 3600 * $(n - 2)
		if (n >= 4) s += 86400 * $(n - 3)
		print s
	}'
}

pid=$(pgrep -f '^/Applications/miZed.app/Contents/MacOS/zed( |$)' | head -n 1 || true)

if [ -z "$pid" ]; then
	open -a miZed
elif ! has_address_variable "$pid" && [ "$(age_seconds "$pid")" -lt "$max_restart_age" ]; then
	osascript -e 'tell application id "dev.mized.miZed" to quit'
	while kill -0 "$pid" 2>/dev/null; do sleep 1; done
	open -a miZed
fi
