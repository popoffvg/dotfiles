---
name: tour-v3
description: Explain a code change as a lesson that an experienced colleague gives about a new feature — the problem, the idea, the parts, one real example walked through each flow with the design decisions told where they show, and what can break — as `.notes/TOUR-<slug>.md`, plus miZed line comments that continue the talk at the code in the same order. Use on "tour-v3", "tour with mized comments", "explain this change like a colleague", "teach me this diff", "walk me through the change in mized", or when the operator works in miZed and wants to understand the design and the flow changes of a diff.
allowed-tools: Bash(~/.claude/scripts/mized-mcp.sh:*), Bash(~/.claude/scripts/zed-diff.sh:*)
version: 0.3.0
---

# tour-v3

**Product.** A lesson about one change, in two parts that the operator reads in one order:

- **Talk.** `<repo>/.notes/TOUR-<slug>.md`. The author of the change explains it to a colleague: why it exists, how to think about it, and what happens when it runs. The reader ends with the model that the author has.
- **Comments.** miZed line comments in the `default` store, which the editor shows, one per place where the talk points at the code. Each starts with `[n/N]`, in the order of the talk, so the reader walks them after the doc, or beside it.

**The reader** knows the language and the repo in general, and does not know this change or its domain. A reader who stops after any section still has a correct, smaller model.

`<slug>` is the change in 2 to 4 kebab-case words.

## Steps

1. **Check the channel.** Load `agent-to-user`. When the environment is not `mized`, stop and tell the operator to use `tour-v2`. Call `list_workspaces` and keep the `workspace_id` whose root holds the repo. Without `mcp__mized__*` tools, call `~/.claude/scripts/mized-mcp.sh call <tool> -` with the JSON on stdin and the sandbox off. Done when you have the workspace id.
2. **Pin the change.** Take the base and the tip from [tour-v2: Sources](../tour-v2/SKILL.md#sources). A comment anchors to a working-tree line, so the tip MUST be the checkout. When the tip is another commit, check it out. When the working tree has changes, ask the operator first. Done when you have the base, the tip, and the checkout path.
3. **Learn it as the author knows it.** Read the commit messages or the PR body, the notes of the task, and every changed file in full at the tip. Find the components, the flows from trigger to outcome, the state and where it lives, and each decision: a place where the code chose one way and another way was possible. Done when you can answer the [exit questions](#exit-questions) without the source.
4. **Pick the example.** Choose one concrete case that runs through the main flow and hits the step that a reader gets wrong. Give it real values: a terminal name, a session id, a time. Done when the example reaches the outcome of the change.
5. **Write the talk** in the [Talk layout](#talk-layout), in the [Voice](#voice). Done when every exit question has its answer in the body, and every reason has a source or the label "(my reading)".
6. **Write the comments.** List the places where the talk says "here" about a line. Call `list_comments` on the `default` store. When it holds comments, ask the operator before you call `clear_comments`: they can be the operator's own. Then call `add_comment` once per place, in talk order, with `workspace_id`, the absolute `path`, `line`, `end_line`, and the text of [Comment format](#comment-format). Done when `list_comments` returns the N new comments.
7. **Hand it over.** Call `open_file` with the doc path. Open the [commit diff](#commit-diff) in miZed. In chat, give the doc path, the number of comments, and the idea of the change in one sentence. Done when the doc and diff are open.

## Commit diff

Use `EDITOR=mized ~/.claude/scripts/zed-diff.sh -C <checkout> <base> <tip>` outside the sandbox. For a working-tree tour, pass `<base>` alone. Check that the script reports a file count. If the diff cannot open, report the error and keep the talk available.

## Exit questions

- What problem does the change solve, and what did people do before it?
- What is the one rule that the whole design follows?
- Which parts exist, and which one owns the state?
- What happens, step by step, in the main flow, and what changed in each flow that existed before?
- Why is each decision this way, and what does it cost?
- Where can it break, and what would you check first in review?

## Talk layout

```markdown
# <the feature, in the words of its user>

Range `<base>..<tip>`. N miZed comments, in the order of this talk.

## Contents
<one link per ## and ### heading>

## The problem
<the situation before the change, as one concrete scene; what it cost; what people did instead>

## The idea
<the change in one sentence, then the one rule that the design follows: at most 3 nouns and 1 verb>

## It is not                                     (only when a wrong model is likely)
- <a model a reader brings from a nearby tool> — <the fact that breaks it>

## The parts
<one component figure from `show-me`; one line per part: what it does and what it owns; where the state lives>

## One run, from start to end
<the example, told in the order it runs; one ### per flow, in run order>

### <flow in domain words>, <trigger>
<1 to 3 sentences that move the example into this flow>
<the flow in the `show-me` Flows form>
<each decision that this flow shows, told at the step where it shows: what we chose, why, what it costs, and the other way when a source shows it>

## Where it can break
<each risk as: the case, what happens, the line that decides it; then what you would check first in review>

## Check yourself
1. <exit question about this change>
   <details><summary>Answer</summary><the answer, with the section that shows it></details>

## Not checked
- <what you did not open, run, or verify>
```

- Draw each figure with `show-me`. Draw each flow in the [Flows](../show-me/references/show-code.md#flows) form of `show-me`: run-order pseudocode with the `# +`, `# ~ was:`, and `# -` markers and a `path:line` on each step.
- A decision belongs to the first flow step where it shows. Do not collect decisions in a list of their own.
- Keep the prose under about 1200 words. Figures and code blocks do not count.

## Voice

- Write as the author who talks to a colleague: "we", "here", "this is why". Give the reason before the detail it explains.
- Start each section from what the reader knows after the section before it. Gloss each term once, where the talk first uses it.
- Keep the ASD-STE100 rules (`~/.claude/rules/language.md`): short sentences, active voice, no idioms, no jokes.
- Do not invent a reason. A reason with no source in the code, a comment, a commit, or the notes gets "(my reading)".

## Comment format

```text
[4/9] One run · the sweep
Here the sweep decides, and only here. Every reason to skip a session is in this function, so --dry-run can print the full decision and stop.
Next: [5/9] the compaction in hibernate.
```

- Line 1: `[n/N]`, the section of the talk, and the flow or decision.
- Then what the colleague says while they point at these lines, in at most 3 sentences. Say why, not what: the reader sees the code.
- The last line names the next comment.
- Each comment is true when read alone.
