package events

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suprimkhatri77/ticket-booking-system/api/internal/response"
)

type Handler struct {
	Pool *pgxpool.Pool
}

func (h *Handler) GetEventBySlug(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	slug := r.PathValue("slug")
	log.Printf("slug: %s\n", slug)

	query := `
	SELECT id, name, slug, venue, start_time, end_time, created_at,updated_at FROM events WHERE slug = $1
	`
	type Event struct {
		ID        string    `json:"id"`
		Name      string    `json:"name"`
		Slug      string    `json:"slug"`
		Venue     string    `json:"venue"`
		StartTime time.Time `json:"start_time"`
		EndTime   time.Time `json:"end_time"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}

	var event Event
	err := h.Pool.QueryRow(ctx, query, slug).Scan(&event.ID, &event.Name, &event.Slug, &event.Venue, &event.StartTime, &event.EndTime, &event.CreatedAt, &event.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Printf("slug not found: %v", err)

			response.JSON(w, http.StatusNotFound, response.APIErrorResponse{
				Success: false,
				Message: "Slug doesn't exist",
			})
			return
		}

		log.Printf("error getting the event: %v", err)
		response.JSON(w, http.StatusInternalServerError, response.APIErrorResponse{
			Success: false,
			Message: "Something went wrong",
		})
		return
	}

	response.JSON(w, http.StatusOK, response.APISuccessResponse{
		Success: true,
		Data:    event,
	})
}
