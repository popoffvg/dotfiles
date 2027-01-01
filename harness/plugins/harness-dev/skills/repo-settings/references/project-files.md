# The project files

Each file answers one question. A fact lives in one file, and the others link to it.

| File | Answers | Source |
|---|---|---|
| `GOAL.md` | Why does this exist, when does it work, what is out of scope? | The user's own words. They approve it. |
| `ARCHITECTURE.md` | Where does code belong, and which rules must stay true? | The code. Mark a planned part as planned. |
| `DESIGN.md` | How does it look and behave? | An approved design. Only for a repo with an interface. The user approves it. |
| `GLOSSARY.md` | Which word do we use for each thing? | The code and the interface. |
| `TEST_STRATEGY.md` | How does an agent know that its work works? | The checks that ran in this repo. |

## ARCHITECTURE.md

Keep what rarely changes: a system diagram, a map of the code, one short section per module, the invariants, the main flows, deployment, and decisions with their cost. Name files and functions instead of linking to lines.

## TEST_STRATEGY.md

1. **What to check for each kind of change**, as a table: data rule, migration, route, screen, release, documents only.
2. **The levels**: where the tests are, what is real in each, and the command.
3. **While you work**: the affected test after each edit, the whole gate once at the end.
4. **Look at it**: open the changed screen when it is empty, full, loading and failing, on a phone and with the keyboard.
5. **After the release**: try the change in the running system, then hand it to the user with what to open and what they should see. The user confirms that it works.
6. **What to report**: what was seen, and what could not be checked.
7. **What no test covers yet.**

Forbid skipping, weakening or deleting a test to get a green check.

## Keep the files true

Put a table in `AGENTS.md`: *if you change this* → *update that file*, in the same change. Add one row for each file above, the README and the deploy skill. `GOAL.md` changes only after the user says yes.

Two hooks use the same table, as patterns from changed paths to files. Keep the patterns in one script with a test:

- **`Stop`** returns `{"decision": "block", "reason": "..."}` and names the files that may be outdated. It asks once for each set of files: respect `stop_hook_active`, and remember what was asked inside the Git directory, not in the work tree.
- **`SessionEnd`** writes what is left to stderr and exits with 2. It can only inform the user; Claude is gone by then.

`scripts/outdated-docs.ts` in `popoffvg/lighthouse` is a worked example.
