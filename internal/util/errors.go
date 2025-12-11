package util

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Error struct {
	Status      int
	Description string `json:"error"`
}

var ErrNotFound = errors.New("not found")

var (
	StatusBadRequest = Error{
		Status:      http.StatusBadRequest,
		Description: "",
	}
	StatusNotFound = Error{
		Status:      http.StatusNotFound,
		Description: "",
	}
	StatusInternalServerError = Error{
		Status:      http.StatusInternalServerError,
		Description: "",
	}
)

func SendError(w http.ResponseWriter, err Error, description string) {
	err.Description = description
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(err.Status)
	json.NewEncoder(w).Encode(err)
}
