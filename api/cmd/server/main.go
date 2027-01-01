package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/suprimkhatri77/ticket-booking-system/api/db"
)

func main() {

	ctx := context.Background()

	// pgx falls back to default settings on an empty URL, so stop here instead
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("Missing database URL")
	}

	pool, err := db.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	// initialize a new mux, it lets us create handlers, routes and calls necessary handlers based on the requested route.
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		// headers must be set before WriteHeader, which sends them
		w.Header().Set("content-type", "application/json")

		// set the response status
		w.WriteHeader(http.StatusOK)

		// json response
		json.NewEncoder(w).Encode(map[string]any{
			"success": true,
		})
	})

	// port
	addr := ":8000"

	// ListenAndServer() listens for request on the port address we pass.
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
