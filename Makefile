.PHONY: help backend-run frontend-run run backend-test docker-up docker-down docker-logs

.DEFAULT_GOAL := help

help:
	@echo "Available targets:"
	@echo "  make backend-run   - run backend locally"
	@echo "  make frontend-run  - run frontend locally"
	@echo "  make run           - alias for backend-run"
	@echo "  make backend-test  - run backend tests"
	@echo "  make docker-up     - start app with Docker Compose"
	@echo "  make docker-down   - stop Docker Compose services"
	@echo "  make docker-logs   - show Docker Compose logs"

backend-run:
	cd backend && cp -n env.sample .env 2>/dev/null || true && go run main.go

frontend-run:
	cd frontend && npm install && npm run dev

run: backend-run

backend-test:
	cd backend && go test ./...

docker-up:
	docker-compose up --build

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f
