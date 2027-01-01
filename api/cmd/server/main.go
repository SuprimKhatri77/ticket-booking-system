package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/suprimkhatri77/ticket-booking-system/api/internal/db"
	"github.com/suprimkhatri77/ticket-booking-system/api/internal/events"
	"github.com/suprimkhatri77/ticket-booking-system/api/internal/response"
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

	h := &events.Handler{
		Pool: pool,
	}

	// initialize a new mux, it lets us create handlers, routes and calls necessary handlers based on the requested route.
	mux := http.NewServeMux()

	mux.HandleFunc("GET /events/{slug}", h.GetEventBySlug)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		// json response
		response.JSON(w, http.StatusOK, response.APISuccessResponse{
			Success: true,
		})
	})

	// port
	addr := ":8000"

	// ListenAndServer() listens for request on the port address we pass.
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
