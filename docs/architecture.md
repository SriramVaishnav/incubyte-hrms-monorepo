# Architecture

```mermaid
flowchart LR
  Browser -->|httpOnly session cookie| Web[Next.js on Vercel]
  Web -->|Bearer token| API[Go API on Render]
  API --> DB[(Neon Postgres)]
  API -->|HTTPS, one-time codes| Mail[Resend]
```

The browser never receives the API token. NextAuth keeps it in an encrypted httpOnly cookie, and a Next.js route (`/api/hrms/*`) adds it to each request.

## Data model
```mermaid
erDiagram
  currencies ||--o{ countries : used_in
  countries ||--o{ employees : located_in
  departments ||--o{ employees : contains
  job_levels ||--o{ employees : graded_at
  employees ||--o{ salary_records : paid_by
  currencies ||--o{ salary_records : priced_in
```
`current_salaries` is a view: the latest record per employee that is already effective, with its USD value.

## API layout
- `cmd/server`, `cmd/seed`, `cmd/localdb`: programs
- `internal/config`, `database`, `server`, `respond`: plumbing
- `internal/employee`: people, salary history, CSV
- `internal/insight`: reporting queries
- `internal/auth`, `mailer`: signup, codes, tokens, email
- `internal/seed`: pure generator plus a separate store
- `migrations`: SQL compiled into the binary

## Web layout
- `src/app`: routes, session proxy
- `src/components/{employees,insights,auth}`: screens; `form`, `layout`, `ui` are shared pieces
- `src/hooks`: server data and optimistic updates
- `src/lib`: money, cache and API helpers with unit tests

## Performance notes (local machine, 10,000 employees, about 41,000 salary records)
- Seed: about 3 seconds, using Postgres COPY. Database size: 17 MB.
- Employee list sorted by salary: 139 ms. Search: 187 ms.
- Insights: 83 to 237 ms per query. Full CSV export: 191 ms, 1.3 MB.
- First place to optimise if data grows: store current salary on the employee row instead of computing it in a view.
