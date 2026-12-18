package caddymod

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHomeDiscovery(t *testing.T) {
	SetRuntime(&Runtime{
		Info: HomeInfo{
			Node:    "node-1",
			Name:    "alice",
			Profile: Profile{Title: "Alice"},
		},
	})
	t.Cleanup(func() { SetRuntime(nil) })

	req := httptest.NewRequest(http.MethodGet, "http://well.localhost/.well-known/well-net.json", nil)
	req.Host = "well.localhost:7799"
	rec := httptest.NewRecorder()
	if err := new(Home).ServeHTTP(rec, req, nil); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var got discoveryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.V != 1 || got.Node != "node-1" || got.Name != "alice" || got.Profile.Title != "Alice" {
		t.Errorf("unexpected discovery payload: %+v", got)
	}
	if got.Services == nil || len(got.Services) != 0 {
		t.Errorf("services = %#v, want empty array", got.Services)
	}
}

func TestHomeRejectsNonGetDiscovery(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "http://well.localhost/.well-known/well-net.json", nil)
	req.Host = "well.localhost:7799"
	rec := httptest.NewRecorder()
	if err := new(Home).ServeHTTP(rec, req, nil); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestHomeServiceHostNotConfigured(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://blog.well-net.localhost/", nil)
	req.Host = "blog.well-net.localhost:7799"
	rec := httptest.NewRecorder()
	if err := new(Home).ServeHTTP(rec, req, nil); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "service_not_configured") {
		t.Errorf("body = %q", rec.Body.String())
	}
}

func TestHomePage(t *testing.T) {
	SetRuntime(&Runtime{Info: HomeInfo{Name: "alice", Profile: Profile{Title: "Alice"}}})
	t.Cleanup(func() { SetRuntime(nil) })

	req := httptest.NewRequest(http.MethodGet, "http://well.localhost/", nil)
	req.Host = "well.localhost:7799"
	rec := httptest.NewRecorder()
	if err := new(Home).ServeHTTP(rec, req, nil); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<title>Alice</title>") {
		t.Errorf("body = %q", rec.Body.String())
	}
}
