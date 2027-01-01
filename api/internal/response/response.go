package response

import (
	"encoding/json"
	"log"
	"net/http"
)

type APISuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

type APIErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func JSON(w http.ResponseWriter, status int, data any) {

	body, err := json.Marshal(data)
	if err != nil {
		log.Printf("json marshal failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	if _, err = w.Write(body); err != nil {
		log.Printf("failed to send response body: %v", err)
	}

}
