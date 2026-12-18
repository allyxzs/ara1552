package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	for path, want := range map[string]string{"/api/health": `"porta":15520`, "/api/demo": "ara1552", "/": "ARA 1552"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s -> %d %s", path, rec.Code, rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/watch", strings.NewReader(`{"year":2026,"items":[{"area":"Health","planned":100,"executed":50}]}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "under_executed") {
		t.Fatalf("watch -> %d %s", rec.Code, rec.Body.String())
	}
}
