.PHONY: sqlboiler deploy-modelhawk-analyzer deploy-modelhawk-analyzer-ansible update-unbound-dns deploy-infra status migrate-up migrate-down

# Include test targets
include Makefile.test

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

deploy-analyzer:
	cd webapp/frontend && npm ci && npm run build
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ./modelhawk-analyzer-linux-amd64 ./cmd/protoserver
	cd deploy/ansible && ansible-playbook playbook.yml

update-unbound-dns:
	./script/update-unbound-dns

deploy-infra:
	terraform -chdir=terraform-home apply -auto-approve

MIGRATIONS_DIR ?= db/migrations
TUNNEL_PORT   ?= 15432
TUNNEL_SOCK   := /tmp/modelhawk-db-tunnel.sock
TUNNEL_JUMP   ?= vmz
TUNNEL_DB_URL := postgres://postgres@127.0.0.1:$(TUNNEL_PORT)/modelhawk?sslmode=disable

DB_URL := postgres://postgres@modelhawk-postgres.home:5432/modelhawk?sslmode=disable

migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down 1

CLUSTER := modelhawk-prod-cluster
SERVICE := modelhawk-prod-service
TG_NAME      := modelhawk-prod-tg
GRPC_TG_NAME := modelhawk-prod-grpc-tg
DOMAIN       := modelhawk.nekonya.info
DB_URL       := postgres://postgres@192.168.1.50:5432/modelhawk?sslmode=disable

status:
	@echo "═══ ECS Service ═══"
	@aws ecs describe-services --cluster $(CLUSTER) --services $(SERVICE) --no-cli-pager \
		--query 'services[0].{status:status,running:runningCount,desired:desiredCount,deployments:deployments[*].{status:status,running:runningCount,desired:desiredCount,rollout:rolloutState}}' \
		--output yaml
	@echo ""
	@echo "═══ Task Health ═══"
	@aws ecs describe-services --cluster $(CLUSTER) --services $(SERVICE) --no-cli-pager \
		--query 'services[0].tasks' --output text 2>/dev/null || true
	@TASK_ARN=$$(aws ecs list-tasks --cluster $(CLUSTER) --service-name $(SERVICE) --query 'taskArns[0]' --output text 2>/dev/null); \
	if [ "$$TASK_ARN" != "None" ] && [ -n "$$TASK_ARN" ]; then \
		aws ecs describe-tasks --cluster $(CLUSTER) --tasks "$$TASK_ARN" --no-cli-pager \
			--query 'tasks[0].{lastStatus:lastStatus,health:healthStatus,startedAt:startedAt,containers:containers[*].{name:name,status:lastStatus,health:healthStatus}}' \
			--output yaml; \
	else \
		echo "No running tasks"; \
	fi
	@echo ""
	@echo "═══ NLB Targets ═══"
	@echo "HTTP (port 443 → 8080):"
	@TG_ARN=$$(aws elbv2 describe-target-groups --names $(TG_NAME) --query 'TargetGroups[0].TargetGroupArn' --output text 2>/dev/null); \
	aws elbv2 describe-target-health --target-group-arn "$$TG_ARN" --no-cli-pager \
		--query 'TargetHealthDescriptions[*].{ip:Target.Id,port:Target.Port,state:TargetHealth.State,reason:TargetHealth.Reason}' \
		--output table
	@echo "gRPC (port 9443 → 9090):"
	@TG_ARN=$$(aws elbv2 describe-target-groups --names $(GRPC_TG_NAME) --query 'TargetGroups[0].TargetGroupArn' --output text 2>/dev/null); \
	aws elbv2 describe-target-health --target-group-arn "$$TG_ARN" --no-cli-pager \
		--query 'TargetHealthDescriptions[*].{ip:Target.Id,port:Target.Port,state:TargetHealth.State,reason:TargetHealth.Reason}' \
		--output table
	@echo ""
	@echo "═══ Endpoints ═══"
	@printf "HTTP:  "; curl -s -o /dev/null -w '%{http_code}' https://$(DOMAIN)/health; echo ""
	@printf "gRPC:  "; grpcurl $(DOMAIN):9443 grpc.health.v1.Health/Check 2>&1 | head -3