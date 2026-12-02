package service

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/edgorman/webapp-template/services/backend/internal/api"
	"github.com/edgorman/webapp-template/services/backend/internal/entity"
)

const maxRequestBody = 1 << 20

func readJSON(w http.ResponseWriter, r *http.Request, into any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRequestBody))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return false
	}
	if err == nil {
		err = json.Unmarshal(body, into)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, api.ErrorResponse{Error: message})
}

func writeValidationError(w http.ResponseWriter, err error) {
	var invalid entity.ValidationError
	if errors.As(err, &invalid) {
		writeError(w, http.StatusBadRequest, invalid.Error())
		return
	}
	writeError(w, http.StatusBadRequest, "invalid request body")
}

func badRequest(w http.ResponseWriter, _ *http.Request, err error) {
	var invalid *api.InvalidParamFormatError
	if errors.As(err, &invalid) {
		switch invalid.ParamName {
		case "limit":
			writeError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		case "startAfter":
			writeError(w, http.StatusBadRequest, "startAfter must be an RFC3339 timestamp")
			return
		}
	}
	writeError(w, http.StatusBadRequest, "invalid request")
}
