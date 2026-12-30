# KT: decisions and why

Newest section last. Each entry: what we chose, why, and what we gave up.

## 1. Repo
- **One repo, plain folders.** Go and Next share no code, so Turborepo would add config for nothing.

## 2. API basics
- **Go with chi.** chi is a thin router on Go's standard `net/http`, so handlers are plain Go functions. Gin or Fiber bring their own request types.
- **`internal/` folder.** Go forbids other modules from importing it, which keeps the public surface at zero.
- **`main` calls `run() error`.** `os.Exit` skips deferred cleanup. Returning an error lets the pool close properly first.
- **Graceful shutdown.** Render sends SIGTERM on every deploy. We stop accepting requests and give running ones 10 seconds.
- **`/health` does not touch the database.** An uptime ping will keep Render awake; if it queried the DB, Neon could never sleep and would burn its free compute hours.
- **Config takes a `getenv` function.** Tests pass a map instead of changing real environment variables.

## 3. Database
- **pgx, no ORM.** The hard part of this app is reporting SQL (percentiles, grouping), which ORMs make harder.
- **Changed from the plan: no sqlc or goose.** Both need `-- comments` in SQL files. golang-migrate uses separate up/down files instead.
- **Migrations run at server start** and are embedded in the binary, so code and schema ship together. Use Neon's *direct* URL, not the pooled one: migrations take a session lock that a transaction pooler breaks.
- **Money is a whole number of minor units** (`bigint`), so no floating-point drift. Yen has 0 decimals, so `minor_unit_digits` lives on the currency. Never assume "divide by 100".
- **Salary changes are appended, never updated.** That gives audit history and future-dated raises for free. A mistake is fixed with a `correction` record; on the same date, the later record wins.
- **`current_salaries` is a view,** so "what is current pay?" is defined once. Cost: computed per query, about 98 ms to sort everyone.
- **FX rates are fixed and dated.** Reports are repeatable. The rates are illustrative.
- **Countries and currencies are separate tables** because they are different things: Germany and France share the euro. The exchange rate and decimal places belong to the currency, so they are stored once. A single table would repeat the euro rate per country, and the copies could disagree.
- **Each salary record keeps its own currency.** If someone moves country, their old pay still reads correctly.
- **Reference data (countries, levels) is a migration, not seed.** The app cannot work without it; the 10,000 people are only demo data.
- **`terminated_on` instead of a status column.** Status can be derived from the date, so the two can never disagree.

## 4. Seed
- **Deterministic.** Same random seed and fixed date give the same people every time, so demos and bugs are repeatable.
- **Generator is pure; storing is separate.** Data rules are tested without a database.
- **COPY, not INSERT.** Loads about 51,000 rows in about 3 seconds.
- **Refuses to run on existing data** unless you pass `-reset`, which wipes employees and salaries.
- **Built-in patterns:** a 3% gender pay factor and about 1.2% outliers, so Insights has something real to find.

## 5. Tests and CI
- **Real Postgres, not mocks.** Most risk is in SQL, and mocks cannot catch SQL mistakes. Each test gets its own database, so tests cannot affect each other.
- **`cmd/localdb` runs Postgres without Docker,** because this machine has none.
- **DB tests skip without `TEST_DATABASE_URL`,** so a quick `go test` always works. CI always sets it.

## 6. Neon
- **Project `incubyte-hrms` in Singapore,** Postgres only. The Render API should go in Singapore too, so each query stays in one region.
- **`apps/api/.env` holds the direct (non-pooled) URL** and is gitignored. Tests never use it; they use `TEST_DATABASE_URL`, so they cannot touch Neon data.

## 7. Email for one-time codes
- **Resend over HTTPS, not SMTP.** Render's free tier blocks SMTP ports. We planned Brevo, then switched once a custom domain was available.
- **Sends from `mail.sriramvaishnav.com`,** a subdomain, so its mail reputation and records stay apart from the main site.
- **Four DNS records in GoDaddy:** DKIM (signs each email), two CNAMEs for SPF/return path (which servers may send), and DMARC in monitor mode, set only on the subdomain.
- **The API key can only send, and only from this domain.** If it leaks, it cannot read data or change the account.
- **Deleting that key stops one-time codes.** Keep it until reviewers are done, or rely on the demo login.

## 8. Employees API
- **Handler and store, no service layer.** The plan had three layers, but a service would only have passed calls through. Validation lives on the types themselves.
- **One error type (`apperr`).** Handlers return errors and one wrapper turns them into JSON. Unknown errors are logged, and the user only sees "something went wrong".
- **Sorting uses an allow-list.** Column names cannot be SQL parameters, so user input only picks from a fixed map. That blocks SQL injection.
- **Page numbers, not cursors.** HR wants "page 12 of 381", and at 10,000 rows the cost is small.

## 9. Insights
- **`active_pay` view:** every report shares one definition of "active and paid".
- **Median before average.** A few very high salaries pull an average up.
- **Two gender gap numbers.** The overall median mixes in who holds which job. "Like for like" compares people in the same country, department and level, weighted by group size. The seed has a 3% gap built in and the report finds 2.9%.
- **Outliers need at least 5 peers.** With fewer, the median means little.

## 10. CSV
- **All or nothing.** Half-imported files are hard to clean up. The same file is checked again on save.
- **Amounts are read as text, not floats,** and yen rejects decimals.
- **Exports neutralise cells starting with `=`, `+`, `-` or `@`,** because Excel would run them as formulas.

## 11. Auth
- **Go owns passwords and codes; NextAuth only holds the session.** The API stays usable by any client.
- **Codes are stored as an HMAC, not a plain hash.** Six digits have only a million options, so a leaked plain hash is cracked instantly. An HMAC also needs the server secret.
- **Checking a code also needs the password.** Otherwise someone could sign up with your email, wait for you to confirm it, and log in with their own password.
- **Limits:** 10 minutes, 5 wrong tries, 60 seconds between emails.
- **Unknown emails take as long as wrong passwords,** so timing does not reveal who has an account. Signup does say when an email is taken; we chose clearer UX there.
- **Known gap:** no limit on password attempts or signups per IP address. Needed before real use.
- **Tokens last 12 hours and cannot be revoked early.** Fine for a demo; a real rollout would want server-side sessions.

## 12. Web
- **NextAuth v4, not v5.** v5 is still in beta.
- **Next.js 16 calls middleware `proxy.ts`.** It only redirects. Go checks the token on every request, and that is the real protection.
- **Filters live in the URL.** Refresh, back and sharing a link all work.
- **Optimistic updates:** change the cached data, send the request, restore the old data if it fails, then refetch. See `src/lib/employee-cache.ts`.
- **Undoing a salary change adds a correction record,** so the history stays honest.
- **No table library.** The server sorts and pages, so a plain table is enough.
- **Bars and ranges are plain HTML; Recharts draws the two real charts.** Colours were tested for contrast and colour blindness in both themes.

## 13. Deploy
- **API on Render as a Docker image** containing just the program, with no shell, running as a non-root user.
- **The free server sleeps after 15 minutes.** The sign-in page explains the wait if it takes over 5 seconds.
- **Live setup:** the web app is on Vercel at incubyte-hrms.sriramvaishnav.com, the API is on Render, and the database is on Neon. All three run in Singapore because one page makes several API calls, and distance adds up.
- **Pushing to main redeploys the web app only.** Render reads the public repo URL, so deploy API changes with "Manual Deploy" in its dashboard. The service was created by hand; `render.yaml` describes the same setup for anyone starting fresh.
- **Each environment has its own session secret,** so a leaked local one is useless against the live site.
- **Measured live:** API calls take 0.3 to 0.6 seconds and the full dashboard about 2.5 seconds. The first visit after an idle spell took 18 seconds.
