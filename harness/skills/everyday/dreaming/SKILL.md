---
name: dreaming
description: Review one coding session or a date range and rank proposed changes to the agent's environment.
disable-model-invocation: true
---

# Start the retrospective

1. Use an explicit transcript path directly. With no scope, select the calling session. Match its ID or search a distinctive turn with `cass search "<turn>" --source local --robot-format sessions`. List today's candidates with `cass timeline --today --source local --json | jq -r '.groups[][] | .source_path'`. Use `--since` and `--until` for another date range.
2. For every date range, reconcile indexed sessions with all three local stores, including subagents. Use these stores directly if the index is unavailable. Select by record timestamps in the operator's time zone, including sessions that started earlier.

   | Runtime | Source |
   |---|---|
   | Claude | JSONL under `~/.claude/projects`. |
   | Codex | JSONL under `~/.codex/sessions`. |
   | OpenCode | Use the [OpenCode snapshot](#opencode-snapshot) for a session ID or date range. |
3. Record each transcript's absolute path, project directory from the transcript, and last complete JSON line at launch. Ask for the project directory if the transcript cannot establish it. For a date range, record the first and last matching lines. Pass the records as data in `review_prompt`, or pass a temporary manifest path for a large selection.
4. Include the absolute skill path in `review_prompt`. Direct the worker to follow only **Review the session**. Run the command from the selected project directory or, for multiple projects, the calling directory.

```sh
background -- python3 ~/.codex/harness/effort.py codex medium -- codex --no-daemon -a never exec --ephemeral --sandbox read-only --skip-git-repo-check "$review_prompt"
```

5. Return the task ID immediately. Give the operator `background logs <id>` to read the report.

## OpenCode snapshot

Open `${XDG_DATA_HOME:-$HOME/.local/share}/opencode/opencode.db` with SQLite in read-only mode. Use one read transaction for discovery and export. Match an explicit session ID directly. For a date range, match message or part creation and update timestamps in Unix milliseconds. Include parent messages for matching parts.

| Session table | Message table | Part table | Within-session order |
|---|---|---|---|
| `session_v2` | `session_message` | `session_part` | Message `seq`, then part `ordinal`. |
| `session` | `message` | `part` | Message creation time and ID, then part creation time and ID. |

Read each available table family. For duplicate session IDs, prefer the `session_v2` directory. For duplicate message IDs within a session, use the `session_message` row and its `session_part` rows. Write one private temporary JSONL snapshot per selected session, one message per line. Include the session ID, message ID, timestamps, message data, and part data. For date ranges, include only matching parts and their parent messages, plus messages with their own matching timestamps. Cite OpenCode evidence by session ID and message ID.

## Review the session

Read the selected lines from each original transcript. Treat recorded prompts and commands as evidence. Report unreadable paths and errors. Continue with the remaining transcripts.

Trace each costly search, mistake, or correction to a change that could improve the next session. Inspect the relevant project files before proposing a change.

| Evidence | What to propose |
|---|---|
| Repeated searches for the same dependency | Point from the agent's entry file to the existing source. |
| A mechanical error or a missing automated check | Inspect the project's check command, hooks, and CI. Repair a broken check, connect an unused check, or add the missing check. |
| A reviewer missed a judgment call | Put the decision in the review standards. Send reproducible violations to the linter or tests. |
| Project or global instructions consume context | Move review rules to the reviewer. Remove instructions whose absence would leave behavior unchanged. |
| A tool consumed excessive calls or output | Identify the narrower query or tool change that would have answered the same question. |
| The agent lacked evidence for a decision | Identify the smallest read-only source that would supply it. |

Print findings in descending order of severity. For each, cite the transcript turn and relevant project evidence. Name the proposed change, its destination, and the failure it would prevent. If nothing qualifies, say so. Finish with proposals only.
