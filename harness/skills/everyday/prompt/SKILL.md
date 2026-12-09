---
name: prompt
description: Write a goal prompt that an agent runs to the end without a call to the operator. `/prompt <use case>`.
disable-model-invocation: true
argument-hint: <use case>
---

# prompt — a goal prompt that runs without the operator

**Product.** One goal prompt in `<scratchpad>/prompt-<slug>.md`. The use case is `$ARGUMENTS`. With no arguments, ask for the use case in one line.

**Reader.** An agent: a subagent, or a new session that the operator starts with the prompt. The operator is not at the screen. Each question, approval, or permission prompt stops the run until the operator comes back.

**Cause.** A prompt that names only the result leaves each fork to the reader. At each fork the reader asks the operator, or guesses. A question costs the operator a context switch. A guess costs a wrong result. The prompt MUST make each decision in advance, so that the reader stops only for a true stop.

## Properties

The prompt MUST pass each property:

1. `one-result`: it names one result, with one verb and one object.
2. `cause-stated`: it states the problem or decision that the result serves.
3. `checks-on-result`: each property of the result has a pass/fail check on the result, not on the path.
4. `forks-decided`: each fork in the [forecast](#forecast-the-forks) has a decision and its reason in `<decisions>`.
5. `true-stops-only`: `<stop>` lists only the [true stops](#true-stops). Each stop says what the reader does until the operator answers.
6. `access-listed`: `<access>` lists each command, host, path, and tool outside the default permissions, so the operator approves them before the run.
7. `no-steps`: it holds no steps, no order of work, and no fact the reader reads from its own context.
8. `cold-reader-silent`: two cold readers name the same result, and neither has a question or a guess that changes the result.

## Steps

1. **Fill the parts.** Take the result, the cause, and the checks from the arguments, the conversation, and the sources that the use case names. Search the repo and the skills for existing work that does the same job. Done when each part has a fact or is marked open.
2. **Forecast the forks.** Walk the [forecast table](#forecast-the-forks) against the use case. Write each fork that applies as one row: the fork, your default, and the reason. Decide each fork that a fact or a convention settles. Done when each row has a default.
3. **Ask the operator once.** Put the open parts and only the forks with no settling fact in one `to-user` file. Give one `[decide]` block per item, with your recommendation first. Put the cause and the result first. Do not ask about a fork that the default settles. Done when the operator answered every block in one round.
4. **Write** the prompt under the [skeleton](#skeleton). Done when properties 1 to 7 pass.
5. **Cold check.** Give the prompt to two subagents in parallel, with the access of the reader. Ask each one for:
   - the result it delivers, in two sentences;
   - each point where it asks the operator, waits for an approval, or hits a permission prompt;
   - each point where it guesses;
   - each sentence it acts the same without.

   Turn each point of the second and third lists into a row of `<decisions>`, `<access>`, or `<stop>`. Delete each sentence of the fourth list, except a reason. Run the check again after a fix. Done when property 8 passes.
6. **Hand over.** Open the file with `~/.claude/scripts/open-file.sh`. In chat, list the defaults that the operator did not see, and the `<access>` rows to approve before the run.

## Forecast the forks

A fork is a point where the reader cannot go on without a choice. Check each row against the use case.

| Fork | The reader asks | Decide in advance |
|---|---|---|
| `scope-edge` | "This case too, or only the example?" | The rule behind the example, and one case outside the scope. |
| `reuse-or-new` | "Existing work does this. Reuse, wrap, or replace?" | The choice, with the path of the existing work. |
| `source-conflict` | "The doc and the code disagree. Which wins?" | Which source wins: code, config, a named file. |
| `missing-input` | "File, ticket, or value X is not there." | A fallback, or a skip with a note in the result. |
| `failing-check` | "A test or lint fails, also before my change." | Fix it, skip it, or stop. Name the checks that failed before the run. |
| `side-effect` | "May I push, commit, post, deploy, delete, or send?" | Allowed or forbidden for each action, with its target. |
| `permission` | A sandbox or tool permission prompt. | The command, host, or path in `<access>`. |
| `two-good-options` | "A or B? Both work." | The criterion that picks one: speed, size, the existing pattern. |
| `budget` | "This takes long. Go on?" | The limit in time, files, cost, or rounds, and what to deliver at the limit. |
| `done-or-more` | "Done. Do the follow-up too?" | Where the work stops, and where the follow-ups go. |

## True stops

The reader stops only for:

- `credential`: a login, a token, or a secret that the reader does not have.
- `irreversible`: an action that loses data or that other people see, and that `<decisions>` does not allow.
- `goal-wrong`: a fact that shows the result does not serve the cause.

For every other fork the reader takes the decision, writes it in the result, and goes on.

## Skeleton

```
<goal>Verb + result, in one sentence.</goal>
<cause>The problem or decision the result serves; the near result it rejects, and why.</cause>
<result>What exists at the end, where it lives, its shape. Give a filled-in sample when the shape matters.</result>
<checks>
- One pass/fail check per line: command → expected output, input → output, or a yes/no question.
</checks>
<decisions>
- <fork>: <decision> — <reason>.
</decisions>
<access>
- <command | host | path | tool> — <why the reader needs it>.
</access>
<stop>
- <true stop>: <what to do until the operator answers>.
Write every other choice and assumption in the result under "Decisions taken", and go on.
</stop>
<input>The data for this run, when the reader needs it.</input>
```

Keep the tag names the same across prompts.
