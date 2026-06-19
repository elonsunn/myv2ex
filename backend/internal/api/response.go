package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// writeJSON serializes data as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

// writeError sends a JSON error body like {"error": "..."}.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

// decodeJSON reads the request body into dst, rejecting unknown fields.
// It returns false (and writes a 400) when the body is invalid.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return false
	}
	return true
}

// paginationParams reads ?page= and ?limit= and returns SQL limit/offset.
func paginationParams(r *http.Request) (limit, offset, page int32) {
	page = int32(atoiDefault(r.URL.Query().Get("page"), 1))
	if page < 1 {
		page = 1
	}
	limit = int32(atoiDefault(r.URL.Query().Get("limit"), 20))
	if limit < 1 || limit > 50 {
		limit = 20
	}
	offset = (page - 1) * limit
	return limit, offset, page
}

func atoiDefault(s string, fallback int) int {
	if s == "" {
		return fallback
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return v
}
