# Microservices Calculator

Technical assessment by Tomás Orza for Sezzle: a phone-style calculator with a React SPA, Traefik, four Go/Gin services, Redis and Postgres, run with Docker Compose.

[![CI](https://github.com/sh4dex/microservices-calculator/actions/workflows/ci.yml/badge.svg)](https://github.com/sh4dex/microservices-calculator/actions/workflows/ci.yml)
· Backlog: [GitHub issues](https://github.com/sh4dex/microservices-calculator/issues)

## Architecture

Traefik is the single entry point. It routes the web app and API requests and balances traffic across two replicas of each stateless app service. The calculation service publishes completed calculations to a Redis Stream; History and Analytics consume those events independently. Redis stores short-lived sessions and history, while Postgres stores aggregate analytics.

The overview shows the browser-facing routes and the four Go services. The deployment diagram shows the service replicas and data flow through Redis and Postgres.

![High-level architecture: browser, Traefik, web frontend and Go services](img/architecture-overview.png)

![Deployment architecture: service replicas, Redis streams and stores, and PostgreSQL](img/architecture-deployment.png)

| Service | Responsibility | Data store |
|---|---|---|
| Calculation | Parses and evaluates expressions, then publishes each successful calculation | None |
| Session | Creates anonymous sessions and authorizes protected API requests | `redis-sessions` |
| History | Stores and clears the current session's recent calculations | `redis-history` |
| Analytics | Counts usage and serves totals, system status and API docs | PostgreSQL |

History and Analytics process events separately, so a calculation response does not wait for either service.

## Setup

Prerequisite: Docker with Compose v2.

Clone the repository:

```sh
git clone https://github.com/sh4dex/microservices-calculator.git
```

Move into the project directory:

```sh
cd microservices-calculator
```

Build and start the services:

```sh
docker compose up -d --build --wait
```

Open **http://localhost**. If port 80 is taken, start on port 8088:

```sh
HTTP_PORT=8088 docker compose up -d --build --wait
```

Then open **http://localhost:8088**.

The gateway learns API routes a few seconds after containers report healthy. If an initial call returns the web page, a 404 or a 405, wait briefly and try again.

Stop the services:

```sh
docker compose down
```

Stop the services and remove stored events and counts:

```sh
docker compose down -v
```

On a small machine, build one image at a time:

```sh
for s in calculation session history analytics web; do docker compose build "$s"; done
```

> **Use `localhost`, or put HTTPS in front.** The session cookie is `Secure`. Browsers accept it over plain HTTP only on `localhost`, so opening the app through another host name or IP over HTTP makes every calculation answer "session expired".

To try it on an Android phone without HTTPS, connect it by USB with USB debugging on, start the stack with `HTTP_PORT=8088`, run `adb reverse tcp:8088 tcp:8088` and open `http://localhost:8088` on the phone.

The database password defaults to `local-dev-only`. Set `POSTGRES_PASSWORD` before the first start for anything other than local use; changing it later does not update an existing database volume.

## Using the calculator

- Type or click. `*` or `x` gives `×`, `/` gives `÷`, `r` gives `√`, `,` counts as `.`. `=` or Enter calculates, Backspace deletes, Esc clears.
- Input that cannot be valid is refused as you type: a second decimal point, an operator replacing the previous one, an unmatched `)`. A number holds 16 digits.
- A minus after an operator opens `(−`; missing `)` are shown faded and closed on `=`.
- An unfinished expression shows **Invalid format** and is kept.
- After a result, an operator continues from it and a digit starts anew.
- `50+10%` is 55 and `50−10%` is 45 (a share of the left side). Elsewhere `b%` is b/100.
- `−2^2` is −4. Results show 16 significant digits, in exponent form when very large or small; the calculation continues with the full value.
- Keys sink when pressed, a result rises into place and an error shakes. These animations are off when the device asks for reduced motion.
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

Expressions use `+ - * / ^ √ % ( )`, digits, points and spaces: 1100 characters and 32 nested parentheses at most. Results are strings, so no precision is lost, and at most 1000 digits long. To bound the work of one request, a calculation whose intermediate values pass about 10,000 digits answers `RESULT_TOO_LARGE`.

Each client address may send 50 API requests per second, with bursts of 100; beyond that the gateway answers 429.

### Examples

Responses below were copied from a running stack (ids and counts will differ).

```sh
U=http://localhost
```

Create a session and store its cookie:

```sh
curl -c jar -X POST "$U/api/sessions"
```

Define a shell helper for calculation requests:

```sh
calc() { curl -b jar -H 'Content-Type: application/json' -d "$1" "$U/api/calculations"; }
```

```sh
calc '{"expression":"(5-8)*10"}'
# 200 {"id":"9784ec09-1d38-45bf-b574-d72851a28917","expression":"(5-8)*10","result":"-30"}
```

```sh
calc '{"expression":"50+10%"}'
# 200 {"id":"0ee86839-b2a0-416d-9aa3-0a8e3092dc80","expression":"50+10%","result":"55"}
```

```sh
calc '{"expression":"5**3"}'
# 400 {"error":{"code":"UNEXPECTED_TOKEN","message":"Unexpected character","position":2},"requestId":"bbeca9a76dec7dd89436afcb37834fb6"}
```

```sh
calc '{"expression":5}'
# 400 {"error":{"code":"INVALID_FIELD","message":"Body has an unknown field or a field of the wrong type"},"requestId":"0de44c30c58d02b27a43398cbf1154b2"}
```

```sh
calc '{"expression":"1/(2-2)"}'
# 422 {"error":{"code":"DIVISION_BY_ZERO","message":"Cannot divide by zero"},"requestId":"14971fa659c6492e8565ff3fbc42ce78"}
```

```sh
curl -H 'Content-Type: application/json' -d '{"expression":"1+1"}' "$U/api/calculations"
# 401 {"error":{"code":"SESSION_EXPIRED","message":"Your session has expired"},"requestId":"f530243b3f7d5451fea3c175e564d771"}
```

```sh
curl -b jar "$U/api/history"
# 200 {"entries":[{"id":"0ee86839-b2a0-416d-9aa3-0a8e3092dc80","expression":"50+10%","result":"55","at":"2026-11-27T12:02:11.388709616Z"},{"id":"9784ec09-1d38-45bf-b574-d72851a28917","expression":"(5-8)*10","result":"-30","at":"2026-11-27T12:02:11.377726518Z"}]}
```

```sh
curl -i -b jar -X DELETE "$U/api/history"
# 204
```

```sh
curl "$U/api/analytics/summary"
# 200 {"totalCalculations":3813,"operations":[{"name":"plus","count":3808},{"name":"minus","count":5},{"name":"multiplication","count":2},{"name":"division","count":1},{"name":"negation","count":1},{"name":"percentage","count":1},{"name":"power","count":0},{"name":"sqrt","count":0}]}
```

```sh
curl "$U/api/analytics/operations/modulo"
# 404 {"error":{"code":"NOT_FOUND","message":"Unknown operator"},"requestId":"f37e0687e4b127d2df6e29f336bf64ed"}
```

```sh
curl "$U/api/status"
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

## Assumptions

These assumptions define a practical target for this technical assessment. Real capacity and latency depend on the deployment host and need load testing before production use.

| Topic | Assumption |
|---|---|
| Users | A web calculator for anyone who can reach the service. The API also allows a mobile client later. No personal account is needed. |
| Usage | Up to 1,000 daily users initially, with a possible growth target of 100,000 daily users if the deployment is scaled and measured accordingly. |
| Peak traffic | Design target of up to 500 API requests per second across the deployment; this is an estimate, not a measured capacity claim. |
| Latency | Aim for 200–300 ms or less for typical end-to-end requests under expected load. Measure p95 and p99 in the target environment. |
| Availability | The app should be available most of the time. A single-host Compose deployment is best effort; a restart may cause roughly 1–2 minutes of downtime. |
| Read/write mix | Reads (history and analytics queries) are expected to outnumber writes, but no fixed ratio is assumed until usage is measured. |
| History | A session is anonymous and temporary. Its history expires after 30 minutes of inactivity and a new page session starts with an empty history. |
| Analytics | Store aggregate operation counts only; do not persist user identity, expressions or results in Postgres. |

## Availability

The deployment uses two replicas for each app service, health checks, restart policies, startup ordering, graceful shutdown and Traefik load balancing. The gateway stops sending traffic to an unreachable replica after 500 ms and retries. Session is actively health checked because protected requests depend on it.

| If this is down | Effect |
|---|---|
| History or Analytics | Calculations work; their events are processed when the service returns, while retained events remain available. |
| `redis-events` | Calculations work, but events published during the outage are lost. |
| `redis-history` or Postgres | The corresponding service answers 503. |
| `redis-sessions` or Session | New and existing protected calculations cannot be authorized. |
| Traefik or the host | The whole application is unavailable. Traefik and the single instances of each store are single points of failure. |

## Technical Decisions

These notes explain the current choices and can be expanded with implementation details later.

- **Go and Gin:** Go is well suited to handling HTTP requests and concurrent connections, which are central to this application. Gin provides a lightweight HTTP framework. The project is intentionally small, so Gin is enough without adding a larger framework. Go was also recommended for the assessment.
- **REST API:** REST is a clear fit for this simple calculator. The browser can call it directly, and another client such as a phone app could use the same endpoints.
- **Four domain services:** I considered creating a microservice for each arithmetic operation, but that would add network calls and make a simple backend harder to operate and scale. The current split by responsibility keeps calculation, session, history and analytics concerns separate. If scientific or algebraic features are added later, the calculation domain can be extended or a new domain service can be introduced where it provides a real boundary.
- **Anonymous sessions:** A calculator should be as easy to use as a phone calculator. Requiring an account to perform basic arithmetic would add friction without helping the core use case. The session service gives each browser session temporary history without traditional user management. If accounts become necessary, the session flow can be extended with login and identity.
- **Redis for sessions and history:** Neither requires durable personal data. Redis keeps the temporary session state and calculation history, with a 30-minute sliding TTL so inactive sessions expire and storage is reclaimed. History is also capped at 50 entries. This matches the expected behavior: history is available while using the calculator and does not become a permanent user record.
- **PostgreSQL for analytics:** Postgres stores a small set of aggregate metrics, such as total calculations and counts by operator. These metrics can show which features are used and inform future calculator capabilities. The database is not needed to calculate expressions, and protecting anonymous aggregate counts with a user login or JWT is outside this assessment's scope. This keeps the basic calculator simple; authentication can be added if the analytics data later requires it.
- **Events for analytics and history:** The calculation service publishes successful calculations to a Redis Stream. History and Analytics consume the events independently, so the calculation request does not need to wait for downstream writes. The current design is intentionally modest; an outbox or more durable messaging system may be appropriate if losing events during a Redis outage becomes unacceptable.
- **Traefik, Docker and Compose:** Docker Compose runs the services together for a repeatable local setup. Traefik provides the API gateway, route rules and load balancing as part of that stack. Nginx could also serve as a gateway, but Traefik keeps routing and service discovery alongside the Compose configuration. Each data store is isolated on a private network with only its dependent services. Traefik reads Docker metadata through a read-only socket proxy.
- **React and TypeScript:** The frontend uses React and TypeScript as required by the assessment and serves the calculator as a web application.
- **Decimal arithmetic and parser:** `shopspring/decimal` avoids common floating-point surprises such as `0.1 + 0.2`. Division keeps 20 decimal places, or 20 significant digits below 1. Whole powers are exact; `√` and fractional powers use float64. A handwritten parser provides operator precedence and useful error positions without using `eval`.
- **Caching and TTL:** The API does not cache calculation results because evaluating a short expression is cheaper than looking up a cached response. API responses use `no-store`; hashed static assets can be cached for a year. Session and history TTLs are 30 minutes and slide forward with activity. The event stream is capped at about 200,000 entries, while deduplication ids are retained for 7 days. Memory is capped per container: Go services at 128 MB, web and socket proxy at 64 MB, session and history Redis at 256 MB, Traefik and Postgres at 512 MB, and event Redis at 1 GB.
- **Monitoring and redundancy:** The two app replicas, health endpoints and JSON logs provide basic resilience and visibility for this assessment. Docker retains up to three 10 MB log files per container. The single host, Traefik instance and single instances of Redis and Postgres remain failure points. Production uptime would need monitored deployment infrastructure and redundant gateway and data stores.

## Repository

| Path | Contents |
|---|---|
| `libs/httpkit/` | Shared errors, router, decoding, health and server code |
| `services/<name>/` | Each service's server, domain, service, store, consumer, HTTP handlers and OpenAPI spec |
| `services/Dockerfile` | Shared image build for any Go service |
| `web/` | React app, calculator rules, API client, components and hooks |
| `compose.yaml` | Full local stack and routing configuration |
| `scripts/smoke.sh` | End-to-end checks against a running stack |

### Testing

Needs Go 1.26, Node 24 and Docker (store tests start real Redis and Postgres containers).

| Command | Does |
|---|---|
| `make test` | Go tests with `-race` in every module, then the web tests |
| `make lint` | gofmt, go vet, ESLint, tsc |
| `make coverage` | `coverage/go.html` and `web/coverage/index.html` (about 87% of Go statements, 99% of the web app) |
| `make smoke` | Builds and starts the stack (set `HTTP_PORT` if needed), then checks routes, sessions, history, exact counts across an outage, headers, replica failover, rate limit |
| `go test ./internal/domain -run '^$' -fuzz=FuzzEvaluate -fuzztime=60s` (in `services/calculation`) | Fuzzes the parser |

Stories were built test first. CI runs lint, tests with coverage and the smoke script on pushes to `main` and on pull requests.

### Known limitations

- An event that cannot be published (when `redis-events` is down) is not retried; history and counts may miss it.
- A consumer that falls behind by more than about 200,000 events loses the oldest retained events.
- Two tabs share one cookie: opening a second tab moves both to the new session.
- Very small numbers can be refused as too large, for example `(1/3)^60` (the 1000-digit limit counts decimal places) or `√(0.1^400)` (roots and fractional powers cannot work below about 2.2e−308).
- The app is served over plain HTTP; HTTPS termination and user accounts are out of scope.
- The event stream holds session ids and expressions until newer events push them out.
- The Redis stores have no passwords; they rely on private networks. The Docker socket proxy refuses changes, but Traefik can still read container settings, passwords included.
- `/api/status` asks one replica of each service per check.
- The API documentation lists health paths as the service serves them (`/healthz`), not their gateway paths.
