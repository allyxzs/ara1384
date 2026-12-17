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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1384"`) ||
		!strings.Contains(rec.Body.String(), `"porta":13840`) {
		t.Fatal(rec.Body.String())
	}
}
func TestDemoAndCreate(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "bordado") || !strings.Contains(rec.Body.String(), `"richness":78`) {
		t.Fatal("demo: " + rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"family":"X","people":[{"name":"Ana","generation":0,"birth_year":2000,"place":"Recife","traditions":["bordado"],"artifacts":[],"stories":2}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/create", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"album"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/create", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/create", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET create should 405")
	}
}
