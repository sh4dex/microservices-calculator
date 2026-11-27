#!/usr/bin/env bash
# Starts the stack and checks it through the gateway. It leaves the stack running.
set -euo pipefail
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

pages="/ /api/calculations/healthz /api/sessions/healthz /api/history/healthz /api/analytics/healthz"
# A JSON 404 proves the path reaches a Go service and not the web app.
unknown="/api/calculations/nope /api/sessions/nope /api/history/nope /api/analytics/nope /api/status /docs"
unrouted() {
  for path in $pages; do [[ $(status "$path") == 200 ]] || { echo "$path"; return; }; done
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

stopped=""
trap '[[ -z $stopped ]] || docker start "$stopped" >/dev/null' EXIT
for pair in calculation:/api/calculations/healthz session:/api/sessions/healthz history:/api/history/healthz analytics:/api/analytics/healthz web:/; do
  service=${pair%%:*} path=${pair#*:}
  stopped=$(docker compose ps -q "$service" | head -n1)
  docker stop "$stopped" >/dev/null &
  stopping=$!
  # Requests run during and after the stop, with no client retry.
  for i in $(seq 60); do
    code=$(status "$path")
    [[ $code == 200 ]] || { wait $stopping; fail "$path answered $code while a $service replica stopped (request $i)"; }
    read -rt 0.1 <> <(:) || true
  done
  wait $stopping
  docker start "$stopped" >/dev/null
  stopped=""
  echo "ok: $service keeps answering with one replica stopped"
done
docker compose up -d --wait --wait-timeout 60 >/dev/null 2>&1
echo "PASS"
