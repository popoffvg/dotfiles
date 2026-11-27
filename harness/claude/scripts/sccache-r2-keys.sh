#!/usr/bin/env bash
set -euo pipefail

service_prefix="${1:-SCCACHE_R2}"

store() {
  local name="$1" value="$2"
  security add-generic-password -U -a "$USER" -s "${service_prefix}_${name}" -w "$value"
  echo "stored ${service_prefix}_${name}"
}

read -r -p "S3 endpoint (https://<account-id>.r2.cloudflarestorage.com): " endpoint
read -r -p "Access Key ID: " key_id
read -r -s -p "Secret Access Key (hidden): " secret
echo

[[ "$endpoint" == https://*.r2.cloudflarestorage.com ]] || { echo "sccache-r2-keys: endpoint must match https://<account-id>.r2.cloudflarestorage.com" >&2; exit 1; }
[[ -n "$key_id" && -n "$secret" ]] || { echo "sccache-r2-keys: access key id and secret must not be empty" >&2; exit 1; }

store ENDPOINT "$endpoint"
store ACCESS_KEY_ID "$key_id"
store SECRET_ACCESS_KEY "$secret"
