package api

import (
	"encoding/json"
	"net/http"
)

type errorResponse struct {
	Error string `json:"error"`
}

func readBody(r *http.Request, v any) error { return json.NewDecoder(r.Body).Decode(v) }
func contentType(w http.ResponseWriter)     { w.Header().Set("Content-Type", "application/json") }
