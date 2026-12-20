SHELL := /bin/bash
.PHONY: dev down logs test frontend-check migrate seed swagger

dev:
	docker compose up --build --watch

down:
	docker compose down

logs:
	docker compose logs -f api web

test:
	cd apps/backend && go test ./...
	$(MAKE) frontend-check

frontend-check:
	npm run check:frontend

migrate:
	docker compose run --rm migrate

seed:
	docker compose run --rm seed

# Generate committed Swagger 2.0 docs from Gin handler annotations.
swagger:
	cd apps/backend && go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/api/main.go --parseInternal --parseDependencyLevel 1 -o docs
