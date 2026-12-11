---
name: no-comments
description: Delete the comments of a diff that the keep list does not protect, fix the code that a deleted comment excused, and offer a type, test, or lint for each constraint comment.
disable-model-invocation: true
argument-hint: "[<files or diff range>]"
---

# no-comments

`/no-comments → comment-sicko agent → check its report → fix the flagged code → encode the constraints`

The `comment-sicko` agent owns the keep list and the deletion rules. Do not restate them here or in the agent prompt.

## Scope

Use the files or the diff that the caller names. Otherwise use the diff against the base branch, default `main`, with the working tree.

## Steps

1. **Start the agent.** Call `Agent` with `subagent_type: comment-sicko` and the scope. Done when it returns its report.
2. **Check the report and the diff.** Reject each of these:
   - an edit to application code;
   - an edit outside the scope;
   - the deletion of a comment that a keep-list line protects;
   - a `MUST KILL` reason that is false;
   - a flag on code that is correct and intended.

   Do not restore a comment that explains a surprise in our own code: its `MUST KILL` flag stays open. Restore a deletion only when you can name its keep-list line and show the proof in the scope. Before you accept a kill or a keep on a thin `IMPORTANT` or `do not remove` comment, trace its symbol: callers, `git log -L`, and the commit message. If a kill stays unclear, do not restore the comment. If a keep is false or stays unclear, delete the comment. Also look for lint and type suppressions in the scope that the agent missed. A suppression of a correctness or safety rule is a `MUST KILL`.

   When you reject the report, revert its edits and start the agent again with the reason. If you reject the second report, stop: report the scope as open, and fail `/no-comments`.
3. **Fix the simple flags.** Delete the dead path, drop the parameter, or call the real API.
4. **Shape the other flags.** When a flag needs a new shape, load `good-design` once for all accepted flags and the code around them. Stop at the design.
5. **Fix the root cause.** Make the smallest fix in the scope that removes the cause, and delete each workaround that a flag names. When the cause is outside the scope, make the in-scope fix and report the rest as open. Do not widen the scope, and do not add a guard that hides a symptom.
6. **Encode the constraints.** A constraint comment says `do not remove`, `do not change wording`, or `talk to X before changing`. Keep a comment about a thing we cannot change. For the others, offer the cheapest in-scope type, runtime check, test, or CI lint, and ask the operator. In an unattended run, encode only what the caller approved in advance. With approval, add the check, then delete the comment. Without approval, delete the comment, report the constraint as not enforced, and describe the out-of-scope work.

## Report

- The deletion count, and the comments you restored with their keep-list line.
- The agent reruns, and the reason for each.
- The `good-design` result, and the fixes you made.
- The encoding offers, the encodings you added, and the constraints that stay not enforced.
- The other open work.
