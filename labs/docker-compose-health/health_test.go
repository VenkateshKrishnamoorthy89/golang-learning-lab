package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	unavailable := errors.New("dependency unavailable")
	for _, tc := range []struct {
		name                    string
		postgres, redis         error
		status                  int
		wantPostgres, wantRedis string
	}{
		{"healthy", nil, nil, http.StatusOK, "connected", "connected"},
		{"postgres down", unavailable, nil, http.StatusServiceUnavailable, "unavailable", "connected"},
		{"redis down", nil, unavailable, http.StatusServiceUnavailable, "connected", "unavailable"},
		{"both down", unavailable, unavailable, http.StatusServiceUnavailable, "unavailable", "unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := healthHandler(
				func(context.Context) error { return tc.postgres },
				func(context.Context) error { return tc.redis },
			)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
			var got map[string]string
			err := json.Unmarshal(response.Body.Bytes(), &got)
			if err != nil || response.Code != tc.status ||
				got["postgres"] != tc.wantPostgres || got["redis"] != tc.wantRedis {
				t.Fatalf("status %d, body %q, JSON error %v", response.Code, response.Body, err)
			}
		})
	}
}
