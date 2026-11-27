# Microservices Calculator Backlog

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans. Stories are implemented **strictly in order**, one at a time.

**Goal:** A phone-style calculator (React SPA) behind Traefik, backed by four Go services, with exact usage analytics.

**Architecture:** Calculation, Session, History and Analytics services (Go + Gin). Traefik routes and authenticates with ForwardAuth. Calculation publishes to a Redis Stream that History and Analytics consume.

**Tech Stack:** Go 1.26, Gin, shopspring/decimal, Redis, PostgreSQL, Traefik, Docker Compose, Vite + React + TypeScript, Vitest, testcontainers-go.

**Spec:** the approved Phase 2 plan (locked decisions, repo structure). This backlog supersedes its story text where they differ (see "Changes from the approved plan").

## Global Constraints
- Strict TDD: red commit → green commit → optional refactor. Commits reference the issue; the last one says `Closes #N`.
- Error envelope everywhere: `{"error":{"code","message","position?"},"requestId"}`. 400 syntax/format, 413, 415, 422 maths, 401 session, 404/405, 500 panic, 503 dependency.
- Results are JSON strings. Expression ≤ 256 chars, parenthesis depth ≤ 32, number entry ≤ 16 digits, history ≤ 50 entries, session TTL 30 min sliding.
- Analytics names: `plus, minus, multiplication, division, power, sqrt, percentage, negation`. Every occurrence counts; calculations +1 per successful "=".
- One origin, no CORS, no personal data in analytics.

**Definition of Done (every story):** tests seen failing, then passing (`go test -race ./...`, `vitest --run`) · `make lint` clean · coverage of touched packages not lower · OpenAPI and README updated if behaviour changed · stack healthy and checked through Traefik (from S3) · issue checkboxes ticked, `status:done`, closed with a result comment.

## Review Focus
1. Enter pressed while a keypad button has focus → one "=", not a button click plus "=" (S8).
2. Reply to "=" arrives after AC or new typing → stale result is discarded (S9).
3. `10%%`, `%5`, `√` with no operand → 400 `UNEXPECTED_TOKEN`/`INCOMPLETE_EXPRESSION`, never a panic (S14).
4. Numpad decimal key emits `,` on some locales → treated as `.` (S4).
5. A result of negative zero (`0×−1`) → shows `0` (S15).

---

## Backlog

Each story: statement, **AC** (acceptance criteria), **Tests** (write first). `←` = depends on.

### M0 Scaffold
- [ ] **S0** As a developer, I want to have an empty scaffold of the whole architecture for starting every story from the same buildable base.
  - AC: repo tree, 5 Go modules in `go.work`, blank web app, Compose, Dockerfiles, OpenAPI stubs, Makefile, README skeleton.
  - Tests: all modules build; `make test`, `make lint`, `npm run build`, `docker compose config` exit 0.

### M1 Platform
- [ ] **S1** As an API consumer, I want to receive the same safe error format from every service for handling failures reliably. ← S0
  - AC: `libs/httpkit` with error envelope, code→status table, panic recovery, request ID, JSON logging, strict JSON decoding.
  - Tests: each code → status; unknown error → 500 `INTERNAL` without internal text; panic → 500 and server keeps serving; 404/405 envelopes; `X-Request-ID` reused or generated; malformed, unknown field, wrong type, >1 MB, wrong content type rejected.
- [ ] **S2** As an operator, I want to query the liveness and readiness of each service for detecting failures. ← S1
  - AC: `/healthz`, `/readyz`, `-healthcheck` flag, graceful shutdown, server timeouts.
  - Tests: healthz 200; readyz 200 / 503 with fake ping; flag exit codes.
- [ ] **S3** As an operator, I want to start the whole system with one command behind a single gateway for running and verifying it easily. ← S2
  - AC: Traefik routers, 2 replicas per service, healthchecks, `depends_on: service_healthy`, restart policies.
  - Tests: smoke script: all healthy; every `/api/<svc>/healthz` 200; still 200 with one replica stopped.

### M2 Calculator input (frontend)
- [ ] **S4** As a calculator user, I want to enter a number by button or keyboard for giving the calculator my values. ← S0
  - AC: digits append; no leading zeros; `.` first → `0.`; one `.` per number; 16-digit cap; `,` and `.` behave identically; other keys and paste do nothing.
  - Tests: `0,5`→`5`; `00`→`0`; `.`→`0.`; `1..2`→`1.2`; 17th digit ignored; `,`→`.`; letters ignored; buttons and keys give identical state.
- [ ] **S5** As a calculator user, I want to enter operators and negative numbers for building a calculation. ← S4
  - AC: new binary operator replaces the previous one; unary `−` at start and after `(`, `×`, `÷`; `5−.` → `5−0.`; display `×÷`, sent as `*` `/`.
  - Tests: `5+×`→`5×`; `−5`; `5×−3`; `×` on empty ignored; `−−` not stacked; serializer output.
- [ ] **S6** As a calculator user, I want to delete the last input or clear everything for correcting mistakes. ← S5
  - AC: ⌫/Backspace removes last character or operator; AC/Esc resets; any key after an error clears it.
  - Tests: delete digit, operator, `0.`, on empty; AC from every mode.
- [ ] **S7** As a calculator user, I want to type parentheses for controlling the order of operations. ← S6
  - AC: `(` blocked after a number or `)`; `)` only when one is open and follows a number or `)`; `()` blocked; open count visible.
  - Tests: each blocked and allowed case; nesting depth 32 cap; backspace restores the count.
- [ ] **S8** As a calculator user, I want to be told when my operation is incomplete for fixing it before it is sent. ← S7
  - AC: `5×` + `=` → "Incomplete operation", no request; lone number (incl. `−5`) + `=` does nothing; Enter on a focused button acts once.
  - Tests: fetch spy not called; focused-button Enter yields a single `=`.

### M3 Evaluation
- [ ] **S9** As a calculator user, I want to compute `+ − × ÷` with correct precedence and decimals for getting exact answers. ← S3, S8
  - AC: `POST /api/calculations {"expression"}` → `200 {id,expression,result}`; UI shows result; `=` ignored while in flight; stale replies discarded.
  - Tests: precedence, left associativity, `0.1+0.2`=`0.3`, unary minus, `5-0.`=`5`; handler contract (UUID, string result); double submit sends once; AC during flight ignores reply.
- [ ] **S10** As an API consumer, I want to get a precise 4xx error for malformed requests for fixing my call, without ever crashing the service. ← S9
  - AC: correct status, code and position for every bad input.
  - Tests: `cheese`, `.`, `5**3`, `5 +`, empty, `{"expression":5}`, `{}`, unknown field, bad JSON, 257 chars, wrong content type; `go test -fuzz` on the parser finds no panic.
- [ ] **S11** As a calculator user, I want to see "Cannot divide by zero" for understanding why there is no result. ← S10
  - AC: 422 `DIVISION_BY_ZERO`; next key clears.
  - Tests: `5/0`, `1/(2-2)`, `0/0`; UI message.
- [ ] **S12** As a calculator user, I want to evaluate expressions with parentheses for solving grouped calculations. ← S11
  - AC: `(5-8)*10`=`-30`; frontend closes open `(` on `=`; API rejects unbalanced and depth 33.
  - Tests: nesting, auto-close, `UNBALANCED_PARENS`, depth limit.
- [ ] **S13** As a calculator user, I want to continue from a result and recover from failures for working without retyping. ← S12
  - AC: operator after result continues; digit starts fresh; repeated `=` no-op; friendly message per API code; network/503 → "Service unavailable", expression kept.
  - Tests: reducer transitions; unknown code → generic message; offline retry.
- [ ] **S14** As a calculator user, I want to use power, square root and percentage for solving common scientific and everyday calculations. ← S13
  - AC: right-associative `^`; `√`; phone percent: as the whole right term of `+`/`−` it is a share of the left side, otherwise `b/100`.
  - Tests: `2^3^2`=`512`; `√9`=`3`; `√-4` 422 `NEGATIVE_SQRT`; `50+10%`=`55`; `50-10%`=`45`; `50*10%`=`5`; `50+10%*2`=`50.2`; `10%`=`0.1`; `(50+10%)*2`=`110`; `0^-1` 422; `10%%`, `%5`, `√` → 400.
- [ ] **S15** As a calculator user, I want to get a readable answer or a clear limit message for very large or long numbers for trusting the display. ← S14
  - AC: 422 `RESULT_TOO_LARGE`; huge exponents rejected fast; exponent notation and shrinking font; `-0` shows `0`.
  - Tests: `9^9^9` returns under 1 s; format table; negative zero.

### M4 Sessions
- [ ] **S16** As a calculator user, I want to get an anonymous session automatically for using the calculator without registering. ← S15
  - AC: `POST /api/sessions` → 201 + `HttpOnly; SameSite=Strict; Path=/; Secure`, no Max-Age; 128-bit random ID; Redis 30 min TTL; created once per page load.
  - Tests: fake-store service tests; testcontainers TTL; cookie flags; single call under React StrictMode; Redis down → 503.
- [ ] **S17** As an operator, I want to admit only requests with a live session for protecting the calculation and history routes. ← S16
  - AC: ForwardAuth `/auth` (not publicly routed) → `X-Session-ID`, TTL refreshed; client-sent `X-Session-ID` is overwritten; UI renews and retries once on 401.
  - Tests: valid, missing, expired; spoofed header; one retry only; curl without cookie → 401.

### M5 History
- [ ] **S18** As a product owner, I want to have every successful calculation published as an event for updating history and metrics without slowing the user. ← S17
  - AC: `XADD calculations.completed {id,sessionId,expression,result,operators,at}`; only successes; publish failure is logged and the result still returned within a short timeout.
  - Tests: counts for `-5-2-1` (negation 1, minus 2), `5-3-1` (minus 2), `(5-8)*10`, `50+10%`; failing and hanging publisher; testcontainers read-back.
- [ ] **S19** As a calculator user, I want to see the calculations of my current session for reusing earlier results. ← S18
  - AC: consumer stores newest first, max 50, session TTL; `GET /api/history` only for own session; panel entry reuses result.
  - Tests: LTRIM and TTL; redelivery adds once (dedupe and push atomic); other session sees nothing; empty history.
- [ ] **S20** As a calculator user, I want to clear my history for starting clean. ← S19
  - AC: `DELETE /api/history` → 204; panel empties.
  - Tests: only own list deleted; deleting empty history is 204.

### M6 Analytics
- [ ] **S21** As a product owner, I want to have each calculation counted exactly once under heavy concurrency for trusting the metrics. ← S18
  - AC: tables `calculations`, `operations`, `processed_calculations`; one transaction; dedupe insert first; operator upsert sorted by name.
  - Tests: single record; 1,000 distinct IDs → exact totals; 1,000 same ID → +1; opposite operator orders → no deadlock; forced mid-transaction failure → no change.
- [ ] **S22** As a product owner, I want to keep counts exact through restarts and outages for not losing or doubling data. ← S21
  - AC: consumer group created with `MKSTREAM` from ID 0; XACK after commit; `XAUTOCLAIM` pending; malformed event logged and acked.
  - Tests: crash before XACK → counted once; N calculations while down → all counted; poison message does not block.
- [ ] **S23** As a product owner, I want to query totals and operator usage for knowing what is used most and least. ← S22
  - AC: `GET /api/analytics/summary` sorted desc, all 8 names including zeros; `GET /api/analytics/operations/{name}`; unknown name 404.
  - Tests: order and ties; empty database; schema has no session or user column.
- [ ] **S24** As an API consumer, I want to browse the API docs and see system status for integrating and diagnosing. ← S23
  - AC: Swagger UI at `/docs` for the 4 specs; `GET /api/status` aggregates readiness with 1 s timeout.
  - Tests: one fake service down or slow → `down`, overall 200; handler responses validate against OpenAPI.

### M7 Hardening and delivery
- [ ] **S25** As an operator, I want to limit abuse and expire stale data for keeping the system safe and small. ← S24
  - AC: Traefik rate limit and security headers; nginx cache headers; `/api/*` `no-store`; dedupe rows older than 7 days pruned.
  - Tests: burst → 429; header checks; prune keeps recent rows.
- [ ] **S26** As a developer, I want to run tests, lint and coverage with one command for proving quality. ← S25
  - AC: `make coverage` → `coverage/go.html` and `web/coverage/`; GitHub Actions runs `make lint test`.
  - Tests: clean-clone run succeeds; reports exist.
- [ ] **S27** As a reviewer, I want to follow a README with setup, real API examples and design decisions for evaluating the project quickly. ← S26
  - AC: real curl output (success, 400, 422, 401, history, summary, status), decisions, caching/TTL, assumptions, SPOF note, coverage, upgrades.
  - Tests: every command in the README run on a clean clone.

---

## Changes from the approved plan (confirmed)
| Story | Change | Why |
|---|---|---|
| S4 | `,` accepted as decimal point | Locale numpads emit `,` |
| S14 | `50+10%*2` = `50.2` defined | The percent rule was ambiguous inside a product |
| S19 | History dedupe and push in one Lua script | `SET NX` then `LPUSH` can lose an entry on a crash between them |
| S22 | Group starts at ID 0; poison messages acked; `redis-events` uses AOF | Otherwise events are lost before first start or on Redis restart |
| S22 | Documented limit: stream `MAXLEN ~10000` | Longer outages than 10,000 calculations drop events |
| S23 | Summary always lists all 8 operators | "Least used" must include never-used ones |

## Execution
Per story: when it starts, its files, interfaces and failing tests are detailed, then implemented. Progress is tracked in the GitHub issues.

## Issues
| Story | Issue |
|---|---|
| S0 | #1 |
| S1 | #2 |
| S2 | #3 |
| S3 | #4 |
| S4 | #5 |
| S5 | #6 |
| S6 | #7 |
| S7 | #8 |
| S8 | #9 |
| S9 | #10 |
| S10 | #11 |
| S11 | #12 |
| S12 | #13 |
| S13 | #14 |
| S14 | #15 |
| S15 | #16 |
| S16 | #17 |
| S17 | #18 |
| S18 | #19 |
| S19 | #20 |
| S20 | #21 |
| S21 | #22 |
| S22 | #23 |
| S23 | #24 |
| S24 | #25 |
| S25 | #26 |
| S26 | #27 |
| S27 | #28 |
