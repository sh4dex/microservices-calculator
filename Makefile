MODULES := libs/httpkit services/calculation services/session services/history services/analytics

.PHONY: test coverage lint up down smoke

# go test ./... does not span workspace modules, so each one is visited.
test: web/node_modules
	@for m in $(MODULES); do echo "== $$m"; (cd $$m && go test -race ./...) || exit 1; done
	cd web && npx vitest --run --passWithNoTests

# Reports: coverage/go.html for the Go modules together, web/coverage/index.html for the web app.
# The merged profile takes only this run's modules, so files left from earlier runs do not count.
coverage: web/node_modules
	@mkdir -p coverage
	@for m in $(MODULES); do echo "== $$m"; (cd $$m && go test -race -coverprofile=$(CURDIR)/coverage/$$(basename $$m).out ./...) || exit 1; done
	@{ echo "mode: atomic"; for m in $(MODULES); do tail -n +2 coverage/$$(basename $$m).out; done; } > coverage/go.profile
	go tool cover -html=coverage/go.profile -o coverage/go.html
	@go tool cover -func=coverage/go.profile | tail -n 1
	cd web && npx vitest --run --coverage

lint: web/node_modules
	@out="$$(gofmt -l libs services)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
	@for m in $(MODULES); do (cd $$m && go vet ./...) || exit 1; done
	cd web && npm run lint && npx tsc -b

up:
	docker compose up -d --build

down:
	docker compose down

web/node_modules: web/package.json web/package-lock.json
	cd web && npm ci
	@touch $@

smoke:
	./scripts/smoke.sh
