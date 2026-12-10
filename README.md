# libfinale

A small concurrent JSON API for managing books, built in Go with PostgreSQL.
## Stack

- **Go** (stdlib `net/http` with Go 1.22+ routing patterns)
- **PostgreSQL** via [pgx/v5](https://github.com/jackc/pgx)
- **Docker / Compose** — containerized app + database, single-command startup
- Structured logging with `log/slog`

## API

| Method | Endpoint          | Description            |
| ------ | ----------------- | ---------------------- |
| POST   | `/add`            | Add a book (JSON body) |
| GET    | `/view/{title}`   | View a single book     |
| GET    | `/viewall`        | List all books         |
| DELETE | `/delete/{title}` | Delete a book by title |

## Run it

Requires only Docker.

```sh
docker compose up --build   # app on :4040, postgres on the internal network
```

Plain `docker compose up` reuses the last built image — pass `--build` after changing Go code.

To reset the database (destroys all data and re-runs `init.sql`):

```sh
docker compose down -v
docker compose up --build
```

Running the binary directly against a local PostgreSQL also works (e.g. `go run ./cmd/web`), but is not the supported path. Flags:

| Flag       | Default     | Description                       |
| ---------- | ----------- | --------------------------------- |
| `-addr`    | `:4040`     | HTTP port the server listens on   |
| `-dbuser`  | `b`         | PostgreSQL role to connect as     |
| `-dbhost`  | `localhost` | PostgreSQL host to connect to     |

Example: `go run ./cmd/web -addr :8080 -dbuser postgres`

## Example usage

```sh
# Add a book
curl -d '{"title":"Deep Work","desc":"Rules for focused success","author":"Cal Newport","pubyear":2016}' \
     -H "Content-Type: application/json" \
     http://localhost:4040/add

# View one / view all
curl http://localhost:4040/view/Deep_Work
curl http://localhost:4040/viewall

# Delete
curl -X DELETE http://localhost:4040/delete/Deep_Work
```

Invalid input is rejected with `400` and a sentinel error; server faults return `500` and are logged with method and URI.

## Known limitations

- The DB connection uses no password — the compose stack sets `POSTGRES_HOST_AUTH_METHOD: trust`, allowing passwordless logins on the internal Docker network. Fine for local development; do not ship this to production.

## Structure

```
cmd/web            HTTP server: routing, handlers, helpers
internal/models    PostgreSQL data layer (BookModel) + sentinel errors
```

## Changelog

### v1.1 (2026-12-10)

- Dockerized the whole stack: `docker compose up --build` starts the API and a PostgreSQL 19 database — no local PostgreSQL installation required
- Multi-stage Dockerfile: Go build stage, then a static binary on a `FROM scratch` image
- The app now waits for the database to pass its `pg_isready` healthcheck before starting
- Book data persists in a named volume; the schema is created automatically by `init.sql` on first launch
- New `-dbhost` flag so the server can target any PostgreSQL host
- Removed `setup.sh` — schema setup now lives in `init.sql` and the compose stack

### v1.01 (2026-11-28)

- Concurrency support, small bug fixes and formatting

### v1.0 (2026-11-27)

- Initial release: JSON API for managing books (`/add`, `/view/{title}`, `/viewall`, `/delete/{title}`) backed by PostgreSQL
