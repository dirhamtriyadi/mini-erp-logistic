#!/usr/bin/env bash
# Validate configuration without printing secret values or opening a connection.
set -Eeuo pipefail
for mapping in DEPLOY_HOST:DEPLOY_SERVER DEPLOY_USER:DEPLOY_USER_NAME DEPLOY_SSH_KEY:SSH_KEY DEPLOY_KNOWN_HOSTS:KNOWN_HOSTS; do
  variable="${mapping#*:}"
  if [[ -z "${!variable:-}" || "${!variable}" =~ ^[[:space:]]*$ ]]; then
    echo "::error::Secret ${mapping%%:*} kosong atau tidak tersedia. Isi di GitHub Settings > Environments > production > Environment secrets (bukan Variables)." >&2
    exit 1
  fi
done
if [[ ! "$DEPLOY_SERVER" =~ ^[a-zA-Z0-9][a-zA-Z0-9.-]*$ ]]; then
  echo "::error::DEPLOY_HOST harus hostname atau IPv4 saja, tanpa user@, protokol, port, atau spasi." >&2
  exit 1
fi
if [[ ! "$DEPLOY_USER_NAME" =~ ^[a-zA-Z_][a-zA-Z0-9_-]*[$]?$ ]]; then
  echo "::error::DEPLOY_USER harus username SSH saja, misalnya root, tanpa @host atau spasi." >&2
  exit 1
fi
if [[ ! "${DEPLOY_SSH_PORT:-}" =~ ^[1-9][0-9]{0,4}$ ]] || (( DEPLOY_SSH_PORT > 65535 )); then
  echo "::error::Variable DEPLOY_PORT harus angka 1-65535, misalnya 1122." >&2
  exit 1
fi
