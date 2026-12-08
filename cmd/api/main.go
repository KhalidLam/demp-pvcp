package main

import (
	"log"
	"net/http"
	"os"

	"github.com/KhalidLam/demp-pvcp/internal/api"
)

func main() {

	port := os.Getenv("PORT")
	if port == "" {
		log.Println("PORT not set, using default 8008")
		port = "8080"
	}

	log.Printf("Server starting on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, api.NewRouter()))

}
