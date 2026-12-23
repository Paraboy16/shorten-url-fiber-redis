#!/usr/bin/env bash
# Checks a running stack from the outside. Usage: scripts/smoke-test.sh [base URL]
set -euo pipefail

base="${1:-http://localhost:8000}"
alias="smoke-$RANDOM$RANDOM"

expect() { # expect <description> <wanted> <actual>
  if [[ "$2" != "$3" ]]; then
    echo "FAIL: $1: wanted '$2', got '$3'" >&2
    exit 1
  fi
  echo "ok: $1"
}

status() { curl -s -o /dev/null -w '%{http_code}' "$@"; }

create() {
  status -X POST "$base/api/v1" -H 'Content-Type: application/json' \
    -d "{\"url\":\"https://example.com/smoke\",\"short\":\"$alias\",\"expiry\":1}"
}

expect "frontend loads" 200 "$(status "$base/")"
expect "link is created" 201 "$(create)"
expect "taken alias is refused" 409 "$(create)"
expect "short link redirects" "302 https://example.com/smoke" \
  "$(curl -s -o /dev/null -w '%{http_code} %{redirect_url}' "$base/$alias")"
expect "click is counted" '"clicks":1' \
  "$(curl -s "$base/api/v1/$alias" | grep -o '"clicks":[0-9]*')"
expect "unknown link is a 404" 404 "$(status "$base/no-such-link")"
expect "unknown link shows the 404 page" 1 \
  "$(curl -s "$base/no-such-link" | grep -c '<title>Link not found</title>')"
