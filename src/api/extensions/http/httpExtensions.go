package httpextensions

import (
	"encoding/json"
	"github.com/RobsonDevCode/hinge-but-better/src/api/errorhandling"
	"log/slog"
	"net/http"
)

type PartialContentResponse struct {
	Successful any
	Failed     any
}

func ResponseOk(w http.ResponseWriter, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		slog.Error("failed to marshal response", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, err := w.Write([]byte(`{"error":"internal_server_error"}`))
		if err != nil {
			errorhandling.InternalServerError(w)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(body)
	if err != nil {
		errorhandling.InternalServerError(w)
	}
}

func ResponseCreated(w http.ResponseWriter, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		slog.Error("failed to marshal response", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, err := w.Write([]byte(`{"error":"internal_server_error"}`))
		if err != nil {
			errorhandling.InternalServerError(w)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_, err = w.Write(body)
	if err != nil {
		errorhandling.InternalServerError(w)
	}
}

func ResponsePartialContent(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusPartialContent)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		errorhandling.InternalServerError(w)
	}
}
