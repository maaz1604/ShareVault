# ShareVault

A personal file vault with time-limited public downloads. Register, upload one file at a time, search by name, filter by extension, and manage access from the dashboard. Recipients only need a link. Files stay private until shared.

## Start with Docker

Install Docker with Compose v2 and start the engine. Run commands from the project root. This workspace already has a generated .env. For a new checkout, create one with the following PowerShell commands.

```powershell
if (!(Test-Path .env)) {
  Get-Content .env.example | ForEach-Object {
    if ($_ -match '^(JWT_SECRET|POSTGRES_PASSWORD)=$') {
      $_ + [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
    } else { $_ }
  } | Set-Content -Encoding Ascii .env
}
docker compose config --quiet
docker compose up --build -d
docker compose ps
```

On other systems copy .env.example to .env and use two independent outputs of `openssl rand -hex 32` for the secret and password. Keep .env private.

Open [ShareVault](http://localhost:5173), create an account and upload a small text file. Select its link icon, choose a duration and copy the generated URL into a private window. Try downloading, revoking and refreshing the recipient page. A localhost link works on the same machine only.

Check [API health](http://localhost:8080/api/health) for database connectivity and the upload limit. Use `docker compose logs backend` for startup problems. Stop with `docker compose down`. Named volumes preserve PostgreSQL and uploads. Keep both together when backing up or restoring. PostgreSQL initialization variables apply on first creation only.

## Local development

For Neon, save the complete connection string as `DATABASE_URL` in `backend/.env` and run Go from `backend`. Keep the URL's TLS and channel binding parameters. Set JWT_SECRET in the root .env or process environment. On Render set DATABASE_URL and JWT_SECRET in the service environment. Never put these in frontend variables. The URL takes precedence over individual PostgreSQL settings. Compose still uses its own local database by default. Startup creates tables but does not copy existing records or files.

Use Go 1.26.4+, Node 24 with npm, and PostgreSQL 17 or 18. Prepare .env as above. Either run `docker compose up -d db` or create an empty database owned by a dedicated role in local PostgreSQL. For a native installation set DB_HOST (often localhost:5432), POSTGRES_USER, POSTGRES_PASSWORD and POSTGRES_DB to match. GORM creates tables on startup. Do not run a containerized backend alongside the native backend.

In separate terminals from the repository root run

```powershell
Set-Location backend
go mod download
go run .
```

```powershell
Set-Location frontend
npm ci
npm run dev
```

Use port 5173. Vite forwards /api to port 8080. 
<!-- If PowerShell blocks npm scripts, use npm.cmd. If Git reports dubious ownership after sandbox creation, check who owns the checkout before trusting it. Go can run without Git metadata via `go run -buildvcs=false .`. The same flag works with go build, test and vet. -->

| Setting | Meaning |
|---|---|
| JWT_SECRET | Required signing key of at least 32 bytes |
| POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB | Database role, password and database name |
| DB_HOST | Host and port, default localhost:5433, overridden to db:5432 in Compose |
| WEB_ORIGIN | Single allowed browser origin, default http://localhost:5173 |
| MAX_UPLOAD_MB | Positive integer, default 25, each unit is 1,048,576 bytes |
| UPLOAD_DIR | Private directory relative to backend or absolute path, default uploads, mounted at /app/uploads in Compose |

## Architecture

```mermaid
flowchart LR
  B[React browser] --> P[Vite or Nginx]
  P --> G[Gin routes]
  G --> M[JWT and ownership checks]
  M --> H[Handlers]
  G -->|Public routes| H
  H --> S[Storage service]
  S --> D[Private disk]
  H --> R[GORM queries]
  R --> DB[(PostgreSQL)]
  J[Cleanup goroutine] --> DB
```

One Go process serves REST requests and runs the cleanup worker. React Router handles navigation. Axios sends bearer tokens, React Hook Form manages credentials, and Tailwind CSS and Lucide provide styling and icons.

```text
backend/
  main.go               HTTP lifecycle and dependency wiring
  config/ models/       Environment, connection and schema
  routes/ middleware/   Endpoints, CORS and JWT checks
  handlers/             Authentication, files, shares and stats
  repositories/         Owner queries and aggregate SQL
  services/ utils/      Storage, validation, randomness and HTTP helpers
  jobs/                 Expiration cleanup
  integration_test.go   HTTP lifecycle against PostgreSQL
frontend/
  src/main.tsx          Landing, auth, public download and routing
  src/Workspace.tsx     Dashboard, files, upload, profile and dialogs
  src/api.ts            API client and download helpers
  src/style.css         Responsive layout and theme
  tests/                Playwright browser scenario
ShareVault.postman_collection.json
docker-compose.yml
```

### Data model

| Table | Columns and constraints |
|---|---|
| users | id PK, name, email unique, password_hash, created_at, updated_at |
| files | id PK, user_id indexed FK to users, original_name, stored_name unique, mime_type, size in bytes, download_count, created_at, updated_at |
| share_links | id PK, file_id unique FK to files with cascading delete, token unique, expires_at indexed, created_at |

A user owns many files. A file has zero or one share record. An expired record may exist until the next cleanup. The dashboard uses a left join restricted to unexpired links, so files without links still contribute to storage and download totals.

## API

Base URL `http://localhost:8080/api`. Send JSON unless uploading. Protected endpoints require `Authorization: Bearer <jwt>`. Auth responses contain token and user. Dates use RFC 3339. Errors use `{"error":"message"}`.

| Method and path | Access | Input and result |
|---|---|---|
| GET /health | Public | 200 status and max_bytes, 503 if DB unavailable |
| POST /auth/register | Public | name, email, password (8+ characters, up to 72 bytes), 201 session |
| POST /auth/login | Public | email, password, 200 session |
| GET /auth/profile | JWT | 200 account details |
| POST /files/upload | JWT | multipart/form-data field file, 201 file metadata |
| GET /files | JWT | Optional q substring and type extension, e.g. ?q=notes&type=pdf, 200 array with active link or null |
| GET /files/:id | Owner | 200 metadata |
| GET /files/:id/download | Owner | 200 binary attachment |
| DELETE /files/:id | Owner | 204 remove file and link |
| POST /files/:id/share | Owner | JSON e.g. {"hours":24}, allowed 1, 24 or 168, 201 token and expires_at |
| GET /files/:id/share | Owner | 200 active link or 404 |
| DELETE /files/:id/share | Owner | 204 revoke |
| GET /share/:token | Public | 200 original_name, size, expires_at |
| GET /share/:token/download | Public | 200 binary attachment |
| GET /dashboard/stats | JWT | 200 files, storage, links, downloads |

Invalid fields or unsupported files return 400, authentication failures 401, duplicate email 409 and oversized files 413. Unknown IDs, other users' files, revoked links and cleaned links return 404. Expired links still in the table return 410. Internal failures return 500. Logout discards the in-memory token. Refresh requires signing in again.

## Tests

<!-- From backend run `go test ./...` and `go vet ./...`. The HTTP integration test skips unless TEST_DATABASE_URL is set. Use a separate empty test database with migration privileges. The test runs migrations outside a transaction and rolls back its test rows. The cleanup query targets all expired links inside that transaction. -->

<!-- ```powershell
$env:TEST_DATABASE_URL = Read-Host 'Disposable PostgreSQL connection URL'
go test -count=1 -v ./...
``` -->

The URL format is `postgres://USER:PASSWORD@HOST:PORT/TEST_DB?sslmode=disable` for local testing. Percent-encode special characters in credentials. Tests use httptest recorders and temporary upload directories.

From frontend run `npm run build` to check TypeScript and bundle the app. For browser testing start the API on 8080 with a disposable database and upload directory. Leave 5173 free, install Chrome and run `npx playwright test`. Playwright starts Vite, creates a random account, uploads example.txt, verifies an anonymous download on a mobile viewport, revokes the link and checks refresh logout. This test leaves its account and file in the test environment.

Import the Postman collection, set email and password as local collection variables, then select a file in the upload request's Body tab. Run requests in order. Scripts capture jwt, id and token. The last two requests revoke and delete the test file. Keep exported collections free of real secrets.

## Implementation walkthrough

1. **Initialization** — Struct tags describe columns and associations. Config loads environment values, opens the connection pool and migrates the schema. Check /health and inspect the three tables.
2. **Authentication** — bcrypt hashes passwords. A Gin middleware closure captures the signing key and validates HS256 and expiration before setting the user ID on the request context. Compare profile requests with and without authorization.
3. **Files** — A limited reader streams multipart bytes into an exclusively created random filename. A deferred function removes incomplete uploads. The owner query scopes IDs to the JWT user. Try a renamed fake PDF and a second account. Downloads copy a fixed byte count and use a SQL increment to avoid lost concurrent updates.
4. **Sharing** — crypto/rand generates 256-bit tokens. PostgreSQL upserts on file_id to rotate links atomically. Generate twice and compare the two URLs.
5. **Cleanup** — A goroutine selects between time.Ticker and context cancellation. Every ten minutes it removes only expired links. Signal cancellation stops the worker and the server drains requests for up to 15 seconds. TestVault moves expiry into the past and calls cleanup directly.
6. **Frontend** — The API client holds the token only in memory. Axios progress tracks bytes sent. Verify a fresh browser session can use the public URL without account access.
7. **Verification** — Unit tests check file validation. HTTP and browser tests exercise request handling, database state and the user journey.
8. **Packaging** — Multi-stage builds separate compilers from runtime images. Compose starts PostgreSQL before the API. Nginx serves React routes and proxies API requests. Validate configuration and repeat the sharing walkthrough after a restart.
<!-- 
## Limits and future work

- Require HTTPS before public deployment. The sample uses local HTTP and disables database TLS. Configure verified TLS for remote PostgreSQL, restrict network exposure, and avoid logging public URLs. Anyone with a link or database token can use it until revocation or expiry.
- JWTs last eight hours. Logging out cannot invalidate an already copied token. Add rate limits, account recovery and server-side session revocation before broader use.
- PDF, PNG, JPG/JPEG, TXT, DOCX and ZIP checks use extensions, initial content detection or ZIP structure. These checks cannot guarantee safe content. Downloads use attachment headers and nosniff. Add malware scanning, disk quotas and archive resource limits for untrusted traffic.
- Disk and SQL changes cannot commit atomically. A crash or failed disk deletion may leave orphaned files. Add a reconciliation job and monitored backups. Storage is local to one server. Keep uploads outside web roots.
- Counts reflect successful server writes for both owner and public downloads. They cannot prove the recipient saved the file. A failed counter update is logged. React buffers each bounded download as a Blob. Dashboard metrics refresh on navigation and local actions. Pagination and periodic refresh would help larger vaults. -->

