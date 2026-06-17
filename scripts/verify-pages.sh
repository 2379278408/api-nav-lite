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

login_html="$(curl -sS --max-time 10 "${base_url}/login")"
for required_fragment in 'id="username"' 'id="password"' 'id="btnOk"'; do
  if ! printf '%s' "$login_html" | grep -F "$required_fragment" >/dev/null; then
    printf 'Missing required login fragment %s\n' "$required_fragment" >&2
    exit 1
  fi
done

admin_site_status="$(curl -sS -D /tmp/api-nav-admin-site.headers -o /tmp/api-nav-admin-site.html -w '%{http_code}' --max-time 10 "${base_url}/admin/site")"
if [[ "$admin_site_status" == "200" ]]; then
  admin_site_html="$(cat /tmp/api-nav-admin-site.html)"
  for required_fragment in "httpclient.js" 'id="siteTable"' 'id="paginationDiv"'; do
    if ! printf '%s' "$admin_site_html" | grep -F "$required_fragment" >/dev/null; then
      printf 'Missing required admin site fragment %s\n' "$required_fragment" >&2
      exit 1
    fi
  done
elif [[ "$admin_site_status" == "302" ]]; then
  if ! grep -F 'Location: /login' /tmp/api-nav-admin-site.headers >/dev/null; then
    printf 'Unexpected redirect target for /admin/site\n' >&2
    exit 1
  fi
else
  printf 'Unexpected status %s for /admin/site\n' "$admin_site_status" >&2
  exit 1
fi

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
