#!/usr/bin/env bash
# Run the mized-mcp bridge of the miZed fork at ZED_FORK_DIR.
# No arguments: an MCP stdio server for an agent config. `list` and `call <tool> [json|-]`: one CLI call.
# Select the address file from the terminal. The bridge reads it for each request.
set -euo pipefail

fork_dir=${ZED_FORK_DIR:-$HOME/Documents/git/zed}
address_file=${MIZED_MCP_ADRESS:-${MIZED_MCP_ADDRESS_FILE:-$HOME/.mized-mcp-address}}

if [[ -z ${ZED_FORK_DIR:-} && -x $HOME/.local/bin/mized-mcp ]]; then
	exec "$HOME/.local/bin/mized-mcp" "$address_file" "$@"
fi

for profile in release debug; do
	bin=$fork_dir/target/$profile/mized-mcp
	[[ -x $bin ]] || continue
	exec "$bin" "$address_file" "$@"
done

printf 'mized-mcp: no binary in %s/target/{release,debug}; run: cargo build --release -p mized_mcp --bin mized-mcp\n' "$fork_dir" >&2
exit 1
