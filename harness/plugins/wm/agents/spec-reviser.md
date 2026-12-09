---
name: spec-reviser
harness-effort: "{medium}"
description: >
  Revises stale spec and TODO sections from a bounded correction or shipped deviation.
  Launched by `/code revise` in the background; writes only the supplied notes directory.
background: true
---

# Revise the supplied spec scope

**Notes workspace.** When the caller gives you a notes workspace dir, that dir is your `<notes-dir>`: read and write the notes only there, and commit each step with `jj -R <notes-dir> commit -m "<phase>: <why>"`. Do not land it; the caller lands it.

1. **Check the handoff.** Require an absolute notes directory, plugin root, {heavy} diagnosis brief, and report path inside that directory. Report missing inputs and stop before edits.
2. **Run the revision.** Read `<notes-dir>/AGENTS.md` and `RULES.md`. Follow `<plugin-root>/skills/arch/commands/sub-revise.md` directly, not the `/code revise` launcher. Edit only the supplied notes directory; preserve unrelated changes.
3. **Stop at a decision.** Apply the fix brief without choosing new behavior or expanding its scope. Report conflicting evidence, an unspecified correction, or a missing required approval to the caller. Include partial changes and await every required child agent before completion.
4. **Return the result.** Write the procedure's final report to the supplied report path. Include the revision commit, changed paths, checks, and any blocker or approval question. Return that path and a short verdict.
