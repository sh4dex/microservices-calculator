# Microservices Calculator

Technical assessment: React SPA, Traefik, four Go/Gin services, Redis and Postgres on Docker Compose.

## Principles (inspired by Extreme Programming)
Vertical user stories, acceptance criteria, test-first, pair programming, simple design.

- **Don't invent.** Ask for missing information; do not fill it in.
- **The simplest thing that works.** No abstractions "for the future".
- **Slice vertically and small.** Stories cross every layer; a step is one test and about 50 lines.
- **Suggest, don't decide.** Patterns, refactors and commits are the user's call.
- **Explicit checkpoints.** Every phase ends waiting for the user's approval.

## Working rules
- "Vertical" means each story works end to end for the user, touching only the layers it needs. The backlog stays as written (S4 to S8 are frontend only).
- Implement the stories in `docs/superpowers/plans/2026-11-26-calculator-backlog.md` in order, one at a time, strict TDD. GitHub issue numbers are story number + 1.
- **Never push before the user has reviewed.** Leave changes uncommitted; commit, push and close the issue only after approval.
- Report every file added, edited or deleted.
- `README.md` is final as of S27: update it when behaviour, setup or limits change.
- Keep this file up to date after each story.
- After a frontend story, give the browser link and how to test it; give curl and Postman calls for any API.

## Commands
| Command | Does |
|---|---|
| `make test` | Go tests with `-race` in every module, then Vitest. Session store tests need Docker (testcontainers) |
| `make lint` | gofmt, go vet, ESLint, tsc |
| `make coverage` | `coverage/go.html` (all Go modules) and `web/coverage/index.html`; CI (`.github/workflows/ci.yml`) runs lint, coverage (which runs the tests), smoke |
| `HTTP_PORT=18080 make smoke` | Builds and starts the stack, checks health, routes and replica failover; leaves it running |
| `docker compose down` | Stops the stack |
| `go test ./internal/domain -run '^$' -fuzz=FuzzEvaluate -fuzztime=60s` (in `services/calculation`) | Fuzzes the parser |

## Test conventions
- Group by unit, then behaviour: nested `describe` in TypeScript; one `Test<Unit>` with nested `t.Run` in Go. Two or three levels at most.
- One behaviour per test. Names are present-tense statements ("shows ...", "rejects ...", "answers ...").
- Tables for repeated cases: `it.each` in TypeScript, a map of cases with `t.Run` in Go.
- Arrange, act, assert, separated by blank lines.
- No shared mutable state: tests must pass shuffled (`go test -shuffle=on`, `vitest --sequence.shuffle`).
- Shared Go helpers live in `helpers_test.go`; helpers used by one file stay in it.
- Web test files are split by behaviour (`<unit>.<behaviour>.test.ts`); helpers shared between them go in `*.test-helpers.ts`.
- Component tests check wiring and rendering; input rules are tested on the reducer.

## Layout
- `libs/httpkit`: error envelope and code-to-status table, router (request ID, JSON log, recovery), strict JSON decoding, `/healthz` and `/readyz`, `Unavailable` (the 503 for a failed dependency), server timeouts, shutdown, `-healthcheck`.
- `services/{calculation,session,history,analytics}`: `cmd/server` wires each service. Calculation has `internal/{domain,service,http,events}`, session `internal/{http,service,store}` (Redis), history also `consumer`; analytics `internal/{http,service,store,consumer}` (Postgres) and `migrations`.
- `web/src`: `calculator/` pure key mapping, reducer and serializer, `api/`, `hooks/useKeyboard`, `components/`. Animations are CSS only (`Calculator.css`), inside `prefers-reduced-motion: no-preference`.
- `img/` holds the README architecture diagrams.
- `services/Dockerfile` builds every Go service (`SERVICE` build argument; base pinned by digest).
- `compose.yaml`: every service uses the `logging` anchor (3 files of 10 MB) and has a `mem_limit`; each store shares an internal network with its users only; Traefik reads Docker through `docker-proxy`; Traefik routing is in labels; health routers need a higher priority than path-prefix routers.

## Conventions
- Errors: `{"error":{"code","message","position?"},"requestId"}`. A new code needs a status in `libs/httpkit/errors.go`; unlisted codes answer 500.
- Readiness checks only a service's critical dependency; container healthchecks probe liveness.
- Calculator logic stays pure and outside components.
- `/api/calculations` and `/api/history` need a live `session` cookie: Traefik ForwardAuth calls Session `/auth` through its own unpublished `internal` entrypoint (so it is balanced and retried; `/auth` is not public), which refreshes the 30 min TTL and sets `X-Session-ID`. Without it: 401 `SESSION_EXPIRED`. The web app renews the session and retries once.

## Input rules
- Keys: `*` and `x` type `×`, `/` types `÷`, `-` types `−`, `,` types `.`, `r` types `√`; `^` and `%` as is.
- A new `+`, `×` or `÷` replaces the previous operator. A trailing point is dropped before an operator.
- `−` after any operator opens `(−`. The parenthesis stays open; later operators go inside it. At the start it is a plain sign.
- Right after a sign (`(−` or a leading `−`): `+` replaces the sign; `×` and `÷` delete it; `−` does not stack.
- `+`, `×`, `÷` at the start are ignored. A typed `0` counts as a number (`0+`).
- One point and at most 16 digits per number; `.` without a number gives `0.`; no leading zeros.
- `(` is blocked after a digit, `.` or `)`; `)` needs an open parenthesis and follows a digit, `.` or `)`. Digits and `.` are ignored after `)`. At most 32 open (a negative number beyond that is ignored).
- Missing `)` are shown faded after the expression; they are not part of the state.
- `⌫`/Backspace undoes one key press: a `(−` added by a single minus goes as one (the reducer records it in `pairs`). `AC`/Esc clears.
- `=`/Enter on an expression ending in an operator, sign or `(` shows "Invalid format". The next key clears the message and applies to the kept expression. Enter never clicks the focused button.
- `=` closes missing `)` and sends the expression; a lone number does nothing. Ignored while in flight or on a result.
- Results show at most 16 significant digits, in exponent form from 1e+16 or below 1e−7; negative zero shows `0`. Continuing uses the full value. The type shrinks for long values.
- The result shows below the expression. After it, an operator continues from the result (a negative one in parentheses); a digit, `.` or `(` starts anew; Backspace clears; `)` and `=` do nothing.
- Failures show the service's message; network errors and 502/503/504 show "Service unavailable". The expression is kept and `=` retries.
- `^` is an operator like `×`. `√` goes before its number (not after a number, `)` or `%`); `−` after it opens `(−`; other operators are ignored there.
- `%` follows a number or `)`; after it only operators and `)` apply. After a result, `^` and `%` continue it and `√` starts anew.

## API
`POST /api/calculations {"expression"}` → 200 `{id,expression,result}` (result is a string). 1100 characters at most (room to continue from the longest result; analytics accepts operator counts up to the same). Accepts `+ - * / ^ √ % ( )` and spaces; division keeps 20 decimal places, or 20 significant digits when the quotient is below 1. Errors: `INCOMPLETE_EXPRESSION`, `UNEXPECTED_TOKEN`, `UNBALANCED_PARENS`, `NESTING_TOO_DEEP` (more than 32 parentheses) (400, with position except incomplete), `INVALID_FIELD` (400), `DIVISION_BY_ZERO`, `NEGATIVE_SQRT`, `UNDEFINED_RESULT`, `RESULT_TOO_LARGE` (422).
- `^` is right associative and binds before a sign (`-2^2` = -4). Whole powers are exact; results and single powers are limited to 1000 digits; fractional powers and `√` use float64, and answer `RESULT_TOO_LARGE` when a non-zero value falls below float64's normal range (about 2.2e−308). So does a quotient with more than 10,000 decimal places, and any operation whose number passes about 10,000 digits on the way (this bounds the CPU of one request).
- A bare `b%` right of `+`/`-` is that share of the left side; parenthesised, signed or elsewhere it is b/100.

`POST /api/sessions` (no body) → 201, empty body, cookie `session` (32 hex characters; `HttpOnly; Secure; SameSite=Strict; Path=/`, no Max-Age or Expires). Stored in Redis as `session:{id}` for 30 minutes. Redis down or silent for 2 s: 503 `DEPENDENCY_UNAVAILABLE`. The web app asks once per page load and ignores a failure.

## Events
Every successful calculation is appended to the Redis stream `calculations.completed` (`redis-events`, about 200,000 entries): `id, sessionId, expression, result, operators` (JSON name→count)`, at` (RFC 3339). Names: `plus, minus, multiplication, division, power, sqrt, percentage, negation`; a leading `+` and parentheses are not counted. Publishing waits 500 ms at most; a failure is logged, the event is lost and the user still gets the result.

## History
`GET /api/history` (session cookie) → `{"entries":[{id,expression,result,at}]}`, newest first, 50 at most, 30 min TTL restarted by writes and reads. The history service consumes the stream as group `history` (from the first event; XACK after storing; XAUTOCLAIM after 5 s; malformed events dropped; one Lua script dedupes and pushes). Variables: `REDIS_URL` (history), `EVENTS_REDIS_URL`. In the app the History button swaps the keypad for the list; choosing an entry inserts its result after an operator, `√` or `(`, otherwise replaces the expression. Enter activates the history controls.

`DELETE /api/history` → 204, also when empty; the panel's "Clear history" button needs no confirmation and keeps the list if it fails.

## Analytics
Postgres tables (created at startup from `services/analytics/migrations/001_init.sql`, under an advisory lock): `calculations` (one row), `operations` (name, count), `processed_calculations` (id, created_at). One transaction per calculation: claim the id, add 1, upsert the operators sorted by name. A repeated id counts nothing. No expression, result or session is stored. `service.ErrInvalid` marks what can never be recorded. The service consumes the stream as group `analytics` (from the first event; XACK after the commit; XAUTOCLAIM after 5 s; invalid events dropped and logged). Variables: `DATABASE_URL`, `EVENTS_REDIS_URL`. Events beyond about 200,000 unread are lost.

`GET /api/analytics/summary` → `{totalCalculations, operations:[{name,count}]}` with all eight, most used first, ties by name. `GET /api/analytics/operations/{name}` → `{name,count}`; unknown name 404. Public (no session); database down 503.

`GET /api/status` → `{status: up|degraded, services:[{name,status}]}`, always 200, 1 s per check (`STATUS_TARGETS`). Swagger UI at `/docs` (assets from unpkg, pinned with SRI) loads `/api/<name>/openapi.yaml`; each service serves its own embedded spec. Handler answers are checked against the specs (`libs/httpkit/spectest`).

## Gateway and retention
Public API routes use the `api` chain: 50 req/s per client (burst 100, then 429), `Cache-Control: no-store`, retry. All routes send nosniff, frame deny and no-referrer; the web app also a self-only CSP. nginx: `/assets/` immutable (missing → 404), the page `no-cache`. Analytics deletes counted ids older than 7 days at start and hourly.

## Status
| Story | State |
|---|---|
| S0 to S3 | Pushed, issues closed |
| S4 enter a number | Pushed, #5 closed |
| S5 operators | Pushed, #6 closed |
| S6 Backspace, AC, Esc | Pushed, #7 closed |
| S7 parentheses | Pushed, #8 closed |
| S8 `=` and incomplete operation | Pushed, #9 closed |
| S9 evaluate `+ − × ÷` (and parentheses) | Pushed, #10 closed |
| S10 precise API errors | Pushed, #11 closed |
| S11 division by zero | Pushed, #12 closed |
| S12 parentheses in the API | Pushed, #13 closed |
| S13 continue from a result, recover | Pushed, #14 closed |
| S14 power, square root, percent | Pushed, #15 closed |
| S15 limits and formatting | Pushed, #16 closed |
| S16 anonymous session | Pushed, #17 closed |
| S17 only live sessions calculate | Pushed, #18 closed |
| S18 publish calculation events | Pushed, #19 closed |
| S19 session history | Pushed, #20 closed |
| S20 clear history | Pushed, #21 closed |
| S21 exact analytics counting | Pushed, #22 closed |
| S22 analytics consumer | Pushed, #23 closed |
| S23 analytics queries | Pushed, #24 closed |
| S24 API docs and status | Pushed, #25 closed |
| S25 gateway hardening | Pushed, #26 closed |
| S26 coverage and CI | Pushed, #27 closed |
| S27 README | Pushed, #28 closed. Backlog complete |
