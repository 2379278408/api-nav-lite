#!/usr/bin/env bash
set -euo pipefail

base_url="${1:-http://127.0.0.1:8000}"
cookie_jar="/tmp/api-nav-runtime-cookies.txt"
timestamp="$(date +%s)"
secure_forward_headers=(-H 'X-Forwarded-Proto: https' -H 'Forwarded: proto=https')
auth_token=""

expect_status() {
  local actual="$1"
  local expected="$2"
  local context="$3"
  if [[ "$actual" != "$expected" ]]; then
    printf 'Unexpected status %s for %s, want %s\n' "$actual" "$context" "$expected" >&2
    exit 1
  fi
}

expect_any_status() {
  local actual="$1"
  local context="$2"
  shift 2
  for expected in "$@"; do
    if [[ "$actual" == "$expected" ]]; then
      return 0
    fi
  done
  printf 'Unexpected status %s for %s, want one of [%s]\n' "$actual" "$context" "$*" >&2
  exit 1
}

json_get() {
  local file_path="$1"
  local expression="$2"
  python3 - "$file_path" "$expression" <<'PY'
import json
import sys

file_path = sys.argv[1]
expression = sys.argv[2]

with open(file_path, 'r', encoding='utf-8') as f:
    data = json.load(f)

current = data
for part in expression.split('.'):
    if part.isdigit():
        current = current[int(part)]
    else:
        current = current[part]

if isinstance(current, bool):
    print('true' if current else 'false')
elif current is None:
    print('')
else:
    print(current)
PY
}

auth_request() {
  local output="$1"
  shift
  curl -sS -o "$output" -w '%{http_code}' --max-time 10 -H "Token: ${auth_token}" "$@"
}

login_with_retry() {
  local output="$1"
  local username="$2"
  local password="$3"
  local attempt
  local status

  for attempt in 1 2 3; do
    status="$(curl -sS -c "$cookie_jar" -o "$output" -w '%{http_code}' --max-time 10 -X POST -H 'Content-Type: application/x-www-form-urlencoded' "${secure_forward_headers[@]}" --data "username=${username}&password=${password}" "${base_url}/api/login")"
    if [[ "$status" != "429" ]]; then
      printf '%s' "$status"
      return 0
    fi
    sleep 1
  done

  printf '%s' "$status"
}

site_config_status="$(curl -sS -o /tmp/api-nav-site-config.json -w '%{http_code}' --max-time 10 "${base_url}/api/site-config")"
expect_status "$site_config_status" "200" "/api/site-config"

swagger_status="$(curl -sS -o /tmp/api-nav-swagger.json -w '%{http_code}' --max-time 10 "${base_url}/swagger/doc.json")"
expect_status "$swagger_status" "200" "/swagger/doc.json"
if ! grep -F '"/api/admin/category"' /tmp/api-nav-swagger.json >/dev/null; then
  printf 'Swagger document does not contain expected /api paths\n' >&2
  exit 1
fi

admin_unauth_status="$(curl -sS -o /tmp/api-nav-admin-info-unauth.json -w '%{http_code}' --max-time 10 "${base_url}/api/admin/info")"
expect_status "$admin_unauth_status" "401" "unauthenticated /api/admin/info"

invalid_login_status="$(curl -sS -o /tmp/api-nav-login-invalid.json -w '%{http_code}' --max-time 10 -X POST -H 'Content-Type: application/x-www-form-urlencoded' "${secure_forward_headers[@]}" --data 'username=admin&password=wrong-password' "${base_url}/api/login")"
expect_any_status "$invalid_login_status" "invalid login" "401" "429"

valid_login_status="$(login_with_retry /tmp/api-nav-login-valid.json admin admin)"
if [[ "$valid_login_status" == "429" ]]; then
  printf 'Valid login is rate-limited; wait for the login rate-limit window to reset and retry.\n' >&2
  exit 1
fi
expect_status "$valid_login_status" "200" "valid login"
auth_token="$(json_get /tmp/api-nav-login-valid.json token)"

admin_auth_status="$(auth_request /tmp/api-nav-admin-info-auth.json "${base_url}/api/admin/info")"
expect_status "$admin_auth_status" "200" "authenticated /api/admin/info"

submission_status="$(curl -sS -o /tmp/api-nav-public-submission.json -w '%{http_code}' --max-time 10 -X POST -H 'Content-Type: application/json' --data "{\"url\":\"https://runtime-check-${timestamp}.example.com\",\"title\":\"runtime-check\",\"description\":\"runtime verification\"}" "${base_url}/api/submissions")"
expect_any_status "$submission_status" "public submission" "200" "403"

rating_status="$(curl -sS -o /tmp/api-nav-public-rating.json -w '%{http_code}' --max-time 10 -X POST -H 'Content-Type: application/json' --data '{"score":5}' "${base_url}/api/sites/999999/rating")"
expect_status "$rating_status" "404" "rating on non-existent public site"

review_status="$(curl -sS -o /tmp/api-nav-public-review.json -w '%{http_code}' --max-time 10 -X POST -H 'Content-Type: application/json' --data '{"nickname":"runtime","content":"runtime verification review content"}' "${base_url}/api/sites/999999/review")"
expect_status "$review_status" "404" "review on non-existent public site"

printf 'Runtime checks passed for %s\n' "$base_url"
