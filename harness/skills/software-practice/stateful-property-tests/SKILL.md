---
name: stateful-property-tests
description: "stateful-property-tests: how to write a property-based test that runs random sequences of the production commands, with one row per command and no second copy of their logic. Use when you write or review a state machine test, a model-based test, a rapid `Repeat` or Hypothesis `RuleBasedStateMachine` test, when a test helper applies state changes by hand, or when two property tests repeat the same setup and checks."
---

# stateful-property-tests — the test runs the production command

**Each row runs one production command, and the test holds no copy of what the command does.** The library draws the order and the inputs. You write the rows and the properties.

- `state-machine` owns what a command and an outside event are: [Commands](../state-machine/SKILL.md#commands).
- `wm:test-suite` owns the property of one function with no stored state, the input generators, and the triage of a failure: its `ref-property-based` reference.

Load [references/go-rapid.md](references/go-rapid.md) for a before and after of a real test, and before you write Go: it holds the code of each helper and the traps of `pgregory.net/rapid`.

## Steps

1. **Find the commands.** List every production function that changes the stored state, and every outside event. If a test helper applies changes by hand (`applyChangesToFolder`), the writes have no command: make one first, by the `state-machine` rules. Done when no test code writes the stored state.
2. **Write the rows.** One row per command and one per outside event, by [Rows](#rows). Done when a row draws its input, runs its command, and checks nothing.
3. **Write the properties**, by [Properties](#properties). Done when each command has a property that fails if the command does nothing or does too much.
4. **Add the row check and the reach check**, by [Reach](#reach). Done when a missing row, a row that always skips, and a rare case that no run reaches each fail the test.
5. **Sweep the break points** of each command with two or more effects, by [Break points](#break-points). Done when the sweep ends with a run that breaks nothing.
6. **Prove each property.** In a copy of the code, break the production rule that the property guards, run the one test that holds the property, and see that property fail. A test that stays green means one of three things: the property is too weak, no run reaches its case, or the broken code was not needed. A good reach count does not replace this step. Done when the report has a table with one row per property: the break, and the failure it gave.

## Rows

The **fake host** is the test's stand-in for everything outside the store: the clock, the processes, the signals, the load.

- **A row holds no logic.** It draws an input and runs one command, in about two lines. Counter-example: a `PublishTicket` row built the expected record `{state: waiting, caller}` and compared it, which is a second copy of the write.
- One helper runs the command for every row: it reads the state before, compares the results, checks that a refusal changed nothing, and checks every property of a change.
- Draw an input that exists in the state, also one that the command refuses. Skip only when there is nothing to draw.
- Skip only before the command runs. A skip after it leaves a change that no property checked.
- Read every "before" value ahead of the command, also the values that come from the fake host. A list of live callers that you compute after the command gives the wrong answer.
- An outside event row changes the fake host only. A row that edits the stored state is a hidden copy of a command. Example: an `endTask` row deleted the slot from the test's own slice, so the production `DecideTaskEnd` never ran in that test.

### Two adapters

When the repository has a real adapter and an in-memory one, each row runs the same command on both. Compare the results in the helper, and the two states after every step. The properties then read one side only.

- The comparison finds adapter differences. It cannot find a wrong rule, because both sides run the same rule. Only a property finds that.
- Compare a normal form: the same order, one form of "empty", no paths, no handles.
- Give each side its own fake host when a command changes the host, for example with a signal. Then compare the hosts too.
- When only one adapter exists, run on that one. Do not write a second adapter only for the comparison.

## Properties

| Kind | Reads | Where it lives |
| --- | --- | --- |
| Of a state: `no-task-in-two-slots` | One state | One list, checked after every step, also after an outside event |
| Of a change: `oldest-ticket-first` | The state before the command, the answer, and the state after | One list, checked by the helper after every command |
| Of the end of a run: `nothing-parks` | The state after the outside world is calm again and every live process ran its loop | Its own test |

- **A property never calls the production decision function.** A wrong rule would then check itself. State a consequence of the rule in its own words: "no live ticket is older than the admitted one", not `DecideAdmission(before) == result`.
- **A property of a change asks about a transition, not about a command**: "each task that went from waiting to running was the oldest live ticket". It then holds for every command, and it needs no expected state.
- **Start with the general properties of a change.** They catch a command that does nothing or too much:
  - `only-listed-transitions`: the command made only the transitions of its row in the command table of `state-machine`, which the test holds as data;
  - `only-the-named-task-changes`: nothing else changed;
  - `answer-matches-the-change`: something changed exactly when the answer says so.
- **A property of a state fails right after the command that breaks it.** Count the stored fact, not a later effect. Example: a property counted live programs, so a rule that gave away a third slot passed until that third program started. It failed at once when the property counted taken slots.
- **The end of a run has its own test.** A wrong rule often breaks the end too, and the library then shrinks to that failure and hides the property that names the rule. The in-memory adapter is enough for it.

## Reach

- **Row check:** read the command names from the production code, by reflection or from its registry, and compare them with the names of the command rows in both directions.
- **Reach check:** count the runs that reach each item of this list, and fail on zero:
  - each row that completes, because the row check alone passes a row that always skips;
  - each outcome of each command, which is each result and each refusal reason, because a `CheckPressure` that never pauses still completes its row;
  - each rare state, where a rule takes its unusual branch, for example "a dead ticket before a live one".
- An outcome that only a broken command leads to gets a plain test, not a place in the list.
- **Aim for a count of 10 or more in one execution of the test.** A lower count makes the check fail by chance: a state that 8 of 100 runs reach is missing from about one in five executions of 20 runs.
- When a count is low, start some runs in a late state. Build that state with the commands, then set the outside world back to normal. Example: a queue test started with 0 to 2 running tasks, some of them paused, and the runs with two paused tasks went from 0 to 13 of 100. Raise the number of runs after that.

## Break points

**Sweep every break point; do not draw one at random.** Break the command at effect 0, then at effect 1, and continue until a run ends with no break. Start from one fixed state per branch of the rule that writes, on the real adapter.

An effect is the lowest unit that can happen alone: a file write, a rename, a signal, a process start. The writes of one database transaction are one effect, its commit. One counter covers the store and the fake host.

| Break | What fails | What to check after it |
| --- | --- | --- |
| Dies | This effect and all later ones. The locks go free. Mark the process that ran the command as dead in the fake host. | Let every live process run its loop once in the unchanged world. Then check every property of a state. |
| Fails once | This effect only, so the cleanup of the command runs | Every property of a state, at once |

After both kinds, check `nothing-parks`. Calm the world only then: a calm world hides a missing repair, because a resume also cures a lost stop signal.

## A found failure

Before you fix it, write the short failing sequence as a plain test that calls the commands by name. The failure that the library saved replays draws, so it goes stale when a row changes.
