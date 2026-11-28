# libfinale

A small concurrent JSON API for managing books, built in Go with PostgreSQL.
## Stack

- **Go** (stdlib `net/http` with Go 1.22+ routing patterns)
- **PostgreSQL** via [pgx/v5](https://github.com/jackc/pgx)
- Structured logging with `log/slog`

## API

| Method | Endpoint          | Description            |
| ------ | ----------------- | ---------------------- |
| POST   | `/add`            | Add a book (JSON body) |
| GET    | `/view/{title}`   | View a single book     |
| GET    | `/viewall`        | List all books         |
| DELETE | `/delete/{title}` | Delete a book by title |

## Run it

Requires Go and a local PostgreSQL installation.

```sh
./setup.sh                  # creates the DB + table (safe to re-run)
go run ./cmd/web            # listens on :4040
```

Flags:

| Flag       | Default  | Description                     |
| ---------- | -------- | ------------------------------- |
| `-addr`    | `:4040`  | HTTP port the server listens on |
| `-dbuser`  | `b`      | PostgreSQL role to connect as   |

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

- The DB connection uses no password — it relies on local trust/peer auth for the `-dbuser` role (default: `b`).

## Structure

```
cmd/web            HTTP server: routing, handlers, helpers
internal/models    PostgreSQL data layer (BookModel) + sentinel errors
```