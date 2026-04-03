# Backend

Go backend for the payment dashboard take-home project.

## Stack

- Go
- Chi router
- SQLite
- JWT authentication
- OpenAPI request validation

## Run Locally

From the repository root:

```bash
cd backend
cp env.sample .env
go mod tidy
go run main.go
```

Backend default address:

```bash
http://127.0.0.1:8080
```

## Environment

Example `.env`:

```bash
HTTP_ADDR=:8080
OPENAPIYAML_LOCATION=../openapi.yaml
JWT_SECRET=my-super-secret-key
JWT_EXPIRED=24h
```

## Seed Data

On startup, the backend will:

- create `users` and `payments` tables if needed
- seed default users
- seed at least 24 payment records when payment data is missing or insufficient

Seed users:

```bash
cs@test.com / password
operation@test.com / password
```

SQLite file location:

```bash
backend/dashboard.db
```

## API Endpoints

- `POST /dashboard/v1/auth/login`
- `GET /dashboard/v1/payments`

Supported payment query params:

- `status`
- `id`
- `sort`

Example login:

```bash
curl -X POST http://127.0.0.1:8080/dashboard/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"cs@test.com","password":"password"}'
```

Example filtered payments request:

```bash
curl "http://127.0.0.1:8080/dashboard/v1/payments?status=completed" \
  -H "Authorization: Bearer <your-jwt-token>"
```

## Tests

Basic backend verification:

```bash
go test ./...
```

## Build

```bash
go build -o bin/payment-dashboard main.go
```

## Troubleshooting

Port already in use:

```bash
lsof -i :8080
kill -9 <pid>
```

Reset local database:

```bash
rm -f dashboard.db
go run main.go
```

If payment data looks old or empty, deleting `dashboard.db` will force a clean reseed on next startup.
