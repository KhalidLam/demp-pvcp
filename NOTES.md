# NOTES

This notes file holds my thoughts about this project from start to finish:
how I understood the brief, the decisions I took and why, and what I would
improve with more time.

## 1. Understanding of the problem

A client owns several holiday residences in Europe and is rebuilding their
website. This project is the backend: an API that serves the future frontend.

Features:
- Search residences by name, destination or accommodation type
- List the results sorted by popularity, price or stock, with pagination
- Product page: one residence with all its accommodations and their photos
- (Bonus) Create and update residences and accommodations

Non-functional requirements from the brief:
- Starts with one command (Docker Compose)
- Tests (coverage is graded)
- Performance of queries, sorting and pagination
- README with start/end time; this NOTES.md

## 2. Assumptions

The brief leaves these open; here is what I decided.

- **Promo price** is optional (`NULL` = no promo). It belongs to the residence.
- **Sorting by price** uses the price the customer pays: the promo price when
  there is one, otherwise the normal price (`COALESCE(price_promo, price)`).
  A price range would be a filter, not a sort, so it is not part of the sort.
- **Price** is the residence's "starting from" price (the brief puts the price
  on the residence, not on each accommodation).
- **Prices** are stored as integer cents in EUR (no float rounding errors).
- **Stock** belongs to accommodations, so "sort by stock" sorts residences by
  their **total** stock (sum over all accommodations).
- **Search** on the name is partial and case-insensitive ("mont" finds
  "Montmartre").
- **Destination** is an exact, case-insensitive filter ("biarritz" = "Biarritz").
- **Accommodation type** is a fixed list: `cottage`, `special` (from the brief).
- **Hidden from search**: residences without any accommodation, and residences
  without any accommodation in stock. When filtering by type, at least one
  accommodation *of that type* must be in stock. The product page still works
  for every residence.
- **Defaults**: sort by popularity, page 1, 50 results per page (max 100).
- **Parameters**: an absent parameter gets its default; a parameter that is
  present but invalid returns 400 with a clear message.

## 3. Data model

```
residences 1 ── * accommodations 1 ── * accommodation_photos
```

**residences**

| Column | Type | Rules |
|---|---|---|
| id | BIGINT identity | primary key |
| name | TEXT | NOT NULL |
| destination | TEXT | NOT NULL |
| description | TEXT | nullable |
| popularity_index | INTEGER | NOT NULL, 0–100, higher = more popular |
| price | INTEGER | NOT NULL, > 0, cents |
| price_promo | INTEGER | nullable, > 0 and < price, cents |
| created_at, updated_at | TIMESTAMPTZ | NOT NULL, default now() |

**accommodations**

| Column | Type | Rules |
|---|---|---|
| id | BIGINT identity | primary key |
| residence_id | BIGINT | NOT NULL, FK → residences, ON DELETE CASCADE |
| name | TEXT | NOT NULL ("Studio 2 personnes"…) |
| type | TEXT | NOT NULL, CHECK IN ('cottage', 'special') |
| stock | INTEGER | NOT NULL, >= 0 |
| max_capacity | INTEGER | NOT NULL, > 0 |
| created_at, updated_at | TIMESTAMPTZ | NOT NULL, default now() |

**accommodation_photos**

| Column | Type | Rules |
|---|---|---|
| id | BIGINT identity | primary key |
| accommodation_id | BIGINT | NOT NULL, FK → accommodations, ON DELETE CASCADE |
| url | TEXT | NOT NULL (format to be validated in the API) |
| position | INTEGER | NOT NULL, >= 0, 0 = main photo |
| | | UNIQUE (accommodation_id, position) |

Decisions:
- **The database enforces the rules** with CHECK, NOT NULL, FK and UNIQUE
  constraints, so bad data cannot get in even if the API has a bug.
- **Type as TEXT + CHECK** instead of a Postgres ENUM: adding a type later is a
  simple migration.
- **ON DELETE CASCADE**: accommodations and photos mean nothing without their parent.
- **Integer ids** rather than UUIDs: simpler and smaller to index.
- **No users/permissions tables**: out of scope (see known limits).
- **No stored total stock column**: computed with SUM() when needed, so it can
  never be out of sync.
- `updated_at` is not updated automatically: an UPDATE must set it (or a
  trigger could do it).

## 4. API design

| Method | Route | Status |
|---|---|---|
| GET | `/health` | done (pings the database, 503 when it is down) |
| GET | `/api/v1/residences` | done: search + list |
| GET | `/api/v1/residences/{id}` | done: product page |
| POST | `/api/v1/residences` | bonus |
| PATCH | `/api/v1/residences/{id}` | bonus |
| POST | `/api/v1/residences` | done (bonus): residence + accommodations + photos in one body |
| PATCH | `/api/v1/residences/{id}` | done (bonus): residence fields only |

- **One endpoint for search and list**: search is filters, list is sort and
  pagination on the same results.
- **`/api/v1` prefix**: lets a v2 change the contract without breaking the frontend.
- **Separate `q` and `destination`**: one parameter per criterion of the brief,
  predictable results (`q=par` would otherwise match "Paris" and "Domaine du
  Parc"). A single search box over name and destination is a possible improvement.
- **Flat routes for accommodations** (`POST /accommodations` with `residence_id`
  in the body): create and update share the same base URL. The nested route
  `POST /residences/{id}/accommodations` was considered.
- **PATCH** rather than PUT: only the sent fields change.
- **List response**: light cards (id, name, destination, popularity, price,
  promo price, effective price, total stock, main photo) plus pagination info
  (page, size, total_items, total_pages). The product page returns everything.
- **Main photo** of a card: the first photo (by position) of the first
  accommodation (by id) that has one; `null` when there is no photo.
- **Empty lists** are `[]`, never `null` (data, accommodations, photos).
- **Errors** always have the same shape:
  `{"error": {"code": "invalid_params", "message": "..."}}`. 500 errors return a
  generic message; the real error is only logged.

Full parameter list and examples: see the README.

## 5. Tech choices

| Choice | Why | Alternatives considered |
|---|---|---|
| Go 1.27 | The team's preferred language; the standard library covers HTTP, JSON and tests | PHP (accepted by the brief) |
| chi router | Small, compatible with `net/http`, adds route groups and middleware (logger, panic recovery) | Standard library router (handles `{id}` since Go 1.22) |
| PostgreSQL 17 | Relational data, CHECK constraints, expression and trigram indexes | MySQL (nothing extra here), SQLite (less realistic), MongoDB (awkward for sorting by total stock and updating one accommodation) |
| pgx + hand-written SQL | Full control over the queries, which are graded | An ORM (GORM) hides the queries and makes N+1 easy |
| SQL files run by Postgres on first start | Simplest, no extra tool | golang-migrate for versioned migrations in production |
| Docker Compose | One command; the API waits for the database healthcheck | — |
| Environment variables only | Same code locally and in Docker; Compose sets them | Config files, .env libraries |
| `log` from the standard library | Enough for this size | `log/slog` for structured logs |

Code structure: `cmd/api` (wiring) → `internal/api` (HTTP) → `internal/store`
(SQL) → PostgreSQL. Each layer only knows the one below it: handlers never see
SQL, the store never sees HTTP. `main` builds the dependencies (pool → store →
router) and passes them in.

## 6. Performance

Indexes:

| Index | Serves |
|---|---|
| `residences (popularity_index, id)` | sort by popularity, both directions |
| `residences ((COALESCE(price_promo, price)), id)` | sort by effective price (expression index: the query must use the exact same expression) |
| `residences USING GIN (name gin_trgm_ops)` | partial name search `ILIKE '%q%'` (a B-tree cannot serve a leading `%`) |
| `residences (lower(destination))` | destination filter |
| `accommodations (residence_id, type)` | foreign key index (Postgres does not create one), product page, type filter inside `EXISTS` |
| `accommodation_photos UNIQUE (accommodation_id, position)` | foreign key index, photos ordered by position |

- Sort indexes are `(value, id)` in ascending order: Postgres reads a B-tree in
  both directions, so one index serves ASC and DESC (the id tie-breaker always
  goes in the same direction as the sort).
- GIN rather than GiST for trigrams: faster reads, slower writes; this API is
  read far more than it is written. Trigrams need at least 3 characters to use
  the index.
- No index on `type` alone: only 2 values (low cardinality), Postgres would
  read the table anyway.
Queries:
- **Product page: 3 simple queries** (residence, its accommodations, all their
  photos with `accommodation_id = ANY($1)`), then photos are attached in Go.
  Always 3 queries whatever the number of accommodations, so no N+1. I first
  planned one query building the JSON in SQL; 3 queries are easier to read,
  test and map to Go structs, for one extra round trip.
- **List: 2 queries.** A `COUNT(*)` with the same filters, then the page.
  Total stock comes from a `LATERAL` subquery. The main photo is looked up
  **after** the page is cut (outer query), so only for the 50 rows returned,
  not for every matching residence.
- **Stable pagination**: every sort ends with `id`, so rows with the same value
  never appear on two pages.
- **Offset pagination** (`LIMIT/OFFSET`): simple and allows jumping to a page.
  Limit: Postgres reads and discards all skipped rows, so deep pages get slower.
- **Safe SQL**: every user value is a `$n` placeholder. `ORDER BY` cannot use
  placeholders, so it is built from a whitelist map of sort expressions. `%`
  and `_` are escaped in the name search.

### Measurements

Data: `make seed-large` (100 000 residences, ~245 000 accommodations,
~465 000 photos, 30 destinations). Plans: `EXPLAIN ANALYZE`. API times: `curl`
on a laptop, median of 3, including JSON encoding and the `COUNT`.

| Request | Plan | SQL (page query) | API total |
|---|---|---|---|
| List, popularity (default) | Index Scan Backward on `residences_popularity_idx`, stops after 50 rows | 1.9 ms | 30 ms |
| List, price | Index Scan on `residences_price_idx` (expression index) | 1.8 ms | 24 ms |
| List, name search, rare value (`q=12345`) | Bitmap Index Scan on `residences_name_trgm_idx` | 0.2 ms | 2 ms |
| List, name search, common word (`q=moulin`) | Popularity index: 1 name in 12 matches, so reading in popularity order finds 50 quickly (the planner's choice) | 1.7 ms | 37 ms |
| List, destination + type + price | Price index + `EXISTS` on `(residence_id, type)` | 2.5 ms | 32 ms |
| List, stock | Sums the stock of every matching residence, then sorts | 406 ms | 310 ms |
| List, page 1000 (offset 49 950) | Reads and discards 49 950 rows | 404 ms | 358 ms |
| `COUNT` (no filter / destination + type) | Parallel scan + hash semi-join | 46 ms / 33 ms | (included above) |
| Product page (3 queries) | Primary key + `(residence_id, type)` + `(accommodation_id, position)` | < 0.1 ms each | 2 ms |

What I changed after measuring: the main photo `LATERAL` was first computed
for every matching residence before `LIMIT`. Moving it after the page is cut
took the stock sort from **1.5 s to 0.4 s**, the deep page from **750 ms to
400 ms**, and page 1 from 1.9 ms to 1.1 ms in isolation.

What is still slow, and the fix I would apply:
- **Sort by stock (~0.3–0.4 s)**: total stock is computed for every matching
  residence, so no index can serve it. Fix: a stored `total_stock` column on
  residences, kept up to date by a trigger on accommodations, with an index
  `(total_stock, id)`; it would then be as fast as the popularity sort.
  (A `GROUP BY` aggregation measured 128 ms but would slow the other sorts if
  used for all of them.)
- **Deep pages (~0.4 s at page 1000)**: inherent to `OFFSET`. Fix: keyset
  pagination. Real users rarely go past a few pages.
- **`COUNT` (~30–45 ms per request)**: scans the matching rows. Fix: cache it
  per filter set for a short time, or return an estimate / a "has next page"
  flag instead of an exact total.

## 7. Testing strategy

- **Unit tests** (no database): query parameter parsing and validation, 24
  table-driven cases (defaults, each invalid value, combinations).
- **Store integration tests** against a real PostgreSQL: product page (fields,
  order of accommodations and photos, `[]` for empty lists, not found), every
  sort in both directions, ties, each filter, filters combined, LIKE escaping,
  pages that never overlap, card fields, unknown sort refused.
- **HTTP tests** with `httptest` through the real router: status codes,
  content type, error body, `[]` instead of `null`, pagination numbers.
  - **Write tests**: create and update through the router on a second
  database, so writes never change what the read tests expect (photo order,
  rollback on a bad accommodation, 404, 422 from a database constraint).
- **Isolation**: each test package gets its own fresh database created from the
  real schema plus a test seed of 14 residences built around the edge cases,
  dropped at the end. Packages run in parallel without touching each other or
  the development data.
- `make test` runs everything. Coverage (`make cover`): about 82% of statements.
- **Not covered**: the "database failed → 500" branches (would need a failing
  database), and `main.go`.

## 8. Use of AI

I used Claude (Anthropic) as a mentor and pair programmer during a first
practice pass on this project, then did the timed implementation myself.

- **How**: I wrote these notes and the design myself, and asked the AI to
  review each section. For the code, I wrote the first steps (skeleton, Docker,
  schema, product page) with its reviews, then, to save time, it wrote parts
  (parameter parsing, the list query, the tests) that I reviewed and asked it
  to explain until I could explain them myself.
- **Decisions the AI influenced**:
  - pg_trgm + GIN index for the partial name search
  - prices as integer cents instead of floats
  - 3 queries for the product page instead of one JSON query
  - a whitelist for `ORDER BY`, and escaping `%`/`_` in the search
  - one test database per package so tests can run in parallel
- **Where I decided differently**: flat routes for accommodations (the AI
  suggested nested routes); keeping `ListenAndServe` without timeouts and
  without a transaction around the product page queries, to keep the scope
  small (both noted below).
- **How I checked**: running the code against a seeded database, tests for
  each rule, reading the PostgreSQL documentation for indexes.

## 9. Known limits and possible improvements

Security and operations:
- No DELETE endpoints (not asked), no endpoint to update one accommodation.
- Validation messages come from constraint names: clear for a developer, not
  for an end user. A validation layer in Go would give friendlier messages.
- No authentication on the write endpoints. In production: an API key for a
  back office, or JWT with an admin role. Search and product pages stay public.
- No server timeouts or graceful shutdown (`http.ListenAndServe`). In
  production: `http.Server` with timeouts (slow-client protection) and
  shutdown on SIGTERM.
- Database password in `docker-compose.yml`: fine locally, a secret manager in
  production.
- No rate limiting.

Data and queries:
- The product page runs 3 queries without a transaction: a concurrent edit
  could mix two moments. Fix: one `REPEATABLE READ` read-only transaction.
- Offset pagination gets slower on deep pages → keyset (cursor) pagination
  with `WHERE (value, id) > (last_value, last_id)`.
- `COUNT(*)` costs about a second search per request → estimate or cache it at scale.
- Sorting by stock computes SUM for every matching residence → a stored
  `total_stock` column kept up to date by a trigger, if it becomes slow.
- Migrations are init scripts that only run on an empty database →
  golang-migrate.

Features:
- Typo-tolerant search (`pg_trgm` similarity) or a search engine
  (Meilisearch, Elasticsearch).
- One search box over name and destination; a `GET /destinations` endpoint
  for a dropdown.
- Caching of popular searches.

---------------------------------------------
##Commands and things i noted during implementation

init and install dep: 

-> go mod init github.com/KhalidLam/demp-pvcp
-> go get github.com/go-chi/chi/v5
-> go get github.com/jackc/pgx/v5

run it:

-> PORT=8080 go run ./cmd/api
-> 

Docker cmd:
-> docker compose config -q         # check 
-> docker compose up -d db          # start in the background
-> docker compose logs db           # look for errors in your SQL files
-> docker compose down -v           # -v remove volumes

-> docker compose down -v && docker compose up -d db && docker compose logs db
-> docker compose exec db psql -U app -d residences -c "SELECT count(*) FROM
accommodation_photos;"

Connect Go to Postgres:

DATABASE_URL=postgres://app:app@localhost:5432/residences?sslmode=disable

-> go get github.com/jackc/pgx/v5

-> PORT=8080 DATABASE_URL=postgres://app:app@localhost:5432/residences?sslmode=disable go run ./cmd/api


Running tests:
-> go test ./internal/api/ -v
-> go test ./internal/api/ -coverprofile=cover.out && go tool cover -func=cover.out

-> make test

## NOTE: run claude to add integration tests for store and HTTP handlers
