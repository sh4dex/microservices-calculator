# Microservices Calculator

Technical assessment by Tomás Orza for Sezzle: a phone-style calculator with a React SPA, Traefik, four Go/Gin services, Redis and Postgres, run with Docker Compose.

> Status: platform only (shared HTTP plumbing, health endpoints, gateway routing); number entry in the web app, no calculations yet. Sections marked TODO are unfinished.

## Architecture

The target design:

```mermaid
flowchart LR
    B[Browser] --> T[Traefik]
    T -->|"/"| W["web (React SPA, nginx)"]
    T -->|"/api/calculations"| C[Calculation]
    T -->|"/api/sessions"| S[Session]
    T -->|"/api/history"| H[History]
    T -->|"/api/analytics, /api/status, /docs"| A[Analytics]
    T -.->|"ForwardAuth /auth (calculations, history)"| S
    S --> RS[(redis-sessions)]
    C -->|"XADD calculations.completed"| RE[("redis-events (Stream, AOF)")]
    RE -->|"consumer group: history"| H
    RE -->|"consumer group: analytics"| A
    H --> RH[(redis-history)]
    A --> PG[(Postgres)]
```

Backlog and progress: [GitHub issues](https://github.com/sh4dex/microservices-calculator/issues).

## Setup

Prerequisites: Docker with Compose v2.

```sh
docker compose up -d --build --wait   # or: make up
curl http://localhost/api/calculations/healthz
```

The app is at `http://localhost`. If port 80 is taken, set `HTTP_PORT`, for example `HTTP_PORT=8088`.

`make smoke` starts the stack and checks that every container is healthy, every route reaches its target and each service keeps answering with one replica stopped. It leaves the stack running.

| Gateway path | Target |
|---|---|
| `/api/calculations`, `/api/sessions`, `/api/history` | Calculation, Session, History |
| `/api/analytics`, `/api/status`, `/docs` | Analytics |
| `/api/<name>/healthz` (`calculations`, `sessions`, `history`, `analytics`) | Liveness of that service; `/readyz` is not public |
| everything else | web app |

### Using the calculator

Only number entry works so far. Digits and the decimal point can be typed or clicked; `,` counts as `.`. A number has no leading zeros, one decimal point and at most 16 digits. Other keys and pasting do nothing.

The Calculation, Session, History, Analytics and web containers run two replicas each. Traefik retries a request that could not connect to a replica. Redis, Postgres, Traefik and the host are single points of failure.

## API Examples

### Health

Each service listens on `PORT` (default 8080).

| Endpoint | Meaning |
|---|---|
| `GET /healthz` | The process serves requests |
| `GET /readyz` | Its critical dependency answers within 1 s, otherwise 503 `DEPENDENCY_UNAVAILABLE` |

| Service | Readiness depends on | Variable |
|---|---|---|
| Calculation | nothing (it keeps computing if events are down) | |
| Session | redis-sessions | `REDIS_URL` |
| History | redis-history | `REDIS_URL` |
| Analytics | Postgres | `DATABASE_URL` |

`server -healthcheck` probes `/healthz` and exits 0 or 1, for container healthchecks without a shell. On SIGTERM a service finishes in-flight requests (10 s limit).

### Error format

Every service answers errors with the same body (implemented in `libs/httpkit`). `position` appears only when the error points into the input. The `X-Request-ID` header is echoed, or generated when missing or unsafe.

```json
{"error":{"code":"UNEXPECTED_TOKEN","message":"Unexpected )","position":4},"requestId":"..."}
```

| Status | Codes |
|---|---|
| 400 | `INVALID_JSON`, `INVALID_FIELD`, `UNEXPECTED_TOKEN`, `UNBALANCED_PARENS`, `INCOMPLETE_EXPRESSION` |
| 401 | `SESSION_EXPIRED` |
| 404 / 405 | `NOT_FOUND` / `METHOD_NOT_ALLOWED` |
| 413 / 415 | `PAYLOAD_TOO_LARGE` (1 MB) / `UNSUPPORTED_MEDIA_TYPE` |
| 422 | `DIVISION_BY_ZERO`, `NEGATIVE_SQRT`, `RESULT_TOO_LARGE` |
| 500 | `INTERNAL` (no internal detail in the body) |
| 503 | `DEPENDENCY_UNAVAILABLE` |

TODO: curl examples copied from the running stack.

## Technical Decisions

These are the agreed design decisions; only the shared error format and middleware are implemented so far.

| Topic | Decision |
|---|---|
| Numbers | `shopspring/decimal`, division precision 20; `√` and fractional `^` go through float64 and back |
| Parser | Tokenizer → recursive-descent (precedence climbing) → AST → evaluator; max 256 chars, depth 32 |
| Operator registry | One map `symbol → {name, arity, precedence, fn}`; also the source of analytics names |
| Analytics names | `plus, minus, multiplication, division, power, sqrt, percentage, negation`; parentheses are not counted |
| Counting | **Count every occurrence**. `5-3-1` → minus +2. `-5-2-1` → negation +1, minus +2. Calculations +1 per successful "=" |
| Percent | **Phone style**. `a + b%` = a + a·b/100 (same for −). `a × b%` / `a ÷ b%` = b/100. A lone `b%` = b/100 |
| "=" rules | Auto-close open "(" on "="; repeated "=" is a no-op; "=" on a lone number does nothing (no API call); "=" ignored while a request is in flight |
| Error envelope | `{"error":{"code","message","position?"},"requestId"}`; 400 syntax/format, 413, 415, 422 maths, 401 session, 404/405, 500 recovered panic, 503 dependency |
| Go errors | Domain `type Error{Code,Pos}` + sentinels, wrapped with `%w`; a single `httpkit.WriteError` uses `errors.As` → status table; `gin.New()` + `gin.CustomRecovery` |
| JSON decoding | `json.Decoder` + `DisallowUnknownFields` + `http.MaxBytesReader` (not Gin binding) |
| Session | SPA calls `POST /api/sessions` on every load; cookie `HttpOnly; SameSite=Strict; Path=/; Secure`, no Max-Age; 128-bit crypto/rand ID; Redis 30 min sliding TTL |
| Auth at gateway | Traefik ForwardAuth → Session `/auth`, returns `X-Session-ID`, refreshes TTL; on calc + history routes |
| Delivery | Calculation does `XADD calculations.completed` (MAXLEN ~10000) to `redis-events`; History and Analytics read with their own consumer groups and `XACK` after commit; `XAUTOCLAIM` reclaims pending messages |
| Analytics exactness | One tx: insert into `processed_calculations` ON CONFLICT DO NOTHING → if duplicate, stop → `calculations` +1 → one multi-row `operations` upsert **sorted by name**; prune dedupe rows older than 7 days |
| History | Redis list `history:{sid}`: LPUSH, LTRIM 50, EXPIRE = session TTL |
| Caching | None except static assets (hashed files immutable, `index.html` no-cache); `/api/*` no-store |
| CORS | None: one origin (`/` → web, `/api/*` → services); Vite dev proxy |
| Frontend | Vite + React + TS; pure reducer + `useReducer`; display is not an `<input>`; window keydown whitelist |
| Logging / IDs | `log/slog` JSON; `X-Request-ID` middleware (reuse incoming or generate) |
| Docs / health | Hand-written `openapi.yaml` per service; Analytics serves Swagger UI + `/api/status` aggregate; every service has `/healthz` + `/readyz`; binary `-healthcheck` flag for distroless |
| Availability | `replicas: 2` for stateless services, restart policies, healthchecks + `service_healthy`, graceful shutdown; Redis/PG single instance (documented SPOF) |
| Tests | Table-driven Go, httptest + fakes, testcontainers-go for Redis/PG, `-race`; Vitest + RTL + user-event; 1 Playwright smoke (optional) |
| Cut / deferred | Statistics & Algebra modules, Prometheus/Grafana, k8s, Pact, Redux/XState, Sentinel, sharded counters (named in the README as upgrades) |

## Caching and TTL

Planned:

| Data | Policy |
|---|---|
| Hashed static assets | Immutable |
| `index.html` | `no-cache` |
| `/api/*` responses | `no-store` |
| Session | 30 min sliding TTL in Redis |
| History | Last 50 entries, expiring with the session TTL |
| Analytics dedupe rows | Pruned after 7 days |

TODO: confirm once implemented.

## Assumptions

Draft, to be confirmed:

| Topic | Assumption |
|---|---|
| Concurrency | About 100 concurrent users |
| Load | 50 requests per second at peak |
| Latency | p95 under 100 ms for "=" |
| Availability | Best-effort uptime on a single host |
| History retention | 30 minute session |
| Analytics retention | Aggregate analytics kept forever |
| Personal data | No PII |

## Testing

`make test` runs the Go tests of every module and the web tests; `make lint` runs gofmt, go vet, ESLint and tsc.

TODO: test strategy and coverage instructions.

## Out of scope / Upgrades

- Statistics and Algebra modules
- Prometheus and Grafana
- Kubernetes
- Pact contract tests
- Redux or XState
- Redis Sentinel
- Sharded counters

TODO: reasoning for each, and the single-instance Redis/Postgres limitation.
