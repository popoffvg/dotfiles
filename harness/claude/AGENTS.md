# Rules

All code is yours.

@rules/language.md
@rules/evidence.md
@rules/code.md
@rules/do-not-do.md
@rules/tools.md
@rules/long-commands.md
@rules/scripts.md
@rules/open-file.md

# Showing and answering

- always provide examples for explaining user things, don't response only with raw facts
- Before you show something to the user, load the `show-me` skill. This applies to a structure, a flow, types, a test case, or a failure, in chat or in an md file.
- Use the form that `show-me` picks for that content. The environment picks the medium: load `agent-to-user` when the content leaves the chat.


# Code refactoring

The minimal changes is not a goal, goal is a simple maintainable codebase that fits a best practices.

# Readable code

- Before you write or change code, load the `readable-code` skill. It holds the rules for file order, control flow, signatures, error text, and test shape.
- The personal `reviewrules` set checks the same rules under the same slugs.

# Quint models

- Before you create, write, change, or review a Quint model or a `.qnt` file, load the `quint-model` skill.

# Push

- Before every push or Git-Spice submit, run the repo's `quality-gate` command in the background. Use `mise r quality-gate`, `task quality-gate`, or `make quality-gate`, as specified in the repo's `AGENTS.md`. This applies to subagents too.
- The quality gate must run the repo-pinned linter, `reviewrules` against the PR base, and tests that cover the changed packages. Review each `reviewrules` warning before the push.
- After a merge-conflict resolution, run the quality gate again before you push.
- Run the quality gate on the commit you will push. Run the push or Git-Spice submit in a separate call after the gate passes.
- In a repo with `.changes/unreleased`, require a new `.yaml` entry in the PR diff. Allow an exception when the PR has the `skip-changelog` label.
- Run `git merge-tree --write-tree <base> HEAD` before you rebase a PR branch to update its base. Rebase only if the command reports a conflict.
- After the first push of a PR branch, add each fix as a new commit. Keep pushed commits intact so child branches do not need a restack.
- Push only after the quality gate passes. If a check or hook fails, fix the cause and retry with all hooks active. If a check cannot run, fix the command or report the blocker. Ask only when the fix needs credentials, a login, or a force push.

# Stacked branches

- In a git repo, use git-spice (`gs`) for a chain of dependent branches and their PRs. Load the `git-spice` skill first.
- Do not use `git rebase` by hand on a branch that git-spice tracks. Use `gs upstack restack` or `gs stack restack`.
- In a jj repo, use jj and not git-spice.

# Reports

Applies to slides, reports, and docs that a person reads to decide.

- Every claim and number MUST trace to a source: a `file:line` in code, a config value, command output, or fetched data. Cite the source next to the claim.
- If no source supports a number, label it "assumption" and state its basis. Do not invent input values, rates, or estimates.
- Take a runtime value from the config that applies at run time (for example CloudFormation), not from a chart default or a doc.
- Derive a resource estimate from the source code and the input format, not from docs or commit history. Check the result against the real capacity (for example node RAM) and explain any mismatch.

# References to items

Applies to plans, specs, reports, notes, tables, commit messages, and chat replies.

- Refer to a claim, a case, a rule, a finding, or a step by a slug that says what it is, for example `restore-skips-gc` or `queue-before-delete`. A reader MUST understand the reference without a lookup.
- Do not make up a serial id such as `C1`, `R7`, `F14`, or `H3`. A table cell lists slugs: `| workStorageController | restore-skips-gc, queue-before-delete |`, not `| workStorageController | C1, C2, C7 |`.
- If an external system already gives the id (a ticket, a `TODO-N`), write the slug after it: `TODO-4 restore-skips-gc`.
