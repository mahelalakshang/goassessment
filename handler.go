package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode"
)

// Response structures
type MessageResponse struct {
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

func HelloWorldHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	// Validate empty or missing name
	if strings.TrimSpace(name) == "" {
		writeError(w, http.StatusBadRequest, "Invalid Input")
		return
	}

	firstRune := []rune(name)[0]
	if !unicode.IsLetter(firstRune) {
		writeError(w, http.StatusBadRequest, "Invalid Input")
		return
	}

	// Convert to lowercase for comparison
	lower := unicode.ToLower(firstRune)
	if lower >= 'a' && lower <= 'm' {
		writeJSON(w, http.StatusOK, MessageResponse{Message: "Hello " + name})
		return
	}

	writeError(w, http.StatusBadRequest, "Invalid Input")
}

func writeJSON(w http.ResponseWriter, status int, data MessageResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, MessageResponse{Error: msg})
}
