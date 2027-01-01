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

	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	// initialize a new mux, it lets us create handlers, routes and calls necessary handlers based on the requested route.
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		/*
		 this has to be before we do WriteHeader() or else the header won't set because the header is already sent when we do WriteHeader() so doing Header().Set() after it won't make nay difference since the header has already been written and sent.
		*/
		// since the response is a json, It's good that we set the content-type of the response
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
