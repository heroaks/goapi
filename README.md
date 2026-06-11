# GoAPI

A small production-style Go REST API with JWT authentication, PostgreSQL persistence, Redis readiness checks, structured logging, Prometheus metrics, and Chi routing.

## Tech Stack

| Concern | Choice |
| --- | --- |
| Language | Go 1.23+ |
| Router | Chi v5 |
| Database | PostgreSQL with sqlx and pgx |
| Cache / Readiness | Redis |
| Auth | JWT HS256 |
| Logging | Uber Zap |
| Metrics | Prometheus |
| Deployment | Docker / Docker Compose |

## Project Structure

```text
cmd/api/          entrypoint
internal/
  config/         env-driven config
  dto/            request and response shapes
  handlers/       HTTP handlers
  middlewares/    auth, logging, metrics, security
  models/         persistence structs
  repositories/   DB access
  routes/         Chi router wiring
  services/       business logic
pkg/
  database/       PostgreSQL connection pool
  jwt/            token generation and validation
  logger/         zap factory
  redis/          Redis client
  response/       JSON response helpers
scripts/          SQL migrations
deployments/      Dockerfile and docker-compose
```

## Quickstart

1. Copy the environment file.

```bash
cp .env.example .env
```

2. Start dependencies.

```bash
make docker-up
```

3. Export the values from `.env` in your shell, then run migrations.

```bash
make migrate-up
```

4. Start the API.

```bash
make run
```

The API listens on `http://localhost:8080`.

## Environment Variables

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `APP_ENV` | No | `local` | Runtime environment |
| `APP_PORT` | No | `8080` | HTTP listen port |
| `DB_HOST` | Yes |  | PostgreSQL host |
| `DB_PORT` | No | `5432` | PostgreSQL port |
| `DB_USER` | Yes |  | PostgreSQL user |
| `DB_PASSWORD` | Yes |  | PostgreSQL password |
| `DB_NAME` | Yes |  | PostgreSQL database |
| `DB_SSLMODE` | No | `disable` | PostgreSQL SSL mode |
| `JWT_SECRET` | Yes |  | HS256 signing secret, minimum 32 characters |
| `JWT_ACCESS_TTL` | No | `15m` | Access token lifetime |
| `JWT_REFRESH_TTL` | No | `168h` | Refresh token lifetime |
| `REDIS_ADDR` | No | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | No |  | Redis password |
| `REDIS_DB` | No | `0` | Redis database number |

## API Reference

Base URL:

```text
http://localhost:8080/api/v1
```

### Auth

Register:

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"Password123!","first_name":"Alice","last_name":"Smith"}'
```

Login:

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"Password123!"}'
```

Refresh:

```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<refresh_token>"}'
```

### Users

```bash
curl http://localhost:8080/api/v1/users/<id> \
  -H "Authorization: Bearer <access_token>"

curl -X PUT http://localhost:8080/api/v1/users/<id> \
  -H "Authorization: Bearer <access_token>" \
  -H "Content-Type: application/json" \
  -d '{"first_name":"Alicia"}'

curl -X DELETE http://localhost:8080/api/v1/users/<id> \
  -H "Authorization: Bearer <access_token>"

curl "http://localhost:8080/api/v1/users?page=1&page_size=20" \
  -H "Authorization: Bearer <admin_access_token>"
```

### Ops

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
curl http://localhost:8080/metrics
```

## Response Format

Success:

```json
{
  "success": true,
  "message": "User fetched",
  "data": {}
}
```

Error:

```json
{
  "success": false,
  "error": {
    "code": "USER_NOT_FOUND",
    "message": "User not found"
  }
}
```

## Testing

```bash
make test
```
