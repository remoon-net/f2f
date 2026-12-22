package caddymod

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func staticHomeInfo(info HomeInfo) HomeInfoProvider {
	return func() (HomeInfo, error) { return info, nil }
}

func TestHomeDiscovery(t *testing.T) {
	SetRuntime(&Runtime{
		Info: staticHomeInfo(HomeInfo{
			Name:    "alice",
			Profile: Profile{Title: "Alice"},
		}),
	})
	t.Cleanup(func() { SetRuntime(nil) })

	req := httptest.NewRequest(http.MethodGet, "http://we.localhost/.well-known/we-local.json", nil)
	req.Host = "we.localhost:7799"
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
	if got.V != 1 || len(got.Services) != 0 {
		t.Errorf("unexpected discovery payload: %+v", got)
	}
	if raw := rec.Body.String(); strings.Contains(raw, `"profile"`) || strings.Contains(raw, `"name"`) {
		t.Errorf("discovery should not include name/profile: %s", raw)
	}
	if got.Services == nil || len(got.Services) != 0 {
		t.Errorf("services = %#v, want empty array", got.Services)
	}
}

func TestHomeRejectsNonGetDiscovery(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "http://we.localhost/.well-known/we-local.json", nil)
	req.Host = "we.localhost:7799"
	rec := httptest.NewRecorder()
	if err := new(Home).ServeHTTP(rec, req, nil); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestHomeServiceHostNotConfigured(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://blog.we-net.localhost/", nil)
	req.Host = "blog.we-net.localhost:7799"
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
	SetRuntime(&Runtime{Info: staticHomeInfo(HomeInfo{Name: "alice", Profile: Profile{Title: "Alice"}})})
	t.Cleanup(func() { SetRuntime(nil) })

	req := httptest.NewRequest(http.MethodGet, "http://we.localhost/", nil)
	req.Host = "we.localhost:7799"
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

func TestHomeDiscoveryReadsLiveData(t *testing.T) {
	info := HomeInfo{
		Name:     "alice",
		Profile:  Profile{Title: "Alice", Bio: "hello"},
		Services: []ServiceInfo{{Name: "blog", Title: "博客", Description: "文章"}},
	}
	SetRuntime(&Runtime{Info: func() (HomeInfo, error) { return info, nil }})
	t.Cleanup(func() { SetRuntime(nil) })

	getDiscovery := func() discoveryResponse {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "http://we.localhost/.well-known/we-local.json", nil)
		req.Host = "we.localhost:7799"
		rec := httptest.NewRecorder()
		if err := new(Home).ServeHTTP(rec, req, nil); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "127.0.0.1:8080") || strings.Contains(rec.Body.String(), "upstream") {
			t.Errorf("discovery leaks upstream: %s", rec.Body.String())
		}
		var got discoveryResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	got := getDiscovery()
	if got.V != 1 || len(got.Services) != 1 || got.Services[0].Name != "blog" {
		t.Fatalf("unexpected discovery: %+v", got)
	}

	info = HomeInfo{
		Name:     "bob",
		Profile:  Profile{Title: "Bob", Bio: "new bio"},
		Services: []ServiceInfo{{Name: "docs"}, {Name: "wiki"}},
	}
	got = getDiscovery()
	if got.V != 1 {
		t.Fatalf("discovery did not reflect live update: %+v", got)
	}
	if len(got.Services) != 2 || got.Services[0].Name != "docs" || got.Services[1].Name != "wiki" {
		t.Fatalf("services = %+v", got.Services)
	}

	req := httptest.NewRequest(http.MethodGet, "http://we.localhost/", nil)
	req.Host = "we.localhost:7799"
	rec := httptest.NewRecorder()
	if err := new(Home).ServeHTTP(rec, req, nil); err != nil {
		t.Fatal(err)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<title>Bob</title>") || !strings.Contains(body, "<h1>Bob</h1>") || !strings.Contains(body, "<p>new bio</p>") {
		t.Errorf("homepage did not reflect live update: %s", body)
	}
}

func TestHomeDataError(t *testing.T) {
	SetRuntime(&Runtime{Info: func() (HomeInfo, error) { return HomeInfo{}, errors.New("store down") }})
	t.Cleanup(func() { SetRuntime(nil) })

	for _, target := range []string{
		"http://we.localhost/.well-known/we-local.json",
		"http://we.localhost/",
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Host = "we.localhost:7799"
		rec := httptest.NewRecorder()
		if err := new(Home).ServeHTTP(rec, req, nil); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s status = %d, want 503", target, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "store_unavailable") {
			t.Errorf("%s body = %q", target, rec.Body.String())
		}
	}
}
