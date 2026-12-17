package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1312"`) ||
		!strings.Contains(rec.Body.String(), `"porta":13120`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndAudit(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "MUS-0005") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"records":[{"id":"X1","title":"Vase","creator":"","year":0,"format":"swf","checksum":"","location":"","rights":"unknown"}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/audit", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"critical"`) ||
		!strings.Contains(rec.Body.String(), "high_format_risk") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/audit", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/audit", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET audit should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1312") {
		t.Fatal("page")
	}
}
