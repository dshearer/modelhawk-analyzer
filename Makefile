.PHONY: sqlboiler deploy-protoserver deploy-infra status

# Include test targets
include Makefile.test

sqlboiler:
	docker-compose -f db/docker-compose.sqlboiler.yml up --detach
	@echo "Waiting for PostgreSQL to be ready..."
	@until docker exec modelhawk-postgres pg_isready -U postgres > /dev/null 2>&1; do sleep 1; done
	@echo "PostgreSQL is ready!"
	@echo "Checking for SQL initialization errors..."
	@if docker logs modelhawk-postgres 2>&1 | grep -i "ERROR:"; then \
		echo "\n❌ SQL errors detected in init.sql - see above"; \
		docker-compose -f db/docker-compose.sqlboiler.yml down; \
		exit 1; \
	fi
	@echo "✅ No SQL errors detected"
	docker build -f db/Dockerfile.sqlboiler -t modelhawk-sqlboiler db
	docker run --rm \
    	--network db_modelhawk-network \
		-v "$(PWD)":/app \
		modelhawk-sqlboiler
	docker-compose -f db/docker-compose.sqlboiler.yml down
	docker image rm modelhawk-sqlboiler

deploy-protoserver:
	./script/push-protoserver

deploy-infra:
	terraform -chdir=terraform apply -auto-approve

CLUSTER := modelhawk-prod-cluster
SERVICE := modelhawk-prod-service
TG_NAME      := modelhawk-prod-tg
GRPC_TG_NAME := modelhawk-prod-grpc-tg
DOMAIN       := modelhawk.nekonya.info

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