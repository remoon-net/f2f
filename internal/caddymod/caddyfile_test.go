package caddymod

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2/caddyconfig"
)

func TestCaddyfileAdapts(t *testing.T) {
	raw, err := os.ReadFile("../../Caddyfile")
	if err != nil {
		t.Fatal(err)
	}
	adapter := caddyconfig.GetAdapter("caddyfile")
	if adapter == nil {
		t.Fatal("caddyfile adapter not registered")
	}
	cfg, _, err := adapter.Adapt(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	text := string(cfg)
	for _, want := range []string{"welocal_pb", "welocal_web", "welocal_home", "welocal_tunnel", "welocal_whip", "*.*.we.localhost"} {
		if !strings.Contains(text, want) {
			t.Errorf("adapted config missing %q", want)
		}
	}
}

func TestPBWithoutRuntime(t *testing.T) {
	SetRuntime(nil)
	req, _ := http.NewRequest(http.MethodGet, "http://we-net.localhost/api/health", nil)
	rec := httptest.NewRecorder()
	if err := new(PB).ServeHTTP(rec, req, nil); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestWhipWithoutRuntime(t *testing.T) {
	SetRuntime(nil)
	req, _ := http.NewRequest(http.MethodGet, "http://192.0.2.1:7799/api/salt/whip/ep", nil)
	rec := httptest.NewRecorder()
	if err := new(Whip).ServeHTTP(rec, req, nil); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}
