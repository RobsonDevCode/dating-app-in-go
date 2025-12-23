package errorhandling

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type ApiError struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}

func BadRequest(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	slog.Error("BadRequest", "error", message)
	err := json.NewEncoder(w).Encode(ApiError{
		Error: fmt.Sprintf("BadRequest: %s", message),
		Code:  http.StatusBadRequest,
	})
	if err != nil {
		InternalServerError(w)
	}
}

func InternalServerError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)

	err := json.NewEncoder(w).Encode(ApiError{
		Error: "Internal Server Error: something went wrong on ourside. Please try again later",
		Code:  http.StatusInternalServerError,
	})
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
