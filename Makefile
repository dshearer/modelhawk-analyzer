MIGRATIONS_DIR := db/migrations
MIGRATIONS_FILES := $(shell find $(MIGRATIONS_DIR) -type f)

.PHONY: build
build: modelhawk-server-linux-amd64 modelhawk-cli-linux-amd64 modelhawk-consumer-linux-amd64

.PHONY: sqlboiler
sqlboiler:
	# Ensure stale/dirty migration state from prior failed runs is removed.
	-docker-compose -f db/docker-compose.sqlboiler.yml down --volumes --remove-orphans
	docker-compose -f db/docker-compose.sqlboiler.yml up --detach
	@echo "Waiting for PostgreSQL to be ready..."
	@until docker exec modelhawk-postgres pg_isready -U postgres > /dev/null 2>&1; do sleep 1; done
	@echo "PostgreSQL is ready!"
	@echo "Applying migrations..."
	@DB_NETWORK=$$(docker inspect -f '{{range $$k, $$v := .NetworkSettings.Networks}}{{$$k}}{{end}}' modelhawk-postgres); \
		docker run --rm \
			--network "$$DB_NETWORK" \
			-v "$(PWD)":/workspace \
			migrate/migrate:v4.18.3 \
			-path /workspace/$(MIGRATIONS_DIR) \
			-database "postgres://postgres:postgres@modelhawk-postgres:5432/modelhawk?sslmode=disable" \
			up
	@echo "✅ Migrations applied"
	docker build -f db/Dockerfile.sqlboiler -t modelhawk-sqlboiler db
	@DB_NETWORK=$$(docker inspect -f '{{range $$k, $$v := .NetworkSettings.Networks}}{{$$k}}{{end}}' modelhawk-postgres); \
		docker run --rm \
			--network "$$DB_NETWORK" \
			-v "$(PWD)":/app \
			modelhawk-sqlboiler
	docker-compose -f db/docker-compose.sqlboiler.yml down
	docker image rm modelhawk-sqlboiler

db/schema.sql: $(MIGRATIONS_FILES)
	# Ensure stale/dirty migration state from prior failed runs is removed.
	-docker-compose -f db/docker-compose.sqlboiler.yml down --volumes --remove-orphans
	docker-compose -f db/docker-compose.sqlboiler.yml up --detach
	@echo "Waiting for PostgreSQL to be ready..."
	@until docker exec modelhawk-postgres pg_isready -U postgres > /dev/null 2>&1; do sleep 1; done
	@echo "PostgreSQL is ready!"
	@echo "Applying migrations..."
	@DB_NETWORK=$$(docker inspect -f '{{range $$k, $$v := .NetworkSettings.Networks}}{{$$k}}{{end}}' modelhawk-postgres); \
		docker run --rm \
			--network "$$DB_NETWORK" \
			-v "$(PWD)":/workspace \
			migrate/migrate:v4.18.3 \
			-path /workspace/$(MIGRATIONS_DIR) \
			-database "postgres://postgres:postgres@modelhawk-postgres:5432/modelhawk?sslmode=disable" \
			up
	@echo "Dumping schema to $@..."
	@TMP_SCHEMA=$$(mktemp); \
		docker exec modelhawk-postgres pg_dump \
			-U postgres \
			-d modelhawk \
			--schema-only \
			--no-owner \
			--no-privileges > "$$TMP_SCHEMA"; \
		{ \
			echo "-- GENERATED FILE: produced by make schema from all migrations in db/migrations."; \
			echo "-- Do not edit manually."; \
			echo; \
			awk '!/^\\restrict / \
				&& !/^\\unrestrict / \
				&& !/^-- Dumped from database version/ \
				&& !/^-- Dumped by pg_dump version/ \
				&& !/^SELECT / \
				&& !/^ALTER SEQUENCE / \
				&& !/^SET /' "$$TMP_SCHEMA"; \
		} > $@; \
		rm -f "$$TMP_SCHEMA"
	@echo "✅ Wrote $@"
	docker-compose -f db/docker-compose.sqlboiler.yml down

.PHONY: deploy-analyzer
deploy-analyzer: modelhawk-server-linux-amd64 modelhawk-cli-linux-amd64 modelhawk-consumer-linux-amd64 db/schema.sql
	cd deploy/ansible && ansible-playbook playbook.yml

.PHONY: migrate-prod-db
migrate-prod-db:
	@if [ -z "$(VERSION)" ]; then echo "VERSION is required, e.g. make migrate-prod-db VERSION=3" >&2; exit 1; fi
	./script/migrate-prod-db "$(VERSION)"

.PHONY: update-unbound-dns
update-unbound-dns: deploy-infra
	./script/update-unbound-dns

.PHONY: deploy-infra
deploy-infra:
	terraform -chdir=deploy/terraform-homelab apply -auto-approve

.PHONY: test
test:
	go test -v ./...

.PHONY: clean
clean:
	rm -rf *-linux-amd64 analyzer/webapp/frontend/dist analyzer/webapp/frontend/node_modules

###################
# Sub targets
##################

GO_FILES       := $(shell find analyzer -type f -name "*.go") go.mod go.sum $(shell find vendor -type f)
FRONTEND_SRC_FILES := $(shell find analyzer/webapp/frontend/src -type f)
FRONTEND_PUBLIC_FILES := $(shell find analyzer/webapp/frontend/public -type f)
FRONTEND_FILES := \
	analyzer/webapp/frontend/package.json \
	analyzer/webapp/frontend/package-lock.json \
	analyzer/webapp/frontend/index.html \
	analyzer/webapp/frontend/eslint.config.js \
	analyzer/webapp/frontend/vite.config.ts \
	analyzer/webapp/frontend/tsconfig.json \
	analyzer/webapp/frontend/tsconfig.app.json \
	analyzer/webapp/frontend/tsconfig.node.json \
	$(FRONTEND_SRC_FILES) \
	$(FRONTEND_PUBLIC_FILES)

.go-tests-passed: $(GO_FILES)
	go test -v ./...
	touch .go-tests-passed

.frontend-built: $(FRONTEND_FILES)
	cd analyzer/webapp/frontend && npm ci && npm run build
	touch .frontend-built

modelhawk-server-linux-amd64: .go-tests-passed $(GO_FILES) .frontend-built
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$@" analyzer/cmd/server/main.go

modelhawk-cli-linux-amd64: .go-tests-passed $(GO_FILES)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$@" ./analyzer/cmd/cli

modelhawk-consumer-linux-amd64: .go-tests-passed $(GO_FILES)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o "$@" ./analyzer/cmd/consumer/main.go