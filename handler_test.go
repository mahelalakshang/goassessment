package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloWorldHandler(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantMsg    string
		wantErr    string
	}{
		{"ValidName_Alice", "Alice", http.StatusOK, "Hello Alice", ""},
		{"ValidName_bob", "bob", http.StatusOK, "Hello bob", ""},
		{"InvalidName_Zane", "Zane", http.StatusBadRequest, "", "Invalid Input"},
		{"InvalidName_nancy", "nancy", http.StatusBadRequest, "", "Invalid Input"},
		{"EmptyName", "", http.StatusBadRequest, "", "Invalid Input"},
		{"NonAlphabet", "123", http.StatusBadRequest, "", "Invalid Input"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/hello-world?name="+tt.query, nil)
			rec := httptest.NewRecorder()

			HelloWorldHandler(rec, req)
			res := rec.Result()
			defer res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, res.StatusCode)
			}

			var resp MessageResponse
			if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if tt.wantMsg != "" && resp.Message != tt.wantMsg {
				t.Errorf("expected message %q, got %q", tt.wantMsg, resp.Message)
			}
			if tt.wantErr != "" && resp.Error != tt.wantErr {
				t.Errorf("expected error %q, got %q", tt.wantErr, resp.Error)
			}
		})
	}
}
