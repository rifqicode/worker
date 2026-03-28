# worker-controller

Minimal Go service boilerplate based on quizer: auth, database, migrations, env, gorm, routing, gin.

## Requirements
- Go 1.25+
- PostgreSQL
- migrate CLI (golang-migrate)
- swag CLI (github.com/swaggo/swag/cmd/swag)

## Setup
1. Copy env file

   ```bash
   cp .env.example .env
   ```

2. Update database settings in `.env`

3. Run migrations

   ```bash
   export DB_URL="postgres://user:pass@localhost:5432/worker_controller?sslmode=disable"
   make migrate-up
   ```

4. Run the server

   ```bash
   make run
   ```

## Swagger
1. Generate docs (optional if you regenerate annotations)

   ```bash
   swag init -g main.go -o docs
   ```

2. Open Swagger UI

   ```
   http://localhost:8080/swagger/index.html
   ```

## Endpoints
- `GET /health`
- `GET /health/db`
- `GET /api/v1/dummy/datasource` (returns 10 dummy datasource records, no pagination)
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/auth/me`
- `GET /api/v1/users`
