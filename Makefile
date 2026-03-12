.PHONY : sqlboiler test-db-up test-db-down test test-coverage test-all

# Include test targets
include Makefile.test

sqlboiler :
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