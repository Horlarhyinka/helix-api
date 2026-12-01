package utils

import (
	"encoding/json"
	"helix-api/internal/adapters/http/dtos"
	"net/http"
)

func WriteJSONResponse(h http.ResponseWriter, status int, r dtos.HttpResponse) error {
	h.Header().Set("Content-Type", "application/json; charset=utf-8")
	h.WriteHeader(status)
	return json.NewEncoder(h).Encode(r)
}

func WriteJSONError(h http.ResponseWriter, status int, r dtos.HttpError) error {
	h.Header().Set("Content-Type", "application/json; charset=utf-8")
	h.WriteHeader(status)
	return json.NewEncoder(h).Encode(r)
}
