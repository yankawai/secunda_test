# TaskForge

REST API сервис управления задачами в командах.

## Стек

- Go 1.25
- MySQL 8
- Redis 7
- Docker Compose
- JWT auth, role-based team access, audit history
- Redis cache for team task lists with 5 minute TTL
- Prometheus metrics on `/metrics`

## Запуск

```bash
cp config.example.yaml config.yaml
JWT_SECRET="replace-with-long-secret" docker compose up --build
```

API listens on `http://localhost:8080`.

## Основные endpoints

- `POST /api/v1/register`
- `POST /api/v1/login`
- `POST /api/v1/teams`
- `GET /api/v1/teams`
- `POST /api/v1/teams/{id}/invite`
- `POST /api/v1/tasks`
- `GET /api/v1/tasks?team_id=1&status=todo&assignee_id=5&page=1&page_size=20`
- `PUT /api/v1/tasks/{id}`
- `GET /api/v1/tasks/{id}/history`
- `GET /api/v1/reports/team-summary`
- `GET /api/v1/reports/top-creators?month=2026-06`
- `GET /api/v1/reports/invalid-assignees`

## Тесты

```bash
go test ./internal/... -cover
go test ./tests/integration/... -tags=integration
```
