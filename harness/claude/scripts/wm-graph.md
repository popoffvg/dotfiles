---
name: wm-graph.py
description: Print the TODOs of a wm spec as streams, with the git graph of their branches and each TODO on its commit, as JSON for the wm-graph TUI.
args: "[notes-dir] [--repo <checkout>]"
needs: python3, git
used_by: the wm-graph TUI (harness/apps/wm-graph)
---
