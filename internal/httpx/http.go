package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"vyshmarket/internal/apperror"
	"vyshmarket/internal/validation"
)

const maxBodySize = 64 * 1024

func WithUser(handle func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
		if userID == "" {
			WriteError(w, http.StatusBadRequest, "X-User-ID is required")
			return
		}
		if !validation.UserID(userID) {
			WriteError(w, http.StatusBadRequest, "invalid X-User-ID")
			return
		}
		handle(w, r, userID)
	}
}

func ReadJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			WriteError(w, http.StatusRequestEntityTooLarge, "request body is too large")
		} else {
			WriteError(w, http.StatusBadRequest, "cannot read request body")
		}
		return false
	}
	if !utf8.Valid(body) || json.Unmarshal(body, dst) != nil {
		WriteError(w, http.StatusBadRequest, "invalid JSON")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response: %v", err)
	}
}

func WriteError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func Respond(w http.ResponseWriter, status int, value any, err error) {
	switch {
	case err == nil:
		writeJSON(w, status, value)
	case errors.Is(err, apperror.ErrInvalidAmount), errors.Is(err, apperror.ErrInvalidDescription):
		WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperror.ErrNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, apperror.ErrAccountExists), errors.Is(err, apperror.ErrBalanceLimit):
		WriteError(w, http.StatusConflict, err.Error())
	default:
		log.Printf("request failed: %v", err)
		WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
