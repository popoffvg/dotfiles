# Opening files for the operator

Use miZed MCP for editor requests when it can perform the requested action and the user leaves the editor unspecified. Load `agent-to-user` for file opens, drafts, line comments, and code excerpts. Apply this rule when a workflow names a shell opener. The terminal host and `MIZED` control the shell fallback only.

Use `~/.claude/scripts/open-file.sh [--wait] <file>...` for the shell fallback. The script routes to miZed, Zed, or herdr and prints the path when no editor applies. Run the script outside the sandbox if permitted so it can reach the editor. `open-file.sh --host` reports the shell route.

In miZed and herdr, `--wait` returns when the tab or pane closes. In Zed, confirm that the user finished the edit before you read the file back. The Zed command can return while its tab stays open.
