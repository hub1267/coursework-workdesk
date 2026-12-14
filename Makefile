.PHONY: up dev down build seed test lint logs qa admin migrate
up:
	docker compose up -d --build --wait
dev:
	docker compose -f compose.yaml -f compose.dev.yaml up -d --wait --build
down:
	docker compose down
build:
	docker compose build
seed:
	sh scripts/seed.sh
admin:
	docker compose exec -T -e ADMIN_EMAIL -e ADMIN_PASSWORD api /workdesk admin
migrate:
	docker compose exec -T api /workdesk migrate
test:
	cd backend && go test ./... && go vet ./...
	cd frontend && npm test && npm run typecheck
lint:
	cd backend && test -z "$$(gofmt -l .)" && golangci-lint run ./...
	cd frontend && npm run lint
logs:
	docker compose logs -f --tail=100
qa:
	sh scripts/qa.sh
.PHONY: test-backend test-frontend test-e2e
test-backend:
	cd backend && go test ./... && go vet ./...
test-frontend:
	cd frontend && npm test && npm run typecheck
test-e2e: qa
