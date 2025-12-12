ENV_FILE ?= .env

.EXPORT_ALL_VARIABLES:
include $(ENV_FILE)

# ==========================
# Локальная разработка / Тесты
# ==========================
up:
	docker compose \
		--env-file $(ENV_FILE) \
		-f docker-compose.yml \
		-p pr-reviewer \
		up -d --build

# ==========================
# Миграции
# ==========================

migration-create:
	@if [ -z "$(name)" ]; then \
		exit 1; \
	fi
	migrate create -ext sql -dir migrations -seq $(name)

migration-up:
	migrate -path ./migrations -database "postgresql://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=$(POSTGRES_SSL)" -verbose up

migration-down:
	migrate -path ./migrations -database "postgresql://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=$(POSTGRES_SSL)" -verbose down
