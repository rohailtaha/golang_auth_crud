package api

import (
	"encoding/json"
	"net/http"
)

func SendJsonResponse(w http.ResponseWriter, resp any, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(resp)
}
