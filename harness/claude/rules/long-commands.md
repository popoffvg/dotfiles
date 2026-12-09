# Long commands

**Run every test, build, lint, install, or dev-server command in the background** (`Bash` with
`run_in_background: true`), never in the foreground. A foreground run hides its output until it
exits; a background run streams into a task the user can open and watch.

**Put a CPU-heavy test or build through the `bg` queue:** `background -w -q -- go test ./...` in that
background Bash call. `-q` starts the run only when the CPU has room, so parallel runs do not
compete for the same cores. `-w` streams the log and exits with the run's exit code. Dev servers
and short commands run directly. Write `background`, not `bg`: in the Bash tool, `bg` is the
shell builtin and runs nothing. The task runs at nice 10; set `BG_THROTTLE=off` only when the user
asks for a fast run.
