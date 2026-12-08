package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/KhalidLam/demp-pvcp/internal/api"
	"github.com/KhalidLam/demp-pvcp/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	port := os.Getenv("PORT")
	if port == "" {
		log.Println("PORT not set, using default 8008")
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("cannot reach database: %v", err)
	}

	st := store.New(pool)

	log.Printf("Server starting on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, api.NewRouter(st)))
}
