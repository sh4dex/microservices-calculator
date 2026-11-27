#!/usr/bin/env bash
# Starts the stack and checks it through the gateway. It leaves the stack running.
set -euo pipefail
# A command that fails without its own message would otherwise end the run silently.
trap 'echo "FAIL: line $LINENO exited $?: $BASH_COMMAND" >&2' ERR
cd "$(dirname "$0")/.."
base="http://localhost:${HTTP_PORT:-80}"
replicated="calculation session history analytics web"

fail() { echo "FAIL: $*" >&2; exit 1; }
status() { curl -s -m 3 -o /dev/null -w '%{http_code}' "$base$1" || true; }

docker compose up -d --build --wait --wait-timeout 180

for service in $(docker compose config --services); do
  want=1; [[ " $replicated " == *" $service "* ]] && want=2
  got=$(docker compose ps "$service" --format '{{.Health}}' | grep -cx healthy || true)
  [[ $got == "$want" ]] || fail "$service: $got healthy containers, want $want"
done
echo "ok: every container is healthy"

# A session cookie for the routes behind ForwardAuth. curl drops Secure cookies over http, so it is sent by hand.
new_session() { curl -s -m 3 -i -X POST "$base/api/sessions" | sed -nE 's/^[Ss]et-[Cc]ookie: (session=[0-9a-f]+).*/\1/p'; }
calculate() { curl -s -m 3 -o /dev/null -w '%{http_code}' -H 'Content-Type: application/json' "$@" -d '{"expression":"1+1"}' "$base/api/calculations" || true; }

pages="/ /docs /api/status /api/calculations/healthz /api/sessions/healthz /api/history/healthz /api/analytics/healthz"
for name in calculations sessions history analytics; do pages+=" /api/$name/openapi.yaml"; done
# A JSON 404 proves the path reaches a Go service and not the web app.
unknown="/api/sessions/nope /api/analytics/nope"
unrouted() {
  for path in $pages; do [[ $(status "$path") == 200 ]] || { echo "$path"; return; }; done
  for path in /api/history /api/calculations; do [[ $(status "$path") == 401 ]] || { echo "$path"; return; }; done
  for path in $unknown; do curl -s -m 3 "$base$path" | grep -q '"code":"NOT_FOUND"' || { echo "$path"; return; }; done
}
# The gateway learns of healthy containers a moment after Compose does.
for attempt in $(seq 20); do
  missing=$(unrouted)
  [[ -z $missing ]] && break
  [[ $attempt == 20 ]] && fail "$missing does not reach its target"
  read -rt 1 <> <(:) || true
done
echo "ok: every route reaches its target"

[[ $(calculate) == 401 ]] || fail "a calculation without a cookie answered $(calculate)"
[[ $(calculate -H 'Cookie: session=0123456789abcdef0123456789abcdef') == 401 ]] || fail "an unknown session was accepted"
[[ $(calculate -H 'X-Session-ID: 0123456789abcdef0123456789abcdef') == 401 ]] || fail "a client header was accepted as a session"
for path in /api/history /api/calculations/nope; do code=$(status "$path"); [[ $code == 401 ]] || fail "$path answered $code without a session"; done
if curl -s -m 3 "$base/auth" | grep -q SESSION_EXPIRED; then fail "/auth is public"; fi
cookie=$(new_session)
[[ -n $cookie ]] || fail "no session cookie"
[[ $(calculate -H "Cookie: $cookie") == 200 ]] || fail "a live session was refused: $(calculate -H "Cookie: $cookie")"
for path in /api/history/nope /api/calculations/nope; do
  curl -s -m 3 -H "Cookie: $cookie" "$base$path" | grep -q '"code":"NOT_FOUND"' || fail "$path does not reach a service"
done
echo "ok: only live sessions reach calculations and history"

# The published event must carry the cookie's session, whatever header the client sends.
[[ $(calculate -H "Cookie: $cookie" -H 'X-Session-ID: spoofed') == 200 ]] || fail "calculation with a spoofed header failed"
event=$(docker compose exec -T redis-events redis-cli --raw XREVRANGE calculations.completed + - COUNT 1)
grep -qx "${cookie#session=}" <<<"$event" || fail "the last event does not carry the cookie's session"
grep -qx '{"plus":1}' <<<"$event" || fail "the last event does not carry the operator counts"
if grep -qx spoofed <<<"$event"; then fail "a client X-Session-ID reached the service"; fi
echo "ok: calculations are published for the session of the cookie"

history() { curl -s -m 3 -H "Cookie: $1" "$base/api/history"; }
for attempt in $(seq 20); do
  grep -q '"expression":"1+1"' <<<"$(history "$cookie")" && break
  [[ $attempt == 20 ]] && fail "the calculation never reached the history: $(history "$cookie")"
  read -rt 0.5 <> <(:) || true
done
other=$(new_session)
[[ $(history "$other") == '{"entries":[]}' ]] || fail "another session sees: $(history "$other")"
deleted=$(curl -s -m 3 -o /dev/null -w '%{http_code}' -X DELETE -H "Cookie: $other" "$base/api/history")
[[ $deleted == 204 ]] || fail "clearing an empty history answered $deleted"
grep -q '"expression":"1+1"' <<<"$(history "$cookie")" || fail "another session's clear removed this history"
curl -s -m 3 -o /dev/null -X DELETE -H "Cookie: $cookie" "$base/api/history"
[[ $(history "$cookie") == '{"entries":[]}' ]] || fail "history not cleared: $(history "$cookie")"
echo "ok: a session reads and clears its own history only"

counted() { docker compose exec -T postgres sh -c 'psql -tA -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT count FROM calculations"'; }
awaits() { # the exact count expected
  for _ in $(seq 40); do [[ $(counted) == "$1" ]] && return; read -rt 0.5 <> <(:) || true; done
  fail "analytics counted $(counted), want $1"
}
drained() { # nothing unread or unacknowledged is left for analytics
  docker compose exec -T redis-events redis-cli --raw xinfo groups calculations.completed |
    awk '$0=="name"{getline; g=$0} g=="analytics" && $0=="pending"{getline; p=$0} g=="analytics" && $0=="lag"{getline; l=$0} END{exit !(p=="0" && l=="0")}'
}
# Nothing else may be calculating while this runs.
for attempt in $(seq 120); do
  drained && break
  [[ $attempt == 120 ]] && fail "analytics did not finish the earlier events"
  read -rt 1 <> <(:) || true
done
before=$(counted)
docker compose stop analytics >/dev/null 2>&1
for _ in $(seq 5); do [[ $(calculate -H "Cookie: $cookie") == 200 ]] || fail "a calculation failed without analytics"; done
docker compose up -d --wait --wait-timeout 60 analytics >/dev/null 2>&1
awaits $((before + 5))
echo "ok: calculations made while analytics was down are counted exactly once"

# The gateway may need a moment to route to the restarted service.
for attempt in $(seq 20); do
  summary=$(curl -s -m 3 "$base/api/analytics/summary")
  grep -q "\"totalCalculations\":$((before + 5))," <<<"$summary" && break
  [[ $attempt == 20 ]] && fail "summary disagrees with the database: $summary"
  read -rt 1 <> <(:) || true
done
[[ $(status /api/analytics/operations/modulo) == 404 ]] || fail "an unknown operator was found"
echo "ok: analytics answers the exact totals"

report() { curl -s -m 3 "$base/api/status"; }
awaits_status() { for _ in $(seq 20); do grep -q "$1" <<<"$(report)" && return; read -rt 1 <> <(:) || true; done; fail "status is $(report), want $1"; }
awaits_status '^{"status":"up"'
docker compose stop redis-history >/dev/null 2>&1
awaits_status '"name":"history","status":"down"'
docker compose start redis-history >/dev/null 2>&1
awaits_status '^{"status":"up"'
echo "ok: the status names a service whose store is down, and its recovery"

headers() { curl -s -m 3 -D - -o /dev/null "$base$1" | tr -d '\r' | tr '[:upper:]' '[:lower:]'; }
expect_header() { grep -qxF "$2" <<<"$(headers "$1")" || fail "$1 lacks the header: $2"; }
for path in / /api/analytics/summary /api/calculations /docs; do expect_header "$path" "x-content-type-options: nosniff"; expect_header "$path" "x-frame-options: deny"; done
expect_header / "cache-control: no-cache"
asset=$(curl -s -m 3 "$base/" | grep -oE '/assets/[^"]+\.js')
expect_header "$asset" "cache-control: public, max-age=31536000, immutable"
grep -qi '^content-encoding: gzip' <<<"$(curl -s -m 3 -D - -o /dev/null -H 'Accept-Encoding: gzip' "$base$asset")" || fail "$asset is not compressed"
[[ $(status /assets/missing.js) == 404 ]] || fail "a missing asset answers the page"
grep -q "^content-security-policy: default-src 'self'" <<<"$(headers /)" || fail "the web app has no content security policy"
for path in /api/analytics/summary /api/calculations /api/status; do expect_header "$path" "cache-control: no-store"; done
echo "ok: security and cache headers are set"

stopped=""
trap '[[ -z $stopped ]] || docker start "$stopped" >/dev/null' EXIT
for pair in calculation:/api/calculations/healthz session:/api/sessions/healthz history:/api/history/healthz analytics:/api/analytics/healthz web:/; do
  service=${pair%%:*} path=${pair#*:}
  # No "| head": closing the pipe early can fail the writer, and pipefail ends the run.
  ids=$(docker compose ps -q "$service")
  stopped=${ids%%$'\n'*}
  docker stop "$stopped" >/dev/null &
  stopping=$!
  # Requests run during and after the stop, with no client retry.
  for i in $(seq 60); do
    code=$(status "$path")
    [[ $code == 200 ]] || { wait $stopping; fail "$path answered $code while a $service replica stopped (request $i)"; }
    # Every calculation also asks the session service.
    if [[ $service == session ]]; then
      code=$(calculate -H "Cookie: $cookie")
      [[ $code == 200 ]] || { wait $stopping; fail "a calculation answered $code while a session replica stopped (request $i)"; }
    fi
    read -rt 0.1 <> <(:) || true
  done
  wait $stopping
  docker start "$stopped" >/dev/null
  stopped=""
  echo "ok: $service keeps answering with one replica stopped"
done
docker compose up -d --wait --wait-timeout 60 >/dev/null 2>&1
# Last, because it empties the bucket the other checks share.
read -rt 3 <> <(:) || true
codes=$(seq 600 | xargs -P 60 -I{} curl -s -m 5 -o /dev/null -w '%{http_code}\n' "$base/api/analytics/healthz")
grep -qx 429 <<<"$codes" || fail "a burst of 600 requests was not limited"
grep -qx 200 <<<"$codes" || fail "the whole burst was refused"
[[ $(status /) == 200 ]] || fail "the web app is rate limited"
read -rt 3 <> <(:) || true
[[ $(status /api/analytics/healthz) == 200 ]] || fail "still limited after the burst"
echo "ok: a burst is rate limited"
echo "PASS"
