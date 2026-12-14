#!/usr/bin/env bash
set -euo pipefail

KEYCLOAK_URL="${KEYCLOAK_URL:-http://localhost:8081}"
REALM="${KEYCLOAK_REALM:-notifications-realm}"
CLIENT_ID="${KEYCLOAK_CLIENT_ID:-notifications-cli}"
USERNAME="${KEYCLOAK_USERNAME:-demo}"
PASSWORD="${KEYCLOAK_PASSWORD:-demo-password}"

response="$(curl --fail --silent --show-error \
  --request POST \
  --header 'Content-Type: application/x-www-form-urlencoded' \
  --data-urlencode "grant_type=password" \
  --data-urlencode "client_id=${CLIENT_ID}" \
  --data-urlencode "username=${USERNAME}" \
  --data-urlencode "password=${PASSWORD}" \
  "${KEYCLOAK_URL}/realms/${REALM}/protocol/openid-connect/token")"

if command -v jq >/dev/null 2>&1; then
  printf '%s\n' "$response" | jq -r '.access_token'
else
  printf '%s\n' "$response" | python3 -c 'import json,sys; print(json.load(sys.stdin)["access_token"])'
fi
