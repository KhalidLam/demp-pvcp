# demp-pvcp

Backend API for searching holiday residences and showing their product page:
residences in Europe, each with several accommodations (cottage or special)
that have photos.

Go · PostgreSQL · Docker Compose. Design decisions and personal note are in
[NOTES.md](NOTES.md).

## Time spent

| Start | End |
|---|---|
| _2026-12-08 10:00_ | _2026-12-08 15:45_ |

## Run it

Requirements: Docker (with Docker Compose).

```bash
docker compose up --build
```

Or, with make: `make up` (`make down` stops everything and deletes the database).

This starts PostgreSQL, creates the schema and sample data on the first run,
waits until the database is healthy, then starts the API on
**http://localhost:8080**.

```bash
curl localhost:8080/health
```

To reset the database (needed after changing the SQL files in `db/init`,
which only run on an empty database):

```bash
docker compose down -v
```

## Run the tests

Requirements: Docker and Go 1.27+.

```bash
make test
```

This starts the database container if needed and runs unit and integration
tests. Integration tests create their own temporary databases (seeded with
`internal/testdb/seed.sql`) and drop them afterwards, so development data is
never touched. Without a database, `go test ./...` runs the unit tests and
skips the integration tests.

Other commands: `make test-unit` (no database), `make cover` (total coverage),
`make up`, `make down`.

## Measure performance

```bash
make seed-large   # adds ~100k generated residences to the dev database (re-runnable)
```

Results and analysis: [NOTES.md, section 6](NOTES.md#6-performance).
`make down` removes the generated data with the rest of the database.


## API

All prices are **integer cents in EUR** (`45000` = 450.00 €). JSON fields use
`snake_case`.

### `GET /api/v1/residences`: search and list

| Param | Values | Default |
|---|---|---|
| `q` | text, partial and case-insensitive match on the name | none |
| `destination` | text, exact and case-insensitive | none |
| `type` | `cottage`, `special` | none |
| `sort` | `popularity`, `price`, `stock` | `popularity` |
| `order` | `asc`, `desc` | `desc` for popularity and stock, `asc` for price |
| `page` | integer ≥ 1 | `1` |
| `size` | integer 1–100 | `50` |

A missing parameter gets its default; an invalid one returns `400`.
Only residences with at least one accommodation in stock are listed (of the
requested type, when `type` is given). `price` sorts by the price the customer
pays: the promo price if there is one, otherwise the normal price. `stock`
sorts by the total stock of all accommodations.

```bash
curl "localhost:8080/api/v1/residences?destination=biarritz&type=cottage&sort=price&page=1&size=10"
```

```json
{
  "data": [
    {
      "id": 1,
      "name": "Résidence Les Mouettes",
      "destination": "Biarritz",
      "popularity_index": 87,
      "price": 45000,
      "price_promo": 39900,
      "effective_price": 39900,
      "total_stock": 11,
      "main_photo": "https://picsum.photos/seed/studio-0/800/600"
    }
  ],
  "pagination": { "page": 1, "size": 10, "total_items": 1, "total_pages": 1 }
}
```

### `GET /api/v1/residences/{id}`: product page

The residence with all its accommodations and their photos (ordered by
position, `0` = main photo).

```bash
curl localhost:8080/api/v1/residences/1
```

```json
{
  "id": 1,
  "name": "Résidence Les Mouettes",
  "price": 45000,
  "price_promo": 39900,
  "destination": "Biarritz",
  "description": "Residence facing the ocean, 5 minutes from the beach.",
  "popularity_index": 87,
  "accommodations": [
    {
      "id": 1,
      "name": "Studio 2 personnes",
      "type": "special",
      "stock": 8,
      "max_capacity": 2,
      "photos": [
        { "url": "https://picsum.photos/seed/studio-0/800/600", "position": 0 },
        { "url": "https://picsum.photos/seed/studio-1/800/600", "position": 1 }
      ]
    }
  ]
}
```

(Shortened: residence 1 has two more accommodations.)

### Create and update (bonus)

| Method | Route | Success |
|---|---|---|
| POST | `/api/v1/residences` | 201, the product page, `Location` header |
| PATCH | `/api/v1/residences/{id}` | 200, the product page |

POST creates a residence with its accommodations and photos in one
transaction. PATCH changes only the residence fields that are sent.

```bash
curl -i -X POST localhost:8080/api/v1/residences \
  -H 'Content-Type: application/json' \
  -d '{"name":"Les Pins","destination":"Biarritz","popularity_index":70,
       "price":20000,"price_promo":18000,
       "accommodations":[{"name":"Cottage Pins","type":"cottage","stock":4,"max_capacity":6,
                          "photos":["https://picsum.photos/seed/pins-0/800/600"]}]}'

curl -X PATCH localhost:8080/api/v1/residences/1 \
  -H 'Content-Type: application/json' -d '{"popularity_index":90}'
```

The value rules are the database CHECK constraints (prices in cents above 0,
`price_promo` lower than `price`, popularity 0 to 100, type `cottage` or
`special`, stock 0 or more, capacity above 0). A broken rule returns 422 with
its name, e.g. `invalid values: promo_lower_than_price`.

### Errors

Every error has the same shape:

```json
{ "error": { "code": "invalid_params", "message": "sort must be one of: popularity, price, stock" } }
```

| Status | Code | When |
|---|---|---|
| 400 | `invalid_body` | body is not valid JSON |
| 404 | `not_found` | unknown residence id |
| 422 | `validation_error` | missing name or destination, or a database rule is broken |
| 500 | `internal_error` | unexpected error (details are logged, not returned) |
| 503 | `database_unavailable` | `/health` when the database is down |

## Project structure

```
cmd/api/             entry point: reads config, connects to Postgres, starts the server
internal/api/        HTTP layer: routes, handlers, query parameter parsing, JSON responses
internal/store/      data layer: SQL queries with pgx
internal/model/      structs returned by the API and request bodies
internal/testdb/     test helper: a fresh seeded database per test package
db/init/             schema and sample data, run by Postgres on first start
```
