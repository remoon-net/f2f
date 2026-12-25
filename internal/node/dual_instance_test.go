package node

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"remoon.net/we-local/sdk"

	"remoon.net/we/internal/store"
)

func TestDualInstanceTunnelInterop(t *testing.T) {
	linker := newMockLinker(t)
	_, stA, muxA, tokenA := newStoreTestEnv(t)
	_, stB, muxB, tokenB := newStoreTestEnv(t)

	newCaddy := func(name string) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host := r.Host
			if h, _, err := net.SplitHostPort(r.Host); err == nil {
				host = h
			}
			_, _ = io.WriteString(w, name+"|"+host+"|"+r.URL.RequestURI())
		}))
		t.Cleanup(srv.Close)
		return srv
	}
	caddyA := newCaddy("A")
	caddyB := newCaddy("B")

	newNode := func(st *store.Store, caddy *httptest.Server) *sdk.Node {
		t.Helper()
		n, err := sdk.NewNode(testSDKConfig{})
		if err != nil {
			t.Fatalf("NewNode: %v", err)
		}
		t.Cleanup(func() { _ = n.Close() })
		coord := newCoordinator(n, st, NewServiceForwarder(caddy.Listener.Addr().String()))
		st.OnEvent(coord.HandleEvent)
		if err := coord.Sync(); err != nil {
			t.Fatalf("initial Sync: %v", err)
		}
		return n
	}
	nodeA := newNode(stA, caddyA)
	nodeB := newNode(stB, caddyB)

	post := func(mux http.Handler, token, path string, body any) []byte {
		t.Helper()
		status, raw := doAPI(t, mux, token, http.MethodPost, path, body)
		if status != http.StatusOK {
			t.Fatalf("POST %s status = %d, body = %s", path, status, raw)
		}
		return raw
	}
	patch := func(mux http.Handler, token, path string, body any) []byte {
		t.Helper()
		status, raw := doAPI(t, mux, token, http.MethodPatch, path, body)
		if status != http.StatusOK {
			t.Fatalf("PATCH %s status = %d, body = %s", path, status, raw)
		}
		return raw
	}

	post(muxA, tokenA, "/api/collections/linkers/records", map[string]any{
		"linker": linker.wsURL + "/api/salt/link/ep-a/token-ep-a",
	})
	post(muxB, tokenB, "/api/collections/linkers/records", map[string]any{
		"linker": linker.wsURL + "/api/salt/link/ep-b/token-ep-b",
	})
	linker.waitLink(t, "ep-a", 5*time.Second)
	linker.waitLink(t, "ep-b", 5*time.Second)

	post(muxA, tokenA, "/api/collections/services/records", map[string]any{
		"name":     "blog",
		"upstream": "127.0.0.1:18080",
	})
	docsRaw := post(muxB, tokenB, "/api/collections/services/records", map[string]any{
		"name":     "docs",
		"upstream": "127.0.0.1:18081",
	})
	var docsResp struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(docsRaw, &docsResp); err != nil {
		t.Fatalf("decode docs service: %v", err)
	}
	allowProfileServices(t, stA.App(), defaultProfileID(t, stA.App()), "@", "blog")
	allowProfileServices(t, stB.App(), defaultProfileID(t, stB.App()), "@", "docs")

	pskHex := strings.Repeat("cd", 32)
	decodeFriend := func(raw []byte) (id, identityPublic string) {
		t.Helper()
		var payload struct {
			ID             string `json:"id"`
			IdentityPublic string `json:"identity_public"`
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Fatalf("decode friend: %v", err)
		}
		if payload.ID == "" || payload.IdentityPublic == "" {
			t.Fatalf("incomplete friend response: %s", raw)
		}
		return payload.ID, payload.IdentityPublic
	}

	aFriendRaw := post(muxA, tokenA, "/api/collections/friends/records", map[string]any{
		"alias":       "b",
		"peer_public": strings.Repeat("11", 32),
		"psk":         pskHex,
	})
	aFriendID, aPublic := decodeFriend(aFriendRaw)
	bFriendRaw := post(muxB, tokenB, "/api/collections/friends/records", map[string]any{
		"alias":       "a",
		"peer_public": strings.Repeat("22", 32),
		"psk":         pskHex,
	})
	bFriendID, bPublic := decodeFriend(bFriendRaw)

	patch(muxA, tokenA, "/api/collections/friends/records/"+aFriendID, map[string]any{
		"peer_public": bPublic,
	})
	patch(muxB, tokenB, "/api/collections/friends/records/"+bFriendID, map[string]any{
		"peer_public": aPublic,
		"whip_urls":   []string{linker.wsURL + "/api/salt/whip/ep-a"},
	})
	patch(muxA, tokenA, "/api/collections/friends/records/"+aFriendID, map[string]any{
		"whip_urls": []string{linker.wsURL + "/api/salt/whip/ep-b"},
	})

	doGet := func(node *sdk.Node, host, path string, wantStatus int) string {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		var lastStatus int
		var lastBody string
		var lastErr error
		for time.Now().Before(deadline) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+host+path, nil)
			if err != nil {
				cancel()
				t.Fatal(err)
			}
			resp, err := node.Do(req)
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
			lastStatus, lastBody = resp.StatusCode, string(body)
			if resp.StatusCode == wantStatus {
				return lastBody
			}
			time.Sleep(30 * time.Millisecond)
		}
		t.Fatalf("GET %s%s = %d %q (err=%v), want %d", host, path, lastStatus, lastBody, lastErr, wantStatus)
		return ""
	}

	if body := doGet(nodeA, "home.b.we.localhost", "/hello", http.StatusOK); body != "B|we.localhost|/hello" {
		t.Errorf("A->B home body = %q", body)
	}
	if body := doGet(nodeA, "docs.b.we.localhost", "/docs?x=1", http.StatusOK); body != "B|docs.we-net.localhost|/docs?x=1" {
		t.Errorf("A->B docs body = %q", body)
	}
	if body := doGet(nodeB, "home.a.we.localhost", "/", http.StatusOK); body != "A|we.localhost|/" {
		t.Errorf("B->A home body = %q", body)
	}
	if body := doGet(nodeB, "blog.a.we.localhost", "/posts", http.StatusOK); body != "A|blog.we-net.localhost|/posts" {
		t.Errorf("B->A blog body = %q", body)
	}

	post(muxA, tokenA, "/api/collections/services/records", map[string]any{
		"name":     "wiki",
		"upstream": "127.0.0.1:18082",
	})
	allowProfileServices(t, stA.App(), defaultProfileID(t, stA.App()), "@", "blog", "wiki")
	if body := doGet(nodeB, "wiki.a.we.localhost", "/w", http.StatusOK); body != "A|wiki.we-net.localhost|/w" {
		t.Errorf("B->A dynamic wiki body = %q", body)
	}

	patch(muxB, tokenB, "/api/collections/services/records/"+docsResp.ID, map[string]any{
		"enabled": false,
	})
	if body := doGet(nodeA, "docs.b.we.localhost", "/docs-off", http.StatusNotFound); !strings.Contains(body, "unknown service") {
		t.Errorf("A->B disabled docs body = %q", body)
	}

	disconnectResp := patch(muxA, tokenA, "/api/collections/friends/records/"+aFriendID, map[string]any{
		"do_action": "disconnect",
	})
	var disconnected map[string]any
	if err := json.Unmarshal(disconnectResp, &disconnected); err != nil {
		t.Fatal(err)
	}
	if action, _ := disconnected["do_action"].(string); action != "" {
		t.Errorf("disconnect response do_action = %q, want empty", action)
	}
	if enabled, _ := disconnected["enabled"].(bool); enabled {
		t.Errorf("disconnect response enabled = %v, want false", disconnected["enabled"])
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://home.b.we.localhost/offline", nil)
		_, err := nodeA.Do(req)
		cancel()
		if err != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("A->B still reachable after friend disconnect")
		}
		time.Sleep(30 * time.Millisecond)
	}

	enabledResp := patch(muxA, tokenA, "/api/collections/friends/records/"+aFriendID, map[string]any{
		"enabled": true,
	})
	var reenabled map[string]any
	if err := json.Unmarshal(enabledResp, &reenabled); err != nil {
		t.Fatal(err)
	}
	if enabled, _ := reenabled["enabled"].(bool); !enabled {
		t.Errorf("re-enable response enabled = %v, want true", reenabled["enabled"])
	}
	if body := doGet(nodeA, "home.b.we.localhost", "/again", http.StatusOK); body != "B|we.localhost|/again" {
		t.Errorf("A->B home after re-enable body = %q", body)
	}

	reconnectResp := patch(muxA, tokenA, "/api/collections/friends/records/"+aFriendID, map[string]any{
		"do_action": "reconnect",
	})
	var reconnected map[string]any
	if err := json.Unmarshal(reconnectResp, &reconnected); err != nil {
		t.Fatal(err)
	}
	if action, _ := reconnected["do_action"].(string); action != "" {
		t.Errorf("reconnect response do_action = %q, want empty", action)
	}
	if body := doGet(nodeA, "home.b.we.localhost", "/reconnected", http.StatusOK); body != "B|we.localhost|/reconnected" {
		t.Errorf("A->B home after reconnect body = %q", body)
	}
}
