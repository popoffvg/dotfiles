# code — deliver

Drive the current version of the work to an open PR with green CI, in one run, with no stop to ask. The current version is the checked-out branch plus its uncommitted changes. `deliver` never merges the PR.

Obeys the shared subcommand rules (`code:ref-subcommand-rules.md`), except **source and git history change**: `deliver` commits, fixes, and pushes.

## Step 0 — the goal

/goal the current branch is pushed, its PR is open, the PR head equals local HEAD, and every required CI check on that head is green

The Stop hook is now armed. Start Step 1. Do not pause to ask what to do: the condition is the directive, and it clears itself once it holds.

Done when the goal line is sent.

## Step 1 — commit the current version

1. On the default branch, create a branch first: `gs branch create <slug>` in a git-spice repo, else `git switch -c <slug>`.
2. Commit every uncommitted change as logical commits (`sub-commit.md`, message by `commit-message`). Leave secret files out and name them in the report.

Done when `git status --porcelain` prints nothing that belongs to the change.

## Step 2 — the review

Run `review:sub-diff.md` against the PR base. Each FAIL finding becomes a fixup commit (`sub-commit.md`) with the finding quoted, then the review runs again. `review:ref-reviewrules.md` owns the budget of five runs. A fifth red run stops the loop: record the open findings for the report and go on to Step 3.

Done when the review is green or its budget is spent.

## Step 3 — the quality gate

Run the repo's `quality-gate` command in the background, on the commit you will push: `mise r quality-gate`, `task quality-gate`, or `make quality-gate`, as the repo `AGENTS.md` names it. Red → fix the cause as a new commit, then run the gate again. In a repo with `.changes/unreleased`, add the changelog `.yaml` entry before the gate.

Done when the gate exits 0 on HEAD.

## Step 4 — push and open the PR

In a separate call after the gate passes: `gs branch submit` in a git-spice repo, else `git push -u` and `gh pr create --fill`. A PR that exists already gets the push only. After the first push, each later fix is a new commit; never force-push a pushed commit.

Done when `gh pr view --json headRefOid` equals `git rev-parse HEAD`.

## Step 5 — watch CI to green

Watch with `gh pr checks --watch` in the background. Red check → read its log (`gh run view --log-failed`), fix the cause as a new commit, then Step 3 and Step 4 again. A merge conflict with the base → `git merge-tree --write-tree <base> HEAD`, then `gs upstack restack` or a merge, then Step 3 again.

Stop the loop only for a blocker that needs the operator: credentials, a login, a force push, or a check that fails the same way three times on unchanged code. Report the blocker; do not work around it.

Done when every required check on the PR head is green.

## Step 6 — report

State, with real output: the PR URL, the commits pushed, the review result and any open findings, the quality-gate result, and the CI result per check. Name each blocker and the operator action it needs.
