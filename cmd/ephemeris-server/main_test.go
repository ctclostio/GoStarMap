package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEphemerisEndpoints(t *testing.T) {
	srv := NewServer()

	tests := []struct {
		name string
		path string
		fn   func(http.ResponseWriter, *http.Request)
	}{
		{"health", "/health", srv.handleHealth},
		{"catalog", "/catalog", srv.handleCatalog},
		{"state_kepler", "/state?days=0&mode=kepler&lighttime=1&obs_x=1", srv.handleState},
		{"state_nbody", "/state?days=30&mode=nbody", srv.handleState},
		{"belts", "/belts?main=50&kuiper=25", srv.handleBelts},
		{"milkyway", "/milkyway?count=200", srv.handleMilkyWay},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			tc.fn(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("%s returned HTTP %d: %s", tc.path, rec.Code, rec.Body.String())
			}
			var decoded map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
				t.Fatalf("%s invalid JSON: %v", tc.path, err)
			}
		})
	}
}
