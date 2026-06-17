#!/usr/bin/env bash
set -euo pipefail

base_url="${1:-http://127.0.0.1:8000}"
username="${2:-admin}"
password="${3:-admin}"
cookie_jar="/tmp/api-nav-admin-cookies-$$.txt"
prefix="admin-check-$(date +%s)"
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

expect_status_one_of() {
  local actual="$1"
  local expected_a="$2"
  local expected_b="$3"
  local context="$4"
  if [[ "$actual" != "$expected_a" && "$actual" != "$expected_b" ]]; then
    printf 'Unexpected status %s for %s, want %s or %s\n' "$actual" "$context" "$expected_a" "$expected_b" >&2
    exit 1
  fi
}

expect_contains() {
  local haystack="$1"
  local needle="$2"
  local context="$3"
  if [[ "$haystack" != *"$needle"* ]]; then
    printf 'Missing fragment %s for %s\n' "$needle" "$context" >&2
    exit 1
  fi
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

json_find_first_id() {
  local file_path="$1"
  local list_key="$2"
  local field_name="$3"
  local expected_value="$4"
  python3 - "$file_path" "$list_key" "$field_name" "$expected_value" <<'PY'
import json
import sys

file_path, list_key, field_name, expected_value = sys.argv[1:5]

with open(file_path, 'r', encoding='utf-8') as f:
    data = json.load(f)

items = data[list_key]
for item in items:
    value = item.get(field_name)
    if str(value) == expected_value:
        print(item['id'])
        break
else:
    raise SystemExit(1)
PY
}

post_form() {
  local path="$1"
  local body="$2"
  local output="$3"
  curl -sS -b "$cookie_jar" -c "$cookie_jar" -o "$output" -w '%{http_code}' --max-time 15 \
    -X POST -H 'Content-Type: application/x-www-form-urlencoded' -H "Token: ${auth_token}" --data "$body" "${base_url}${path}"
}

put_form() {
  local path="$1"
  local body="$2"
  local output="$3"
  curl -sS -b "$cookie_jar" -c "$cookie_jar" -o "$output" -w '%{http_code}' --max-time 15 \
    -X PUT -H 'Content-Type: application/x-www-form-urlencoded' -H "Token: ${auth_token}" --data "$body" "${base_url}${path}"
}

post_json() {
  local path="$1"
  local body="$2"
  local output="$3"
  curl -sS -b "$cookie_jar" -c "$cookie_jar" -o "$output" -w '%{http_code}' --max-time 15 \
    -X POST -H 'Content-Type: application/json' -H "Token: ${auth_token}" --data "$body" "${base_url}${path}"
}

put_json() {
  local path="$1"
  local body="$2"
  local output="$3"
  curl -sS -b "$cookie_jar" -c "$cookie_jar" -o "$output" -w '%{http_code}' --max-time 15 \
    -X PUT -H 'Content-Type: application/json' -H "Token: ${auth_token}" --data "$body" "${base_url}${path}"
}

get_auth() {
  local path="$1"
  local output="$2"
  curl -sS -o "$output" -w '%{http_code}' --max-time 15 -H "Token: ${auth_token}" "${base_url}${path}"
}

valid_login_status="$(curl -sS -c "$cookie_jar" -o /tmp/api-nav-admin-login-valid.json -w '%{http_code}' --max-time 15 -X POST -H 'Content-Type: application/x-www-form-urlencoded' "${secure_forward_headers[@]}" --data "username=${username}&password=${password}" "${base_url}/api/login")"
expect_status "$valid_login_status" "200" "valid admin login"
auth_token="$(json_get /tmp/api-nav-admin-login-valid.json token)"

unauth_status="$(curl -sS -o /tmp/api-nav-admin-unauth.json -w '%{http_code}' --max-time 15 "${base_url}/api/admin/info")"
expect_status "$unauth_status" "401" "unauthenticated admin info"

invalid_login_status="$(curl -sS -o /tmp/api-nav-admin-login-invalid.json -w '%{http_code}' --max-time 15 -X POST -H 'Content-Type: application/x-www-form-urlencoded' "${secure_forward_headers[@]}" --data "username=${username}&password=wrong-password" "${base_url}/api/login")"
expect_status_one_of "$invalid_login_status" "401" "429" "invalid admin login"

admin_pages=(
  "/admin"
  "/admin/dashboard"
  "/admin/category"
  "/admin/site"
  "/admin/site/add"
  "/admin/config"
  "/admin/reviews"
  "/admin/users"
  "/admin/models"
  "/admin/tags"
  "/admin/payments"
  "/admin/submissions"
  "/admin/settings"
)

for page in "${admin_pages[@]}"; do
  status="$(curl -sS -o /tmp/api-nav-admin-page.html -w '%{http_code}' --max-time 15 -H "Token: ${auth_token}" "${base_url}${page}")"
  expect_status "$status" "200" "$page"
done

dashboard_stream="$(curl -sS --max-time 5 -H "Token: ${auth_token}" "${base_url}/api/admin/dashboard" 2>/dev/null || true)"
expect_contains "$dashboard_stream" "event:dashboard" "admin dashboard SSE"

api_gets=(
  "/api/admin/info"
  "/api/admin/category"
  "/api/admin/site"
  "/api/admin/config"
  "/api/admin/reviews"
  "/api/admin/ratings"
  "/api/admin/users"
  "/api/admin/models"
  "/api/admin/tags"
  "/api/admin/payment-methods"
  "/api/admin/submissions"
  "/api/admin/health-config"
  "/api/admin/homepage-config"
  "/api/admin/seo-config"
  "/api/admin/ads"
)

for path in "${api_gets[@]}"; do
  status="$(get_auth "$path" /tmp/api-nav-admin-get.json)"
  expect_status "$status" "200" "$path"
done

status="$(post_form "/api/admin/category" "parent_id=0&level=1&name=${prefix}-category&icon=linecons-star&is_used=true&sort_id=10" /tmp/api-nav-admin-category-create.json)"
expect_status "$status" "200" "create category"
status="$(get_auth "/api/admin/category" /tmp/api-nav-admin-category-list.json)"
expect_status "$status" "200" "list categories after create"
category_id="$(json_find_first_id /tmp/api-nav-admin-category-list.json list name "${prefix}-category")"

status="$(put_form "/api/admin/category/update" "id=${category_id}&name=${prefix}-category-updated&sort_id=11" /tmp/api-nav-admin-category-update.json)"
expect_status "$status" "200" "update category"
status="$(get_auth "/api/admin/category/${category_id}" /tmp/api-nav-admin-category-detail.json)"
expect_status "$status" "200" "category detail"

status="$(post_form "/api/admin/site" "category_id=${category_id}&url=https://${prefix}.example.com&is_used=true&fail_switch=true&tag_ids=&model_ids=&payment_method_ids=&manual_title=${prefix}-site&manual_description=${prefix}-site-description&manual_icon=" /tmp/api-nav-admin-site-create.json)"
expect_status "$status" "200" "create site"
expect_contains "$(cat /tmp/api-nav-admin-site-create.json)" '"successCount":1' "site create response"

status="$(get_auth "/api/admin/site?search=${prefix}-site" /tmp/api-nav-admin-site-list.json)"
expect_status "$status" "200" "list sites"
site_id="$(json_find_first_id /tmp/api-nav-admin-site-list.json list title "${prefix}-site")"

status="$(put_form "/api/admin/site/${site_id}" "title=${prefix}-site-updated&url=https://${prefix}.example.com&category_id=${category_id}&description=${prefix}-site-updated-description&is_used=true&sort=3&tag_ids=&model_ids=&payment_method_ids=" /tmp/api-nav-admin-site-update.json)"
expect_status "$status" "200" "update site"

status="$(get_auth "/api/admin/config" /tmp/api-nav-admin-config.json)"
expect_status "$status" "200" "get config"
site_title="${prefix}-portal"
site_keyword="${prefix}-keywords"
site_desc="${prefix}-description"
site_record="${prefix}-record"
site_url="https://${prefix}.portal.example.com"
site_copyright="${prefix}-copyright"
about_site="${prefix}-about-site"
about_author="${prefix}-about-author"
is_about="true"

status="$(put_form "/api/admin/config" "site_title=${site_title}&site_keyword=${site_keyword}&site_desc=${site_desc}&site_copyright=${site_copyright}&site_record=${site_record}&site_url=${site_url}" /tmp/api-nav-admin-config-update.json)"
expect_status "$status" "200" "update site config"
status="$(put_form "/api/admin/config" "about_site=${about_site}&about_author=${about_author}&is_about=${is_about}" /tmp/api-nav-admin-about-update.json)"
expect_status "$status" "200" "update about config"

status="$(put_json "/api/admin/site-settings" '{"site_lang":"zh","default_sort":"sort","allow_anonymous_rating":true,"allow_anonymous_review":true,"allow_submission":true}' /tmp/api-nav-admin-site-settings.json)"
expect_status "$status" "200" "update site settings"

status="$(post_json "/api/sites/${site_id}/rating" '{"score":5}' /tmp/api-nav-public-rating.json)"
expect_status "$status" "200" "submit public rating"
status="$(post_json "/api/sites/${site_id}/review" '{"nickname":"smoke","content":"this is a smoke review content"}' /tmp/api-nav-public-review.json)"
expect_status "$status" "200" "submit public review"
status="$(post_json "/api/submissions" '{"url":"https://'"${prefix}"'-submission.example.com","title":"'"${prefix}"'-submission","description":"submission smoke"}' /tmp/api-nav-public-submission.json)"
expect_status "$status" "200" "submit public site"

status="$(get_auth "/api/admin/reviews" /tmp/api-nav-admin-reviews.json)"
expect_status "$status" "200" "list reviews"
review_id="$(json_find_first_id /tmp/api-nav-admin-reviews.json list content 'this is a smoke review content')"
status="$(put_json "/api/admin/reviews/${review_id}" '{"status":"approved","admin_note":"smoke-approved"}' /tmp/api-nav-admin-review-update.json)"
expect_status "$status" "200" "approve review"

status="$(get_auth "/api/admin/ratings" /tmp/api-nav-admin-ratings.json)"
expect_status "$status" "200" "list ratings"
rating_id="$(json_find_first_id /tmp/api-nav-admin-ratings.json list site_id "${site_id}")"
status="$(put_json "/api/admin/ratings/${rating_id}" '{"score":4}' /tmp/api-nav-admin-rating-update.json)"
expect_status "$status" "200" "update rating"

status="$(get_auth "/api/admin/submissions" /tmp/api-nav-admin-submissions.json)"
expect_status "$status" "200" "list submissions"
submission_id="$(json_find_first_id /tmp/api-nav-admin-submissions.json list url "https://${prefix}-submission.example.com")"
status="$(put_json "/api/admin/submissions/${submission_id}" '{"status":"approved","admin_note":"smoke-approved"}' /tmp/api-nav-admin-submission-update.json)"
expect_status "$status" "200" "approve submission"

status="$(put_json "/api/admin/users/1" '{"status":"active"}' /tmp/api-nav-admin-user-update.json)"
expect_status "$status" "200" "update user status"

status="$(post_json "/api/admin/models" '{"name":"'"${prefix}"'-model","provider":"smoke","icon":"","sort":1,"is_used":true}' /tmp/api-nav-admin-model-create.json)"
expect_status "$status" "200" "create model"
model_id="$(json_get /tmp/api-nav-admin-model-create.json id)"
status="$(put_json "/api/admin/models/${model_id}" '{"name":"'"${prefix}"'-model-updated","provider":"smoke","icon":"","sort":2,"is_used":true}' /tmp/api-nav-admin-model-update.json)"
expect_status "$status" "200" "update model"

status="$(post_json "/api/admin/tags" '{"name":"'"${prefix}"'-tag","color":"#3366ff","sort":1,"is_used":true}' /tmp/api-nav-admin-tag-create.json)"
expect_status "$status" "200" "create tag"
tag_id="$(json_get /tmp/api-nav-admin-tag-create.json id)"
status="$(put_json "/api/admin/tags/${tag_id}" '{"name":"'"${prefix}"'-tag-updated","color":"#2244cc","sort":2,"is_used":true}' /tmp/api-nav-admin-tag-update.json)"
expect_status "$status" "200" "update tag"

status="$(post_json "/api/admin/payment-methods" '{"name":"'"${prefix}"'-pay","icon":"mdi mdi-cash","sort":1,"is_used":true}' /tmp/api-nav-admin-payment-create.json)"
expect_status "$status" "200" "create payment method"
payment_id="$(json_get /tmp/api-nav-admin-payment-create.json id)"
status="$(put_json "/api/admin/payment-methods/${payment_id}" '{"name":"'"${prefix}"'-pay-updated","icon":"mdi mdi-cash","sort":2,"is_used":true}' /tmp/api-nav-admin-payment-update.json)"
expect_status "$status" "200" "update payment method"

status="$(get_auth "/api/admin/health-config" /tmp/api-nav-admin-health-config.json)"
expect_status "$status" "200" "get health config"
status="$(put_json "/api/admin/health-config" '{"interval_minutes":30,"max_consecutive_fails":10,"enabled":true}' /tmp/api-nav-admin-health-update.json)"
expect_status "$status" "200" "update health config"
status="$(post_json "/api/admin/health-trigger" '{}' /tmp/api-nav-admin-health-trigger.json)"
expect_status "$status" "200" "trigger health check"

status="$(get_auth "/api/admin/homepage-config" /tmp/api-nav-admin-homepage-config.json)"
expect_status "$status" "200" "get homepage config"
status="$(put_json "/api/admin/homepage-config" '{"sections":[{"key":"featured","title":"精选推荐","enabled":true,"collapsed":false},{"key":"recommended","title":"站长推荐","enabled":true,"collapsed":false},{"key":"categories","title":"全部分类","enabled":true,"collapsed":false}],"default_sort":"sort","cards_per_row":4,"show_featured":true,"show_recommended":true,"featured_site_ids":[]}' /tmp/api-nav-admin-homepage-update.json)"
expect_status "$status" "200" "update homepage config"

status="$(get_auth "/api/admin/seo-config" /tmp/api-nav-admin-seo-config.json)"
expect_status "$status" "200" "get seo config"
status="$(put_json "/api/admin/seo-config" '{"seo_author":"Smoke Test","seo_og_image":"","seo_twitter_card":"summary","seo_canonical_url":"","seo_robots":"index,follow"}' /tmp/api-nav-admin-seo-update.json)"
expect_status "$status" "200" "update seo config"
status="$(put_json "/api/admin/friend-links" '{"friend_links":"[]"}' /tmp/api-nav-admin-friend-links.json)"
expect_status "$status" "200" "update friend links"

status="$(post_json "/api/admin/ads" '{"name":"'"${prefix}"'-ad","slot":"homepage_top","content_type":"text","content":"smoke ad","image_url":"","link_url":"https://example.com","sort":1,"is_used":true}' /tmp/api-nav-admin-ad-create.json)"
expect_status "$status" "200" "create ad"
ad_id="$(json_get /tmp/api-nav-admin-ad-create.json id)"
status="$(put_json "/api/admin/ads/${ad_id}" '{"name":"'"${prefix}"'-ad-updated","slot":"homepage_top","content_type":"text","content":"smoke ad updated","image_url":"","link_url":"https://example.com/updated","sort":2,"is_used":true}' /tmp/api-nav-admin-ad-update.json)"
expect_status "$status" "200" "update ad"

status="$(curl -sS -o /tmp/api-nav-front-index.html -w '%{http_code}' --max-time 15 "${base_url}/")"
expect_status "$status" "200" "frontend index page"
expect_contains "$(cat /tmp/api-nav-front-index.html)" "${site_title}" "frontend index title"

status="$(curl -sS -o /tmp/api-nav-front-sites.json -w '%{http_code}' --max-time 15 "${base_url}/api/sites?search=${prefix}-site-updated")"
expect_status "$status" "200" "frontend sites api"
expect_contains "$(cat /tmp/api-nav-front-sites.json)" "${prefix}-site-updated" "frontend sites api result"

status="$(curl -sS -o /tmp/api-nav-front-site-detail.html -w '%{http_code}' --max-time 15 "${base_url}/site/${site_id}")"
expect_status "$status" "200" "frontend site detail page"
expect_contains "$(cat /tmp/api-nav-front-site-detail.html)" "detail-page" "frontend site detail shell"

status="$(curl -sS -o /tmp/api-nav-front-site-detail.json -w '%{http_code}' --max-time 15 "${base_url}/api/sites/${site_id}")"
expect_status "$status" "200" "frontend site detail api"
expect_contains "$(cat /tmp/api-nav-front-site-detail.json)" "${prefix}-site-updated" "frontend site detail data"

logout_status="$(curl -sS -o /tmp/api-nav-admin-logout.json -w '%{http_code}' --max-time 15 -X POST -H "Token: ${auth_token}" "${base_url}/api/admin/logout")"
expect_status "$logout_status" "200" "admin logout"

printf 'Admin checks passed for %s\n' "$base_url"
