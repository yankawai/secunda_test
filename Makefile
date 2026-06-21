.PHONY: test unit integration docker-up docker-down

test: unit integration

unit:
	go test ./internal/... -coverprofile=coverage.out

integration:
	go test ./tests/integration/... -tags=integration

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v
