---
name: mized-mcp.sh
description: Run the miZed MCP bridge from the fork checkout, as an MCP stdio server with no arguments or as a one-shot `list` or `call <tool> [json|-]` CLI.
args: "[list | call <tool> [json|-]]"
env: "ZED_FORK_DIR (default ~/Documents/git/zed), MIZED_MCP_ADRESS (terminal address file), MIZED_MCP_ADDRESS_FILE (override), default ~/.mized-mcp-address"
needs: "A miZed app and matching mized-mcp in ~/.local/bin, or a bridge built from the checkout"
used_by: agent-to-user skill; open-file.sh (miZed host); the `mized` MCP server in the Claude and Codex configs
---
