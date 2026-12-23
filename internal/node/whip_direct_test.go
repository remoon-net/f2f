package node

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"remoon.net/we-local/relay"
	"remoon.net/we-local/sdk"
	"remoon.net/we-local/tunnel"
)

// TestDirectWhipHandshake verifies a friend can dial another node's whip
// endpoint directly without a salt-linker device link.
func TestDirectWhipHandshake(t *testing.T) {
	idA, err := tunnel.GenerateIdentity()
	if err != nil {
		t.Fatalf("generate identity A: %v", err)
	}
	idB, err := tunnel.GenerateIdentity()
	if err != nil {
		t.Fatalf("generate identity B: %v", err)
	}
	psk := []byte(strings.Repeat("ab", 16))

	nodeA, err := sdk.NewNode(testSDKConfig{})
	if err != nil {
		t.Fatalf("NewNode A: %v", err)
	}
	t.Cleanup(func() { _ = nodeA.Close() })
	if err := nodeA.SetDeviceOptions(sdk.DeviceOptions{
		Session: tunnel.SessionConfig{IdleTimeout: -1},
	}); err != nil {
		t.Fatalf("SetDeviceOptions A: %v", err)
	}
	if err := nodeA.SetServices(map[string]http.Handler{
		"echo": http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "ok")
		}),
	}); err != nil {
		t.Fatalf("SetServices A: %v", err)
	}
	if err := nodeA.AddPeer(sdk.PeerConfig{
		Name: "b",
		ManagerConfig: relay.ManagerConfig{
			Dial: tunnel.DialConfig{
				Identity:   idA,
				PeerPublic: idB.Public,
				PSK:        psk,
				Session:    tunnel.SessionConfig{IdleTimeout: -1},
			},
		},
	}); err != nil {
		t.Fatalf("AddPeer A: %v", err)
	}

	whipSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		relay.ServeWhip(r.Context(), w, r, nodeA.HandleCarrier)
	}))
	t.Cleanup(whipSrv.Close)
	whipURL := "ws" + strings.TrimPrefix(whipSrv.URL, "http") + "/api/salt/whip/direct"

	nodeB, err := sdk.NewNode(testSDKConfig{})
	if err != nil {
		t.Fatalf("NewNode B: %v", err)
	}
	t.Cleanup(func() { _ = nodeB.Close() })
	if err := nodeB.AddPeer(sdk.PeerConfig{
		Name: "a",
		ManagerConfig: relay.ManagerConfig{
			WhipURLs: []string{whipURL},
			Offerer:  true,
			Dial: tunnel.DialConfig{
				Identity:   idB,
				PeerPublic: idA.Public,
				PSK:        psk,
				Session:    tunnel.SessionConfig{IdleTimeout: -1},
			},
		},
	}); err != nil {
		t.Fatalf("AddPeer B: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://echo.a.we.localhost/", nil)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		resp, err := nodeB.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			time.Sleep(30 * time.Millisecond)
			continue
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		cancel()
		if readErr != nil {
			lastErr = readErr
			time.Sleep(30 * time.Millisecond)
			continue
		}
		if resp.StatusCode != http.StatusOK || string(body) != "ok" {
			t.Fatalf("direct whip response = %d %q, want 200 ok", resp.StatusCode, body)
		}
		return
	}
	t.Fatalf("direct whip request failed: %v", lastErr)
}
