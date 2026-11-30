---
name: tour-v3
description: Explain a code change for review as one doc `.notes/TOUR-<slug>.md` — a mental model, a component map, the flow changes, and one section per design decision — plus miZed line comments on the lines where each decision or changed flow step shows. Use on "tour-v3", "tour with mized comments", "explain the design of this diff", "walk me through the change in mized", or when the operator works in miZed and wants to understand the design and the flow changes of a diff.
allowed-tools: Bash(~/.claude/scripts/mized-mcp.sh:*)
version: 0.2.0
---

# tour-v3

**Product.** Two things in miZed:

- **Doc.** `<repo>/.notes/TOUR-<slug>.md`: a mental model, a component map, the flow changes, and one section per design decision.
- **Comments.** One miZed line comment per decision, and one per changed flow step that no decision covers, in the comment store `tour-<slug>`. Each comment text starts with its slug, so a search for the slug lands on the comment and on its doc section.

The tour covers design and flow only. It does not list every changed symbol, and it does not comment on a hunk that holds no decision and changes no flow step.

`<slug>` is the change in 2 to 4 kebab-case words.

## Steps

1. **Check the channel.** Load `agent-to-user`. When the environment is not `mized`, stop and tell the operator to use `tour-v2`. Call `list_workspaces` and keep the `workspace_id` whose root holds the repo. Without `mcp__mized__*` tools, call `~/.claude/scripts/mized-mcp.sh call <tool> -` with the JSON on stdin and the sandbox off. Done when you have the workspace id.
2. **Pin the change.** Take the base and the tip from [tour-v2: Sources](../tour-v2/SKILL.md#sources). A comment anchors to a working-tree line, so the tip MUST be the checkout. When the tip is another commit, check it out. When the working tree has changes, ask the operator first. Done when you have the base, the tip, and the checkout path.
3. **Read the change.** Read the commit messages or the PR body, and every changed file in full at the tip. Done when you can say in 2 sentences what the change does and why.
4. **Find the components.** A component is a type, a module, a process, a file, or an external system that the change adds or alters, and the untouched neighbors it talks to. Done when each has one sentence of responsibility, and you know which boundaries moved.
5. **Find the flows.** A flow starts at a trigger (a CLI command, a handler, a hook, a timer, a login) and runs to an outcome at the system edge. Follow each changed function up to its trigger and down to its outcome. Done when you know each new, changed, and removed step, and what each changed step did before.
6. **Find the decisions.** A decision is a place where the code chose one way and another way was possible. Look at where state lives, which side owns a check, the order of steps, what fails loud or stays silent, and what the code leaves to the user. Name the rejected way only when the code, a comment, or a commit message shows it. Done when each decision has a reason you can point to, or the label "assumption".
7. **Write the doc** in the [Doc layout](#doc-layout). Apply the ASD-STE100 rules (`~/.claude/rules/language.md`). Done when each decision and each changed flow step has a `path:line` link.
8. **Write the comments.** Call `clear_comments` on the store, then `add_comment` once per comment in doc order, with `workspace_id`, `store`, the absolute `path`, `line`, `end_line`, and the text of [Comment format](#comment-format). Done when `list_comments` on the store returns the expected count.
9. **Hand it over.** Call `open_file` with the doc path. In chat, give the doc path, the store name, the change in one sentence, and the decision slugs. Done when the doc is open.

## Doc layout

Keep the doc under about 200 lines. Links to code are relative to `.notes/`, for example `../path/file.py#L12`.

1. **Title and contents.** `# Tour: <the change>`, one line with the range, then a table of contents that links each section, each flow, and each decision.
2. **Mental model.** At most 5 lines on what the change does and for whom, and one line on what the system did before it.
3. **Component map.** An ASCII box diagram of the components and the boundaries between them. Draw before and after when a boundary moves. Name where the state lives. Under it, one line per box with its responsibility.
4. **Flow changes.** Load `show-me`, and draw each flow in its [Flows](../show-me/references/show-code.md#flows) form: an H3 with the path in domain words and its trigger, the entry symbol in italic code, and one `python` block of run-order pseudocode with the `# +`, `# ~ was:`, and `# -` markers and a `path:line` on each step. Under each block, add one line: **Decisions:** the slugs of the decisions this flow shows. A flow comment names its step by the H3 slug and the step text.
5. **Design decisions.** One `### <slug>` per decision:
   - **Decision:** one sentence.
   - **Why:** one to three sentences.
   - **Rejected:** one sentence, only with evidence.
   - **Cost:** what the decision gives up, only when the code shows it.
   - **Where:** `path:line` links.
6. **Open points.** Each decision or step you could not verify, as `<slug>: <question>`. Leave the section out when none exist.

## Comment format

```text
compact-before-exit: send /compact and wait for idle before /exit.
A resumed session then loads the compacted context. A compaction over 600 s leaves the session open and unmarked.
Flow: hibernate, the compact and the wait steps.
```

- Anchor a decision comment on the lines that show it: a type, a boundary, a seam, a contract. Anchor a flow comment on the line that does the changed step.
- Line 1: the slug, then the decision, or the flow and what the step does now and did before (`hibernate: ~ compacts first, was: exits at once`).
- Then the reason in at most 3 sentences. State what the code chose and why, not what it does.
- The last line names the flow steps or the decision that the comment links to.
- Each comment is true when read alone.
