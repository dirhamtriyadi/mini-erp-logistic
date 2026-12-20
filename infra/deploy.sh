#!/usr/bin/env bash
set -Eeuo pipefail
cd /opt/mini-erp
exec 9>.deploy.lock
flock -n 9 || { echo "Another deployment is running" >&2; exit 1; }
# Images must be supplied by CI as immutable commit tags.
: "${API_IMAGE:?}" "${WEB_IMAGE:?}"
case "$API_IMAGE$WEB_IMAGE" in *[!a-zA-Z0-9./:_-]*) echo "Invalid image reference" >&2; exit 1;; esac
compose=(docker compose --env-file .env -f compose.production.yaml)
# Deployment mode is server-owned; CI uploads both configurations without choosing it.
# Keep DEPLOY_PROXY unquoted in .env: caddy (default) or nginx.
proxy_mode=$(sed -n 's/^DEPLOY_PROXY=//p' .env | tail -1 | tr -d '\r')
case "$proxy_mode" in
 ""|caddy) ;;
 nginx) compose+=(-f compose.nginx.yaml) ;;
 *) echo "DEPLOY_PROXY must be caddy or nginx" >&2; exit 1 ;;
esac
"${compose[@]}" config --quiet
previous_api=$(sed -n 's/^API_IMAGE=//p' .env | tail -1)
previous_web=$(sed -n 's/^WEB_IMAGE=//p' .env | tail -1)
export API_IMAGE WEB_IMAGE
"${compose[@]}" pull api web migrate
"${compose[@]}" up -d --wait db
mkdir -p backups
chmod 700 backups
backup="backups/pre-deploy-$(date -u +%Y%m%dT%H%M%SZ).dump"
"${compose[@]}" exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > "$backup"
chmod 600 "$backup"
"${compose[@]}" run --rm migrate
if "${compose[@]}" up -d --wait --wait-timeout 180 api web caddy; then
 # Preserve secrets and persist the successfully deployed release.
 temp=$(mktemp .env.XXXXXX)
 sed '/^API_IMAGE=/d; /^WEB_IMAGE=/d' .env > "$temp"
 printf '\nAPI_IMAGE=%s\nWEB_IMAGE=%s\n' "$API_IMAGE" "$WEB_IMAGE" >> "$temp"
 chmod 600 "$temp"
 mv "$temp" .env
 echo "Deployment healthy"
else
 echo "Health check failed; restoring previous application images (database unchanged)" >&2
 if [[ -n "$previous_api" && -n "$previous_web" ]]; then
  export API_IMAGE="$previous_api" WEB_IMAGE="$previous_web"
  "${compose[@]}" up -d --wait --wait-timeout 180 api web caddy
 fi
 exit 1
fi
