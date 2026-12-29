.PHONY: frontend-install frontend-serve frontend-build frontend-build-demo screenshot frontend-lint frontend-format frontend-format-check frontend-typecheck frontend-test-unit l10n-read l10n-write backend-build backend-run backend-test backend-lint backend-format backend-tidy format docker-up docker-down e2e-install e2e docs docs-serve-prod docs-clean

# --- Frontend ---

frontend-install:
	cd frontend && pnpm install

frontend-serve:
	cd frontend && pnpm serve

frontend-build:
	cd frontend && pnpm build

# The app of docker-compose.demo.yml, which renders the button in the local stack.
frontend-build-demo:
	cd frontend/packages/demo-app && pnpm build

frontend-lint:
	cd frontend && pnpm lint

frontend-format:
	cd frontend && pnpm format:write

frontend-format-check:
	cd frontend && pnpm format:check

frontend-typecheck:
	cd frontend && pnpm check:types

frontend-test-unit:
	cd frontend && pnpm test:unit --watch=false

# Collects the texts of the web extension in frontend/l10n/locale, with their translations. Needs gettext.
l10n-read:
	cd frontend && pnpm l10n:read

# Compiles the translations into frontend/l10n/translations.json.
l10n-write:
	cd frontend && pnpm l10n:write

# --- Backend ---
# Delegates to backend/Makefile, keeps the Go module self-contained
# under backend/.

backend-build:
	$(MAKE) -C backend build

backend-run:
	$(MAKE) -C backend run

backend-test:
	$(MAKE) -C backend test

backend-lint:
	$(MAKE) -C backend lint

backend-format:
	$(MAKE) -C backend format

backend-tidy:
	$(MAKE) -C backend tidy

# --- All ---

format:
	$(MAKE) frontend-format
	$(MAKE) backend-format

# --- Docker ---
# STACK=stable runs the oldest OpenCloud we support, STACK=next its daily build with OpenCloud Web
# from source.

STACK ?= stable
ifeq ($(STACK),next)
export COMPOSE_FILE := $(shell sed -n 's/^COMPOSE_FILE=//p' .env | tail -1):docker-compose.next.yml
endif

docker-up: frontend-install frontend-build frontend-build-demo
	$(MAKE) -C backend build-linux-$$(go env GOARCH)
	$(if $(filter next,$(STACK)),dev/build-web.sh)
	docker compose up -d --build

docker-down:
	docker compose down

# --- E2E tests ---
# Run against the stack from docker-up.

e2e-install:
	cd tests/e2e && pnpm install && pnpm exec playwright install --only-shell chromium

e2e:
	cd tests/e2e && pnpm test

# Takes the picture of the README: the menu of the button in the app of docker-compose.demo.yml.
screenshot:
	cd tests/e2e && pnpm screenshot

# --- Docs ---
# Service reference site (env vars, example config, deprecations).
# Runs dschmidt/opencloud-service-docs-action at the SHA pinned in
# .github/workflows/docs.yml, identical code path to CI.

docs:
	bash dev/build-docs.sh

docs-serve-prod:
	cd .cache/service-docs/site && pnpm run serve

docs-clean:
	rm -rf .cache/service-docs
