# ACME HRMS

Salary management for HR teams. Go API, Next.js frontend, Postgres.

Live: https://incubyte-hrms.sriramvaishnav.com (choose "Try the demo")

The API runs on a free server that sleeps when idle, so the first sign in can take about a minute.

- `apps/api` - Go API
- `apps/web` - Next.js app
- `docs` - [requirements](docs/requirements.md), [architecture](docs/architecture.md), [decisions](docs/kt.md)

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

## Web

Needs Node 24+ and the API running.

```sh
cd apps/web
cp .env.example .env.local
npm install
npm run dev
```

Open http://localhost:3000 and choose "Try the demo". Without `RESEND_API_KEY`, sign up codes are printed in the API log.

```sh
npm test
npm run test:e2e
```

Browser tests use your installed Chrome and need both apps running with seeded data.

## Deploy

- API: `render.yaml` is a Render blueprint. Use the direct Neon connection string for `DATABASE_URL`. Migrations run on start.
- Web: import the repo in Vercel with root directory `apps/web`, then set `API_URL`, `NEXTAUTH_URL` and `NEXTAUTH_SECRET`.
