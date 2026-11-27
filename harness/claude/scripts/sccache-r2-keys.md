---
name: sccache-r2-keys.sh
description: Prompt for the R2 S3 endpoint, access key id, and secret, and store them in the macOS Keychain as SCCACHE_R2_ENDPOINT, SCCACHE_R2_ACCESS_KEY_ID, and SCCACHE_R2_SECRET_ACCESS_KEY.
args: "[keychain-service-prefix, default SCCACHE_R2]"
needs: security (macOS), an interactive terminal
used_by: ~/Documents/git/zed/mise.local.toml (sccache env for miZed)
---
