# Checks, CI and release

Start from the user's newest repo in the same language, and copy its tools and versions. Ask before you add a tool they don't use.

## Checks

| Check | Note |
|---|---|
| Format, lint, types | Warnings fail. Exact versions. |
| Borders between modules | A short script that reads imports, with a test. It enforces what `ARCHITECTURE.md` says. |
| Tests | Against the real database, not a mock. |
| Browser test | For a repo with an interface: the built app, two or three whole flows. |
| Chart and workflows | Render and validate the chart. `zizmor` for GitHub workflows. |
| ReviewRules | Rules that no other tool can check: transactions, sign-in, safe migrations. |

Exclude copied files, such as skills from other projects, from format, lint and ReviewRules. Also exclude the `.claude/skills` links, because linters follow them. ReviewRules reads its settings from the base branch and refuses a diff over `max_diff_bytes`, so merge the exclusion before the pull request that adds the files.

## A new repository

- The GitHub API can refuse to create a repository from a cloud session. Then create it in the user's browser, private and empty.
- A private repository needs runners. Add its slots in `openclaw-infra`, and give the runner's GitHub App access to the repository. GitHub asks the user to confirm their identity for that.
- Jobs wait in line without an error until both are done.

## Workflows

- Run unmerged code only on the runner meant for it, with read access and no secrets. Release only from `main`, on its own runner.
- Call the same task as the local gate, so that both give the same answer.
- Pin actions to a commit, set `permissions: {}` at the top, and let Dependabot update them after a few days.
- `pull_request_target` reads the proposed files as data and never runs them.

## Release

One trigger, usually a merge to `main`. Publish the image by digest, then the chart that names this digest. Without Docker on the runner, `crane` can put the files on the base image. Write the rollback into the deploy skill, and keep migrations working with the version before.

## Repos with an interface

Copy the design skills of the user's newest app: a UX spec before new design, a design review in a browser, and the review principles. Rewrite the parts that name the other product.
