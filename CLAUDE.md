# Microservices Calculator

Technical assessment: React SPA, Traefik, four Go/Gin services, Redis and Postgres on Docker Compose.

## Working rules
- Implement the stories in `docs/superpowers/plans/2026-11-26-calculator-backlog.md` in order, one at a time, strict TDD. GitHub issue numbers are story number + 1.
- **Never push before the user has reviewed.** Leave changes uncommitted; commit, push and close the issue only after approval.
- Report every file added, edited or deleted.
- **Do not edit `README.md` until the full page works.** This overrides the "README updated" item of the Definition of Done.
- Keep this file up to date after each story.
- After a frontend story, give the browser link and how to test it; give curl and Postman calls for any API.

## Commands
| Command | Does |
|---|---|
| `make test` | Go tests with `-race` in every module, then Vitest |
| `make lint` | gofmt, go vet, ESLint, tsc |
| `HTTP_PORT=18080 make smoke` | Builds and starts the stack, checks health, routes and replica failover; leaves it running |
| `docker compose down` | Stops the stack |

## Layout
- `libs/httpkit`: error envelope and code-to-status table, router (request ID, JSON log, recovery), strict JSON decoding, `/healthz` and `/readyz`, server timeouts, shutdown, `-healthcheck`.
- `services/{calculation,session,history,analytics}`: `cmd/server` wires each service; `internal/` packages are still empty.
- `web/src`: `calculator/` pure key mapping and reducer, `hooks/useKeyboard`, `components/`.
- `compose.yaml`: Traefik routing is in labels; health routers need a higher priority than path-prefix routers.

## Conventions
- Errors: `{"error":{"code","message","position?"},"requestId"}`. A new code needs a status in `libs/httpkit/errors.go`; unlisted codes answer 500.
- Readiness checks only a service's critical dependency; container healthchecks probe liveness.
- Calculator logic stays pure and outside components.

## Status
| Story | State |
|---|---|
| S0 to S3 | Pushed, issues closed |
| S4 enter a number | Committed locally by the user, not pushed, #5 open |
| S5 operators | Next |
| S6 Backspace, AC, Esc | Not started; Backspace does nothing yet |
