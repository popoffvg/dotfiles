---
name: repo-settings
description: Set up a new or existing repository for agents — quality gate, linters, CI and release, the project files (README, GOAL, ARCHITECTURE, DESIGN, GLOSSARY, TEST_STRATEGY), AGENTS.md, per-repo deploy and adr skills, hooks that keep the files true, and .claude/settings.json. Use for "set up this repo", "set up a new repo", "add linters and CI", "add repo settings", "bootstrap README and AGENTS.md", "add a deploy skill to this repo", "set up ADRs here".
disable-model-invocation: true
---

# repo-settings — set a repo up for agents

Set up these artifacts in the target repo:

| Artifact | Holds |
|---|---|
| `README.md` | What the repo is, how to run it, where to look next — for a human. |
| `GOAL.md`, `ARCHITECTURE.md`, `DESIGN.md`, `GLOSSARY.md` | Why it exists, where code belongs, how it looks, and its words. |
| `TEST_STRATEGY.md` | How an agent checks its own work, and what it reports. |
| Repo task configuration | The `quality-gate` task. |
| CI and release workflows | The same checks on each pull request, and one way to release. |
| Two documentation hooks | `Stop` asks Claude about outdated files. `SessionEnd` tells the user what is left. |
| `.claude/skills/deploy/SKILL.md` | The deploy procedure for this repo. |
| `.claude/skills/adr/SKILL.md` | When and how to record a decision in `docs/adr/`, and how a superseded one moves to `docs/!archived/adr/`. |
| `.claude/hooks/adr-session-end.sh` | `SessionEnd` hook that asks for an ADR when a session decided something and recorded nothing. |
| `AGENTS.md` | The maintenance contract — when Claude fires deploy, when Claude writes an ADR. |
| `.claude/settings.json` | Repo-scoped permissions, and the registration of the ADR reminder hook. |

Run the steps in order. Each artifact depends on facts the earlier steps collect. A rule or command goes into a file only after you ran it in this repo.

## 1. Survey the repo

Collect the facts the artifacts need. Read, do not guess.

| Fact | Where to look |
|---|---|
| Purpose, one sentence | existing `README.md`, package manifest `description`, repo name |
| Language, runtime, versions | `go.mod`, `package.json`, `pyproject.toml`, `.tool-versions`, `mise.toml` |
| Build / test / lint commands and quality gate | `Makefile`, `Taskfile.yml`, `mise.toml`, `.mise.toml`, package scripts, CI workflow steps |
| Deploy target and mechanism | `.github/workflows/`, `Dockerfile`, `helm/`, `k8s/`, `terraform/`, `fly.toml`, release scripts |
| Environments and their order | CI workflow `environment:` keys, branch protection, deploy script arguments |
| Existing Claude configuration | `AGENTS.md`, `.claude/` |
| The user's own way of doing it | their newest repo in the same language: its checks, CI, runners, release and design skills |

**Completion criterion**: every row answered from a named file, or marked `unknown` for the user.

## 2. Confirm the gaps

For a new repo, first list the tasks with a "done when" each, and let the user approve the list and the defaults you chose: name, visibility, host, release trigger, version control.

Ask the user one batched question set covering only the rows marked `unknown` and the facts no file can state: rollback procedure, approval gates, who is on call, secrets source. Name a secret and let the user create it; its value never reaches you.

**Completion criterion**: no `unknown` row remains.

## 3. Set up the quality gate

Keep the repo's existing `quality-gate` in Mise, Task, or Make. If none exists, use a Taskfile when Go is the repo's primary language. Use the Mise configuration for other repos.

Use the commands from the survey to implement the checks in the shared Push rules. Use the repo's PR base convention or accept the base as an input.

Run the command in the background. Inspect the task to confirm that each check's failure makes the gate fail.

**Completion criterion**: the quality gate runs all required checks and reports a failure if any check fails.

## 4. Set up the checks, CI and release

Follow `references/checks-and-ci.md`.

**Completion criterion**: CI ran the same gate on a real pull request, and the first release was published and is running. A workflow that never ran counts as open, and you say so.

## 5. Write README.md

Follow `references/readme.md`.

**Completion criterion**: `README.md` has every required section, and every command in it was read from a real file in step 1.

## 6. Write the project files

Follow `references/project-files.md`. It also covers the two documentation hooks.

**Completion criterion**: each file exists, the user approved `GOAL.md` and `DESIGN.md`, and each hook was run once by hand with a change that must trigger it.

## 7. Write the deploy skill

Follow `references/deploy-skill.md`.

**Completion criterion**: `.claude/skills/deploy/SKILL.md` exists, names each environment in promotion order, and states the rollback command.

## 8. Write the adr skill

Follow `references/adr-skill.md`.

**Completion criterion**: `.claude/skills/adr/SKILL.md` exists and carries the full ADR format inline — metadata keys, template, numbering across `docs/adr/` and `docs/!archived/adr/`, and the archiving rule. The target repo reads nothing from outside itself.

## 9. Install the ADR reminder hook

Copy `~/.claude/scripts/adr-session-end-hook.sh` to `.claude/hooks/adr-session-end.sh` and `chmod +x` it. It runs on `SessionEnd`, greps the session transcript for decision-shaped language, and writes to stderr — `SessionEnd` cannot block, its stdout reaches nobody, and its stderr is shown only with exit code 2.

**The reminder is off by default.** Ask the user whether to turn it on for this repo, and create `.claude/adr-reminder.on` only if they say yes. Report both switches either way: the marker file turns it on for the repo, `ADR_REMINDER=on` for one run.

If the script is absent, say so and skip this step rather than writing a second copy of the logic inline.

**Completion criterion**: `.claude/hooks/adr-session-end.sh` is executable, and feeding it `{"cwd":"<repo>","transcript_path":"<a transcript naming a decision>"}` prints nothing until `.claude/adr-reminder.on` exists, then prints the reminder on stderr and exits with 2.

## 10. Write .claude/settings.json

Grant the repo's own commands. Take the command list from step 1 — build, test, lint, and the read-only half of deploy (status, diff, plan). Leave the applying half of deploy unpermitted, so it prompts.

Register the reminder hook in the same file:

```json
{
  "hooks": {
    "SessionEnd": [
      { "hooks": [ { "type": "command", "command": "$CLAUDE_PROJECT_DIR/.claude/hooks/adr-session-end.sh", "timeout": 10 } ] }
    ]
  }
}
```

Consult the `update-config` skill for the settings.json schema and permission syntax.

**Completion criterion**: `.claude/settings.json` parses as JSON, each permission entry traces to a command found in step 1, and the `SessionEnd` entry points at the hook written in step 9.

## 11. Write AGENTS.md

Follow `references/agents-md.md`. This is the maintenance contract, not a repeat of the README.

Record the exact `quality-gate` command and how to select the PR base.

**Completion criterion**: `AGENTS.md` gives a working gate command and its base convention. It states both skill triggers and when to update each skill.

## Revising an existing repo

An artifact that already exists gets **revised in place** — edit the sections that are wrong or missing, keep the rest. Report which sections changed. Overwriting a hand-written README or AGENTS.md loses knowledge no file states.
