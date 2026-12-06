# CV API

A read-only Go API for my personal web CV. It serves one CV in English or Russian from a SQLite database. This pet project is where I practice Go, SQL, testing, and a small set of DDD-inspired design choices on a working application.

## What it demonstrates

- An HTTP API built with Gin, including routing, CORS configuration, and request context propagation.
- An application service that assembles a CV from separate repository queries.
- A repository interface owned by the application layer, with SQLite as its implementation.
- Explicit handling of nullable database fields and their JSON representation.
- Repository tests against temporary SQLite databases with synthetic data; GitHub Actions runs the Go test suite.

## API

```http
GET /api/v1/profile?language=ru
```

`language` accepts `ru` or `en` and defaults to `en` when omitted. The response is a JSON object with `resume`, `projects`, `experiences`, `education`, `proficiencies`, and `skills`. Nullable fields are encoded as their value or `null`; the CV is returned directly, without a `data` wrapper.

## Code structure

| Path | Responsibility |
| --- | --- |
| `cmd/main.go` | Loads configuration, opens SQLite, and connects the repository, application service, handler, and router. |
| `internal/domain` | CV and section types, plus the nullable value type. |
| `internal/application` | The `GetCV` use case and the repository interface it needs. |
| `internal/store/sqlite` | SQL queries, language-code-to-ID mapping, and conversion from SQL values to domain types. |
| `internal/api` | Gin routes, middleware, and the HTTP handler. |
| `internal/config` | Environment-based configuration. |

The application layer depends on its repository interface; the SQLite package implements it. The HTTP handler calls the application service. These are practical DDD-inspired boundaries, not an attempt to implement every DDD pattern. Domain types currently include JSON tags because this API returns `domain.CV` directly.

## Data and tests

The project uses SQLite. The populated database is stored at `data/cv.db` and included in Git. `DATA_SOURCE_NAME` must point to this file (for example, `./data/cv.db` locally or `/app/data/cv.db` on Railway). The application does not create or seed the database on startup. On Railway, do not mount an empty volume over `/app/data`, because that hides the database included with the application. A base `resume` table and separate tables for projects, experience, education, proficiencies, and skills hold the data; language-specific fields live in `_t9n` tables.

Repository tests create a fresh SQLite file in `t.TempDir()`, apply `internal/store/sqlite/schema.sql`, and insert synthetic rows. The current tests cover resume retrieval and rejection of an unsupported language. CI runs the Go test suite on pushes to `main`.
