# Notes history — jj

The notes dir (`<notes-dir>`, e.g. `.notes/`) is its **own standalone jj repo**, git-ignored in the parent project. Spec, TODO, and ADR history lives in jj.

## Where the notes live — the home-dir store

**The real notes sit in `~/.notes/<store name>/`; the project holds only a symlink named `.notes`.** The store is the standalone jj repo, so the notes survive a repo delete, a re-clone, or a worktree teardown, and every store sits in one place to back up or push. `bin/notes-store.sh` is the library that owns this layout; every hook and command below sources it.

**The store name comes from the target path, so no registry file has to be kept in step.** The path under `$HOME` becomes the name with `/` turned into `-`. A branch store appends `@` and the branch name verbatim, which needs no escaping because a nested path is a valid directory.

```
~/git/workspace-foo                  ->  ~/.notes/git-workspace-foo
~/Documents/git/dotfiles             ->  ~/.notes/Documents-git-dotfiles
  ... on branch feat/parser          ->  ~/.notes/Documents-git-dotfiles@feat/parser
```

**A worktree shares the stores of the repo it came from.** The symlink sits at the worktree root, where the work happens, but the store name comes from the main repo — so a worktree on `feat/parser` reads the same notes as the main checkout on `feat/parser`.

## Workspaces — one per writer

**Every writer of a store works in its own jj workspace, so two writers never share one working copy.** One working copy mixes the edits of parallel writers into one commit with no owner, and a rebase of one writer can overwrite the files of another.

| Writer | Workspace | Dir | Who creates it | Who lands it |
|---|---|---|---|---|
| The main checkout | `default` | the store dir | `note-declare.sh` | the Stop hook |
| A linked git worktree | `wt-<worktree dir name>` | `~/.notes/.workspaces/<store>/wt-<name>` | `notes-locate.sh` on the first prompt in the worktree | the Stop hook |
| A subagent that writes notes | `<agent>-<id>`, for example `implementer-S1-3` | `~/.notes/.workspaces/<store>/<agent>-<id>` | the caller: `notes-workspace.sh add` | the caller: `notes-workspace.sh land` |

**The jj bookmark `notes` is the trunk.** A workspace lands when it moves `notes` to its last commit. A workspace syncs when it rebases its own unlanded commits and `@` onto `notes`. A workspace never rebases the `@` of another workspace, because that `@` can hold edits that jj did not snapshot yet.

- **Sync** runs on every prompt (`notes-locate.sh`) and after each `land`, so the session reads what agents and other worktrees landed.
- **Land** refuses a conflicted commit and exits 2. The trunk never carries a conflict. Resolve the conflict in that workspace, commit, and land again.
- **A worktree** gets its own `.notes` symlink to its workspace. The walk up from the worktree finds that symlink first.
- **Commit messages** follow § Message convention in every workspace.

```
notes-workspace.sh add <name> [<notes-dir>]        print the workspace dir; create it on the trunk tip
notes-workspace.sh land <ws-dir> [-m <message>]    commit what is left, land, forget, remove the dir
notes-workspace.sh commit <ws-dir> [-m <message>]  commit and land; keep the workspace
notes-workspace.sh sync [<notes-dir>]              rebase the workspace @ onto the trunk tip
notes-workspace.sh list [<notes-dir>]              every workspace, with its unlanded commits
notes-workspace.sh prune [<notes-dir>]             drop clean workspaces untouched for 24 hours
```

Two sessions in the same checkout share one directory on disk, so they share the `default` workspace. Give a parallel session a git worktree to give it its own workspace.

## Declaring a note — `bin/note-declare.sh`

```
note-declare.sh [<path>]            folder or repo notes (default: cwd)
note-declare.sh --branch [<path>]   notes for the branch checked out there
note-declare.sh --list              every store under the store root
```

**A path inside a git work tree declares repo notes; any other path declares folder notes.** Folder notes are the case of one note over several repos side by side: the symlink sits in the parent folder, above the repos, and each repo finds it by walking up. Repo notes get the `.notes` ignore line as well.

**A branch has its own notes only when the human declares them, and the store's existence is that declaration.** There is no flag and no state file: an undeclared branch keeps using the repo store, so a throwaway branch leaves nothing behind. Branch notes are **isolated** — a separate jj repo with its own history, not a fork of the repo notes.

**Declaring over an existing real `.notes/` directory moves it into the store, history and all.** The move runs before `jj git init`, so a `.notes` that was already a jj repo carries its `.jj` along.

## Following the branch — automatic (UserPromptSubmit hook)

`bin/notes-locate.sh` reconciles the symlink on every prompt, before it reports where the notes are: it points `.notes` at the branch store when one was declared, and at the repo store otherwise. Running on every prompt means switching branch in the middle of a session lands on the right notes. It rewrites **only** a symlink that points into the store root — a real `.notes` directory is the human's and is never touched.

## Setup — automatic (SessionStart hook)

`bin/notes-jj-init.sh` runs on session start: if `<notes-dir>` exists without `.jj`, it runs `jj git init <notes-dir>` (standalone, not colocated) and adds `.notes` to the parent's `.gitignore.local` (wiring `core.excludesFile` if unset). No manual init in any phase. This is the safety net for a `.notes` made by hand; `note-declare.sh` is the way in.

**The ignore line carries no trailing slash.** Git treats a symlink as a file, and a trailing slash matches directories only, so `.notes/` leaves the symlink untracked and dirty in `git status`.

## Recording — commit at each phase boundary (Stop hook)

**Commit `<notes-dir>` yourself with `jj commit -m "<msg>"` whenever a step changes it.** A TODO, an ADR, `spec.md`, `GLOSSARY.md` — every edit ends in a commit before the turn ends.

`bin/notes-jj-commit.sh` is the plugin's **Stop** hook, active in every session. It never blocks the stop. When the session's own workspace has uncommitted changes at the end of a turn, it commits them under a message that lists the changed basenames, then lands the workspace. It does not touch agent workspaces. Commit with a why-message before the turn ends to keep the intent.

## Message convention — say *why*, not what

The message states the **phase + the main ideas of the change** — the reasoning, not a file list. jj already records which files changed; the message adds the intent.

```
<phase>: <main ideas>
```

- `writing spec: single-flight token refresh, drop concurrent-queue option`
- `review: fold status field into notes, decline worklog fallback`
- `revise TODO-S1-3: split handler, error-wrap at boundary`

**A `revise` message starts with the word `revise`, because the next revision searches for that prefix.** `notes-revision-diff.sh` (§ History) finds the before-state by it; a message that opens any other way hides the previous revision from the tool that needs it.

Each phase reference gives its own message shape (`arch:sub-new.md`, `arch:sub-revise.md`, `impl:sub-fix.md`, …) — all follow this: lead with the phase, then the ideas.

The fallback commit can't know intent, so it falls back to the changed basenames. Commit at each phase boundary with a why-message so the hook rarely fires.

## History — `jj log`

`jj -R <notes-dir> log` prints one entry per change, with its description, timestamp, and diff.

**What changed since the last revision — `bin/notes-revision-diff.sh`.** The commit a `revise` run leaves is the before-state of the corpus, so diffing it against the working copy names the stale artifacts without opening one. It locates that commit by the `revise` prefix § Message convention requires. Invocation, flags, and exits: `wm:TOOLS.md` § Ask why it is this way.

## Requires jj

jj is required (installed via the dotfiles Ansible playbook). If `jj` is absent the hooks no-op silently — history is simply not captured until jj is installed.
