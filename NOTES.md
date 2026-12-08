This notes file will hold all of my thoughts about this project from start to finish 

## Understand the Problem
clients wants to have a project that manage his "residences" and this is a backend project to serve frontend with needed APIs
backend APIs should handle multiple areas:
- Search of residence by name, destination or accommodation type 
- List all residences with order of popularity, price or stock
- Return detail of residence with details all accommodations with photos and other infos 
- Create new residence/accommodations  (bonus)
- Update/edit residence/accommodations (bonus)
- Readme with start/end time 
- One cmd to run the project and include how to use in Readme 
- For order to test E2E we will need a seed of fake data that will run on migration or using 1 cmd line 
- A way to test the performance sorting and pagination in case of major data 

## Assumptions
- The promo price is not required, so it should only apply if its exists, its linked to residence so its apply on all its accommodation 
- For sorting by price, we can sort by price range (min, max) but that will be consider as filter so i will simply sort by lower/higher price that user will pay (in case some promo price exists)
- Stock belongs to accommodations, so the sort by stocks means that user will get the most accommodations available first (highest total stock) 
- I will assume search should be case-insensitive and partial so we get the most results
- To keep things simple i will add accommodation's type as fixed list of types (Cottage and Special)
- The price represent the residence starting from price
- Residence with no accommodation should be hidden on search result, but can be accesisable in Product page
- Also residence with accommodation with no stock (stock=0) should be hiddong on search, a search for Cottage should only return residences with at least one cottage with stock above 0 
- Default sort and pagination if are not send (Default: sort by popularity, page: 1, size: 50)
- Price will be stored as integer cent EURO, fast to sort and need no extra hanlding 

## Data model 
- Residences table:
    - id:                   BIGINT              primary key auto-generated          
    - name:                 text                NOT NULL
    - destination:          text                NOT NULL
    - description:          text                            ## empty string allowed 
    - popularity_index:     integer             NOT NULL    ## 0–100, higher = more popular
    - price:                integer             NOT NULL    ## > 0 and starting from price
    - price_promo:          integer             nullable    ## > 0 and < price and null = no promo
    - created_at:           timestampz          NOT NULL    default now()
    - updated_at:           timestampz          NOT NULL    default now()

- accommodations table: 
    - id:               BIGINT           primary key               
    - residence_id:     BIGINT           NOT NULL   fk -> residences.id, ON DELETE CASCADE
    - name:             text             NOT NULL
    - type:             text             NOT NULL    enum (Cottage, Special)
    - stock:            integer          NOT NULL    >= 0
    - max_capacity:     integer          NOT NULL    > 0
    - created_at:       timestampz       NOT NULL    default now()
    - updated_at:       timestampz       NOT NULL    default now()


- accommodation_photos table:
    - id    BIGINT              primary key
    - accommodation_id:         BIGINT      NOT NULL    fk -> accommodations.id, ON DELETE CASCADE
    - url:       text           NOT NULL    ## validat format in the API    
    - position:     integer     NOT NULL    ## >= 0, 0 = main photo
    -                   UNIQUE (accommodation_id + position) ## cant have two main photos

## API design 
Endpoints: 
- GET    /api/v1/residences                                  ->  list or search  (example ?q=&destination=casablanca&sort=price&order=asc&page=2&size=20 )
- GET    /api/v1/residences/{id}                             ->  get one residence       
- POST   /api/v1/residences                                  ->  create                  
- POST   /api/v1/accommodations                              ->  create     (residence_id is sent in body and photos also as array of urls)       
- PATCH  /api/v1/residences/{id}                             ->  update                  
- PATCH  /api/v1/accommodations/{id}                         ->  update                  

Search & Params: 
since we will only include search by name, destinamtion or type, so user can use one or combined search with all three params
so its better to separate the two params q and destination and we can combine them if needed in sql query 
if one of params has invalid value we return error (400) and if its absent we use default values 


- q: for search that match name case-insensitive
- destination: an exact filter case-insensitive cities names like Paris
- type: an exact filter for cottage and special 
- sort: sort result by price (default asc) OR popularity (default desc) OR stock (default desc) and sort by id as second sort 
- page: number of the page (min:1 - max:100)  
- size: number of total residence returned
- order: asc, desc 

Responses: 
search and list of residence return id, main photo (photo at position 0 of the first residence's accommodation), name, destination, price, promo price + metadata (current_page, total_pages, size or returned results)
fetch one residence return all residence fields + all accommodation with photos 
returned JSON is on snack_case

Errors:
one generic error response for now, something went wrong with 500 http code and for others smt like
{
    "errors": {
        "code": "invalid_param", "message": "sort must be on of: popularity, price, stock"
    } 
}


## Tech choices 
Language: Go v1.22
Http router: chi just preferable, but we can work with standard library
Database: PostgreSQL
Database access: pgx + writting SQL 
Migration and Seed: sql file that will run with docker start OR golang-migrate as alternative
Tests: Unit tests & integration tests (Go testing and httptest)
Running: Docker compose and one cmd to start all, check healthcheck and database is ready
Config: env variables only
Logging: log from standard library

## Performance
Sort & index:
- sort by popularity    -> index on (popularity_index, id)
- sort by price         -> exp index on COALESCE(price_promo, price), id
- sort by stock         -> SUM(stock) per residence then sort
- filter by type        -> index on accommodations (residences_id, type)
- filter by destination -> index on lower(destination)
- search by name        -> useing pg_trgm + GIN index (WHERE name ILIKE '%pari%')

Queries:
- to fetch one product page we will use one query that builds the JSON in SQL to get the residence details + all accommodations with there photos 
- pagination using limit and offset 
- Count(*) for total_items 
- to get images on listing page, we will use LATERAL join to the main query 
- will use EXPLAIN ANALYSES if need to check query performance 

## Testing strategy
Unit tests:
- test params parsing and validation: use cases when we return default values and others when param i invalid 
- body validation for create/update (promo < price OR valid type OR urls)

Integration tests:
- Fetch of data with change of pagination 

Notes:
- each test should be independent and create new fresh tables and running with transaction


## Use of AI 
some decision i toke after checking with AI
- use of "pg_trgm + GIN for partial search"
- using of cents for price instead of float
- for naming the routes and decide if i should use flat or nested routes


## Known limit & possible improvments

- not auth or permissions for write endpoints 
- count(*) at scale 
- use search engine like ES 
- caching for popular search 
- rate limiting


---------------------------------------------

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
