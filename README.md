# ACME HRMS

Salary management for HR teams. Go API, Next.js frontend, Postgres.

- `apps/api` - Go API
- `apps/web` - Next.js app

## API

Needs Go 1.27+. No Docker required, `localdb` runs Postgres on port 5433.

```sh
cd apps/api
cp .env.example .env
go run ./cmd/localdb
```

In a second terminal:

```sh
go run ./cmd/seed
go run ./cmd/server
```

Seeding creates 10,000 employees. Use `-reset` to replace existing data.

## Tests

```sh
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable" go test ./...
```

Database tests are skipped when `TEST_DATABASE_URL` is not set.
