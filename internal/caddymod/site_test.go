package caddymod

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2/caddyconfig"
)

func loadBaseCaddyfile(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile("../../Caddyfile")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func adaptCaddyfile(t *testing.T, content []byte) string {
	t.Helper()
	adapter := caddyconfig.GetAdapter("caddyfile")
	if adapter == nil {
		t.Fatal("caddyfile adapter not registered")
	}
	cfg, _, err := adapter.Adapt(content, nil)
	if err != nil {
		t.Fatalf("adapt generated Caddyfile: %v\n%s", err, content)
	}
	return string(cfg)
}

func TestBuildCaddyfileWithServices(t *testing.T) {
	base := loadBaseCaddyfile(t)
	content, err := BuildCaddyfile(base, []ServiceRoute{
		{Name: "blog", Upstream: "127.0.0.1:8080"},
		{Name: "docs", Upstream: "unix//tmp/well-docs.sock"},
		{Name: "@", Upstream: "http://127.0.0.1:9000"},
	}, 7799)
	if err != nil {
		t.Fatalf("BuildCaddyfile: %v", err)
	}
	text := string(content)
	if !strings.Contains(text, "@wellknown path /.well-known/well-net.json") {
		t.Errorf("generated Caddyfile missing well-known route:\n%s", text)
	}
	if strings.Index(text, "wellnet_home") > strings.Index(text, "reverse_proxy http://127.0.0.1:9000") {
		t.Errorf("wellnet_home must be routed before homepage reverse_proxy:\n%s", text)
	}
	if !strings.Contains(text, "http://blog.well-net.localhost:7799") || !strings.Contains(text, "http://docs.well-net.localhost:7799") {
		t.Errorf("generated Caddyfile missing service blocks:\n%s", text)
	}

	custom, err := BuildCaddyfile(base, []ServiceRoute{
		{Name: "blog", Upstream: "127.0.0.1:8080"},
		{Name: "@", Upstream: "http://127.0.0.1:9000"},
	}, 18080)
	if err != nil {
		t.Fatalf("BuildCaddyfile custom port: %v", err)
	}
	customText := string(custom)
	if strings.Contains(customText, ":7799") {
		t.Errorf("custom port Caddyfile still contains default port:\n%s", customText)
	}
	for _, want := range []string{
		"http://well-net.localhost:18080",
		"http://well.localhost:18080",
		"http://*.well-net.localhost:18080",
		"http://*.well.localhost:18080",
		"http://*.*.well.localhost:18080",
		"http://blog.well-net.localhost:18080",
	} {
		if !strings.Contains(customText, want) {
			t.Errorf("custom port Caddyfile missing %q:\n%s", want, customText)
		}
	}
	if _, err := BuildCaddyfile(base, nil, 0); err == nil {
		t.Error("expected error for invalid port")
	}

	adapted := adaptCaddyfile(t, content)
	for _, want := range []string{
		"blog.well-net.localhost",
		"127.0.0.1:8080",
		"docs.well-net.localhost",
		"unix//tmp/well-docs.sock",
		"127.0.0.1:9000",
		"/.well-known/well-net.json",
	} {
		if !strings.Contains(adapted, want) {
			t.Errorf("adapted config missing %q", want)
		}
	}
}

func TestBuildCaddyfileWithoutHomeService(t *testing.T) {
	base := loadBaseCaddyfile(t)
	content, err := BuildCaddyfile(base, []ServiceRoute{
		{Name: "blog", Upstream: "127.0.0.1:8080"},
	}, 7799)
	if err != nil {
		t.Fatalf("BuildCaddyfile: %v", err)
	}
	text := string(content)
	if strings.Contains(text, "@wellknown") || strings.Contains(text, "127.0.0.1:9000") {
		t.Errorf("generated Caddyfile should keep default homepage:\n%s", text)
	}
	adapted := adaptCaddyfile(t, content)
	if !strings.Contains(adapted, "wellnet_home") || !strings.Contains(adapted, "blog.well-net.localhost") {
		t.Errorf("adapted config missing expected handlers")
	}
}

func TestServiceRouterReload(t *testing.T) {
	base := loadBaseCaddyfile(t)
	routes := []ServiceRoute{{Name: "blog", Upstream: "127.0.0.1:8080"}}
	var providerErr error
	var loadErr error
	var loaded []string
	router := newServiceRouter(base, func() ([]ServiceRoute, error) {
		return routes, providerErr
	}, 7799, func(content []byte) error {
		if loadErr != nil {
			return loadErr
		}
		loaded = append(loaded, string(content))
		return nil
	})

	if err := router.Reload(); err != nil {
		t.Fatalf("initial Reload: %v", err)
	}
	if len(loaded) != 1 || !strings.Contains(loaded[0], "http://blog.well-net.localhost:7799") {
		t.Fatalf("loaded = %v", loaded)
	}

	routes = append(routes, ServiceRoute{Name: "docs", Upstream: "127.0.0.1:8081"})
	if err := router.Reload(); err != nil {
		t.Fatalf("second Reload: %v", err)
	}
	if len(loaded) != 2 || !strings.Contains(loaded[1], "http://docs.well-net.localhost:7799") {
		t.Fatalf("loaded = %v", loaded)
	}

	providerErr = errors.New("store down")
	if err := router.Reload(); err == nil {
		t.Fatal("Reload should fail when provider fails")
	}
	if len(loaded) != 2 {
		t.Fatalf("loader called after provider failure: %d", len(loaded))
	}

	providerErr = nil
	loadErr = errors.New("caddy rejected config")
	if err := router.Reload(); err == nil {
		t.Fatal("Reload should fail when loader fails")
	}
	if len(loaded) != 2 {
		t.Fatalf("loaded changed after loader failure: %d", len(loaded))
	}

	loadErr = nil
	if err := router.SetPort(18080); err != nil {
		t.Fatalf("SetPort: %v", err)
	}
	if err := router.Reload(); err != nil {
		t.Fatalf("Reload after SetPort: %v", err)
	}
	if len(loaded) != 3 || !strings.Contains(loaded[2], "http://blog.well-net.localhost:18080") || router.Port() != 18080 {
		t.Fatalf("loaded after SetPort = %v", loaded)
	}
}

func TestBuildCaddyfileRejectsInvalidService(t *testing.T) {
	base := loadBaseCaddyfile(t)
	if _, err := BuildCaddyfile(base, []ServiceRoute{{Name: "", Upstream: "127.0.0.1:8080"}}, 7799); err == nil {
		t.Fatal("expected error for empty service name")
	}
	if _, err := BuildCaddyfile(base, []ServiceRoute{{Name: "blog", Upstream: "127.0.0.1:8080\ninjected"}}, 7799); err == nil {
		t.Fatal("expected error for newline in upstream")
	}
}
