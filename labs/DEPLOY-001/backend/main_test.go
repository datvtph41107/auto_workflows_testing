package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	routes().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	var got healthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/json" || got != (healthResponse{"ok", "deploy001-backend", revision}) {
		t.Fatalf("unexpected health: %d %+v", w.Code, got)
	}
}
func TestVersion(t *testing.T) {
	w := httptest.NewRecorder()
	routes().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/version", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/plain; charset=utf-8" || w.Body.String() != revision+"\n" {
		t.Fatalf("unexpected version: %d %q", w.Code, w.Body.String())
	}
}
func TestOtherRoutes(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		status       int
	}{{"POST", "/health", 405}, {"POST", "/version", 405}, {"GET", "/unknown", 404}} {
		w := httptest.NewRecorder()
		routes().ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d", tc.method, tc.path, w.Code)
		}
	}
}
