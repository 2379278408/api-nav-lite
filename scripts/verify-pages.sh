#!/usr/bin/env bash
set -euo pipefail

base_url="${1:-http://127.0.0.1:8000}"

pages=(
  "/"
  "/about"
  "/submit"
  "/login"
  "/admin"
  "/admin/config"
  "/admin/site"
  "/swagger/index.html"
  "/.well-known/mcai-preview-connect-status-detect"
)

for page in "${pages[@]}"; do
  status="$(curl -sS -o /tmp/api-nav-page-check.html -w '%{http_code}' --max-time 10 "${base_url}${page}")"
  if [[ "$status" != "200" && "$status" != "302" && "$status" != "404" ]]; then
    printf 'Unexpected status %s for %s\n' "$status" "$page" >&2
    exit 1
  fi
done

httpclient_js="$(curl -sS --max-time 10 "${base_url}/assets/static/admin/js/httpclient.js")"
for required_symbol in "AjaxForm(" "AjaxMultipartForm(" "AjaxFormNoAsync(" "AjaxPostJson("; do
  if ! printf '%s' "$httpclient_js" | grep -F "$required_symbol" >/dev/null; then
    printf 'Missing required symbol %s in admin httpclient.js\n' "$required_symbol" >&2
    exit 1
  fi
done

if curl -sS --max-time 10 "${base_url}/.well-known/mcai-preview-connect-status-detect" | grep -E 'webstack|UA-77253689-1|swagger\.io|ch3nnn|hcnsec|api\.iamhc' >/dev/null; then
  printf 'Legacy content found in 404 page\n' >&2
  exit 1
fi

printf 'Page checks passed for %s\n' "$base_url"
