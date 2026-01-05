package httpextensions

import (
	"encoding/json"
	"fmt"
	"github.com/RobsonDevCode/hinge-but-better/src/api/errorhandling"
	"github.com/google/uuid"
	"io"
	"log/slog"
	"net/http"
	"strconv"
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

func ResponseStream(w http.ResponseWriter, stream io.ReadCloser, contentType *string, contentLength *int64) {
	defer stream.Close()
	if contentType == nil {
		temp := "image/jpeg"
		contentType = &temp
	}

	w.Header().Set("Content-Type", *contentType)

	if contentLength != nil {
		w.Header().Set("Content-Length", strconv.FormatInt(*contentLength, 10))
	}

	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, stream); err != nil {
		slog.Error("failed to stream image", "error", err)
	}
}

func GetIdFromPath(r *http.Request) (*uuid.UUID, error) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf(fmt.Sprintf("unable to parse id: %v", err))
	}

	return &id, nil
}
