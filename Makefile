MODULES := libs/httpkit services/calculation services/session services/history services/analytics

.PHONY: test coverage lint up down smoke

# go test ./... does not span workspace modules, so each one is visited.
test: web/node_modules
	@for m in $(MODULES); do echo "== $$m"; (cd $$m && go test -race ./...) || exit 1; done
	cd web && npx vitest --run --passWithNoTests

# shortcut: Go profiles only, one per module; add web coverage and merging when there is code to cover.
coverage:
	@mkdir -p coverage
	@for m in $(MODULES); do (cd $$m && go test -race -coverprofile=$(CURDIR)/coverage/$$(basename $$m).out ./...) || exit 1; done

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
