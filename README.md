# Microservices Calculator

Technical assessment by Tomás Orza for Sezzle: a phone-style calculator with a React SPA, Traefik, four Go/Gin services, Redis and Postgres, run with Docker Compose.

[![CI](https://github.com/sh4dex/microservices-calculator/actions/workflows/ci.yml/badge.svg)](https://github.com/sh4dex/microservices-calculator/actions/workflows/ci.yml)
· Backlog: [GitHub issues](https://github.com/sh4dex/microservices-calculator/issues)

## Architecture

```mermaid
flowchart LR
    B[Browser] -->|HTTP| T[Traefik]
    T -->|"/"| W["web (React SPA, nginx)"]
    T -->|"/api/calculations"| C[Calculation]
    T -->|"/api/sessions"| S[Session]
    T -->|"/api/history"| H[History]
    T -->|"/api/analytics, /api/status, /docs"| A[Analytics]
    T -.->|"ForwardAuth before calculations and history"| S
    S --> RS[(redis-sessions)]
    C -->|"XADD calculations.completed"| RE[("redis-events: Stream, AOF")]
    RE -->|"consumer group: history"| H
    RE -->|"consumer group: analytics"| A
    H --> RH[(redis-history)]
    A --> PG[(Postgres)]
```

| Service | Does | Stores |
|---|---|---|
| Calculation | Parses and evaluates expressions, publishes each success | none |
| Session | Opens anonymous sessions, authorises requests for the gateway | redis-sessions |
| History | Keeps and clears each session's recent calculations | redis-history |
| Analytics | Counts usage, serves totals, system status and API docs | Postgres |

The four services and the web app run two replicas each. Services never call each other for a calculation: history and analytics are fed by events, so the result does not wait for them.

## Setup

Prerequisites: Docker with Compose v2.

```sh
git clone https://github.com/sh4dex/microservices-calculator.git
cd microservices-calculator
docker compose up -d --build --wait     # or: make up
```

Open **http://localhost**. If port 80 is taken: `HTTP_PORT=8088 docker compose up -d --build --wait`, then use `http://localhost:8088`.

The gateway learns the API routes a few seconds after the containers report healthy; if a first call answers with the web page, a 404 or a 405, wait and repeat it.

Stop with `docker compose down` (add `-v` to also erase the stored events and counts).

On a small machine, build one image at a time first: `for s in calculation session history analytics web; do docker compose build $s; done`.

> **Use `localhost`, or put HTTPS in front.** The session cookie is `Secure`. Browsers accept it over plain HTTP only on `localhost`, so opening the app through another host name or IP over HTTP makes every calculation answer "session expired".

## Using the calculator

- Type or click. `*` or `x` gives `×`, `/` gives `÷`, `r` gives `√`, `,` counts as `.`. `=` or Enter calculates, Backspace deletes, Esc clears.
- Input that cannot be valid is refused as you type: a second decimal point, an operator replacing the previous one, an unmatched `)`. A number holds 16 digits.
- A minus after an operator opens `(−`; missing `)` are shown faded and closed on `=`.
- An unfinished expression shows **Invalid format** and is kept.
- After a result, an operator continues from it and a digit starts anew.
- `50+10%` is 55 and `50−10%` is 45 (a share of the left side). Elsewhere `b%` is b/100.
- `−2^2` is −4. Results show 16 significant digits, in exponent form when very large or small; the calculation continues with the full value.
- **History** shows this session's calculations; choosing one inserts its result. A reload starts a new session with an empty history.

## API

Interactive documentation: **http://localhost/docs** (Swagger UI, loaded from unpkg, so it needs internet access).

| Method and path | Answer | Session |
|---|---|---|
| `POST /api/sessions` | 201 and the `session` cookie | |
| `POST /api/calculations` | `{id, expression, result}` | required |
| `GET /api/history` | `{entries:[{id, expression, result, at}]}`, newest first, 50 at most | required |
| `DELETE /api/history` | 204 | required |
| `GET /api/analytics/summary` | totals and all eight operators, most used first | |
| `GET /api/analytics/operations/{name}` | `{name, count}` | |
| `GET /api/status` | `{status, services}`; 200 even when degraded | |
| `GET /api/<name>/healthz`, `/api/<name>/openapi.yaml` | liveness and spec; `<name>` is `calculations`, `sessions`, `history` or `analytics` | |

Expressions use `+ - * / ^ √ % ( )`, digits, points and spaces: 1100 characters (room to continue from the longest result) and 32 nested parentheses at most. Results are strings, so no precision is lost, and at most 1000 digits long.

### Examples

Responses below were copied from a running stack (ids and counts will differ).

```sh
U=http://localhost
curl -c jar -X POST $U/api/sessions                    # stores the cookie in ./jar
calc() { curl -b jar -H 'Content-Type: application/json' -d "$1" $U/api/calculations; }
```

```sh
calc '{"expression":"(5-8)*10"}'
# 200 {"id":"9784ec09-1d38-45bf-b574-d72851a28917","expression":"(5-8)*10","result":"-30"}

calc '{"expression":"50+10%"}'
# 200 {"id":"0ee86839-b2a0-416d-9aa3-0a8e3092dc80","expression":"50+10%","result":"55"}

calc '{"expression":"5**3"}'
# 400 {"error":{"code":"UNEXPECTED_TOKEN","message":"Unexpected character","position":2},"requestId":"bbeca9a76dec7dd89436afcb37834fb6"}

calc '{"expression":5}'
# 400 {"error":{"code":"INVALID_FIELD","message":"Body has an unknown field or a field of the wrong type"},"requestId":"0de44c30c58d02b27a43398cbf1154b2"}

calc '{"expression":"1/(2-2)"}'
# 422 {"error":{"code":"DIVISION_BY_ZERO","message":"Cannot divide by zero"},"requestId":"14971fa659c6492e8565ff3fbc42ce78"}

curl -H 'Content-Type: application/json' -d '{"expression":"1+1"}' $U/api/calculations
# 401 {"error":{"code":"SESSION_EXPIRED","message":"Your session has expired"},"requestId":"f530243b3f7d5451fea3c175e564d771"}

curl -b jar $U/api/history
# 200 {"entries":[{"id":"0ee86839-b2a0-416d-9aa3-0a8e3092dc80","expression":"50+10%","result":"55","at":"2026-11-27T12:02:11.388709616Z"},{"id":"9784ec09-1d38-45bf-b574-d72851a28917","expression":"(5-8)*10","result":"-30","at":"2026-11-27T12:02:11.377726518Z"}]}

curl -i -b jar -X DELETE $U/api/history
# 204

curl $U/api/analytics/summary
# 200 {"totalCalculations":3813,"operations":[{"name":"plus","count":3808},{"name":"minus","count":5},{"name":"multiplication","count":2},{"name":"division","count":1},{"name":"negation","count":1},{"name":"percentage","count":1},{"name":"power","count":0},{"name":"sqrt","count":0}]}

curl $U/api/analytics/operations/modulo
# 404 {"error":{"code":"NOT_FOUND","message":"Unknown operator"},"requestId":"f37e0687e4b127d2df6e29f336bf64ed"}

curl $U/api/status
# 200 {"status":"up","services":[{"name":"calculation","status":"up"},{"name":"session","status":"up"},{"name":"history","status":"up"},{"name":"analytics","status":"up"}]}
```

### Errors

Every service answers errors with the same body. `position` (a character index) appears only when the error points into the expression. `X-Request-ID` is echoed, or generated when missing or unsafe.

| Status | Codes |
|---|---|
| 400 | `INVALID_JSON`, `INVALID_FIELD`, `UNEXPECTED_TOKEN`, `UNBALANCED_PARENS`, `INCOMPLETE_EXPRESSION`, `NESTING_TOO_DEEP` |
| 401 | `SESSION_EXPIRED` |
| 404 / 405 | `NOT_FOUND` / `METHOD_NOT_ALLOWED` |
| 413 / 415 | `PAYLOAD_TOO_LARGE` (1 MB) / `UNSUPPORTED_MEDIA_TYPE` |
| 422 | `DIVISION_BY_ZERO`, `NEGATIVE_SQRT`, `UNDEFINED_RESULT`, `RESULT_TOO_LARGE` |
| 429 | rate limit, answered by the gateway as plain text |
| 500 | `INTERNAL` (no internal detail) |
| 503 | `DEPENDENCY_UNAVAILABLE` |

### Health

Each service listens on `PORT` (default 8080) with `/healthz` (the process serves) and `/readyz` (its critical store answers within 1 s). `/readyz` is not public.

| Service | Ready when | Variables |
|---|---|---|
| Calculation | always: it keeps calculating if events are down | `REDIS_URL` (events) |
| Session | redis-sessions answers | `REDIS_URL` |
| History | redis-history answers | `REDIS_URL`, `EVENTS_REDIS_URL` |
| Analytics | Postgres answers | `DATABASE_URL`, `EVENTS_REDIS_URL`, `STATUS_TARGETS` |

Container healthchecks run `server -healthcheck`, which probes `/healthz` (the images have no shell). On SIGTERM a service finishes the requests in flight.

## Technical Decisions

| Topic | Decision and reason |
|---|---|
| Go + Gin | Small static binaries, simple concurrency; each service is its own module and deploys alone |
| Four services, not one per operation | Split by responsibility and data ownership; one service per operator would add network hops and no independence |
| Traefik over Nginx | Routing, rate limits, auth and load balancing declared as Compose labels, with no config file to reload |
| Numbers | `shopspring/decimal`, so `0.1+0.2` is `0.3`. Division keeps 20 decimal places, or 20 significant digits below 1. Whole powers are exact; `√` and fractional powers use float64 |
| Parser | Hand-written recursive descent with precedence climbing into a tree: positions in errors, unary and postfix operators, no `eval` |
| Limits | 1100 characters, 32 parentheses, 1000-digit results and powers, about 10,000 digits for intermediate values, 1 MB bodies. A 90 s fuzz run of the parser found no panic |
| Errors | Domain errors carry a code; one table in `libs/httpkit` maps codes to statuses; unknown errors become `INTERNAL` |
| Sessions | Anonymous, 128-bit random id, `HttpOnly; Secure; SameSite=Strict` cookie without expiry; 30 min sliding TTL. The web app opens one per page load |
| Auth | Traefik ForwardAuth asks Session `/auth` through an unpublished entrypoint, so the check is load balanced and retried; it overwrites any client `X-Session-ID` |
| Isolation | Each store shares a private network with its users only. Traefik reads Docker through a socket proxy that allows no changes (it can still read container settings, passwords included) |
| Events | Redis Stream with one consumer group per reader. Entries are acknowledged after they are stored and reclaimed if a consumer dies |
| Exact counting | One transaction: record the calculation id (a repeat stops there), add one, upsert the operators in name order. Tested with 1,000 concurrent calculations and 1,000 copies of one |
| History | A Redis list per session, newest 50; one Lua script both dedupes and appends |
| CORS | None needed: one origin serves the app and the API |
| Frontend | Vite + React + TypeScript; all input rules live in a pure reducer; the display is not a text field, so nothing can be pasted into it |
| Docs | Hand-written `openapi.yaml` per service, served by the service; handler answers are tested against it |
| Logs | `log/slog` JSON with the request id; no cookies or client addresses. Docker keeps 3 files of 10 MB per container |

### Caching, TTL and limits

| Data | Policy |
|---|---|
| `/assets/*` (hashed names) | `public, max-age=31536000, immutable` |
| The page | `no-cache` |
| `/api/*` | `no-store`; no result cache, since evaluating is cheaper than a lookup |
| Session | 30 minutes, restarted by each protected request |
| History | 50 entries, 30 minutes after the last write or read |
| Event stream | about 200,000 entries (over an hour at peak), no time limit |
| Counted ids | 7 days |
| Counters | kept |
| Rate limit | 50 requests per second per client on the API, bursts of 100 |
| Memory | Capped per container: Go services 128 MB, web and socket proxy 64 MB, session and history Redis 256 MB, Traefik and Postgres 512 MB, event Redis 1 GB |

### Availability

Two replicas, restart policies, healthchecks, start-up ordering, graceful shutdown, and a gateway that gives up on an unreachable replica after 500 ms and retries; the Session service is also actively health checked because every protected request depends on it.

| If this is down | Effect |
|---|---|
| History or Analytics | Calculations work; their events are processed when they return |
| redis-events | Calculations work; their events are **lost** |
| redis-history or Postgres | That service answers 503 |
| redis-sessions or Session | No calculations |
| Traefik, or the host | Everything: **single points of failure**, as are both stores' single instances |

## Assumptions

| Topic | Assumption |
|---|---|
| Users | About 100 at once |
| Load | 50 requests per second at peak |
| Latency | p95 under 100 ms for "=". One sequential run of 500 requests on the development laptop measured p95 15 ms; concurrency was not load tested |
| Availability | Best effort on a single host |
| History retention | The session: 30 minutes of inactivity |
| Analytics retention | Aggregate counts kept; no session, expression or result stored in Postgres |
| Personal data | None collected. Note that the event stream holds session ids and expressions until about 200,000 newer events push them out |
| Out of scope | Accounts, authentication of people, HTTPS termination, multi-host deployment |

## Known limitations

- An event that cannot be published (redis-events down) is not retried: history and counts miss it.
- A consumer further behind than about 200,000 events loses the oldest.
- Two tabs share one cookie: opening a second tab moves both to the new session.
- Very small numbers can be refused as too large, for example `(1/3)^60` (the 1000-digit limit counts decimal places) or `√(0.1^400)` (roots and fractional powers cannot work below about 2.2e−308).
- `/api/status` asks one replica of each service per check.
- The API documentation lists health paths as the service serves them (`/healthz`), not their gateway paths.

## Testing

Needs Go 1.26, Node 24 and Docker (store tests start real Redis and Postgres containers).

| Command | Does |
|---|---|
| `make test` | Go tests with `-race` in every module, then the web tests |
| `make lint` | gofmt, go vet, ESLint, tsc |
| `make coverage` | `coverage/go.html` and `web/coverage/index.html` (about 87% of Go statements, 99% of the web app) |
| `make smoke` | Against the running stack (set `HTTP_PORT` if needed): routes, sessions, history, exact counts across an outage, headers, replica failover, rate limit |
| `go test ./internal/domain -run '^$' -fuzz=FuzzEvaluate -fuzztime=60s` (in `services/calculation`) | Fuzzes the parser |

Stories were built test first. CI runs lint, tests with coverage and the smoke script on pushes to `main` and on pull requests.

## Repository

```
libs/httpkit/        errors, router, decoding, health, server (shared by the services)
services/<name>/     cmd/server, internal/{domain,service,store,consumer,http}, openapi.yaml
services/Dockerfile  builds any Go service (SERVICE build argument)
web/                 React app: calculator/ (pure rules), api/, components/, hooks/
compose.yaml         the whole system, routing included
scripts/smoke.sh     end-to-end checks
```

## Out of scope / Upgrades

| Left out | Why, and when to add it |
|---|---|
| Statistics and Algebra modules | Not required; the parser and operator table are the extension point |
| Prometheus and Grafana | JSON logs and health endpoints suffice here; add for real traffic |
| Kubernetes | One host is assumed |
| Redis Sentinel, Postgres replica | Remove the store single points of failure when uptime matters |
| Outbox for events | Needed if losing an event during a redis-events outage is unacceptable |
| Schema migration tool | One repeatable SQL file; adopt one when the schema changes |
| Contract tests between services (Pact) | Services share only the event format |
| Browser end-to-end tests | Component tests and the smoke script cover the flows; add Playwright if the UI grows |
| Sharded counters | One counter row serialises writes, which is ample at this load |
