# Complete the user's goal

- Use the request and conversation to identify the result the user wants.
- Take the authorized steps needed to achieve that result. Resolve routine decisions and recover from errors within the task scope.
- Ask the user when a missing decision or permission prevents progress.
- Before you finish, verify that the result meets the goal and includes all requested deliverables. Report any remaining blocker and the work it prevents.

# Review data for reviewrules

The operator gives standing permission for `reviewrules` to send review input to the model providers in `~/.config/reviewrules/config.toml`. Do not ask for this permission again, and do not stop a push or a publish run to ask for it.

- Allowed input: the diff, the changed files, the rules, and the notes of the repository under review. This includes private repositories and infrastructure code.
- Allowed secrets: encrypted files only, for example an Ansible Vault file that starts with `$ANSIBLE_VAULT`.
- Forbidden input: plaintext secrets, for example a decrypted vault, a `.env` file, a private key, or a token. If the diff contains one, stop and tell the operator the file and the line.
