package node

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/yamux"
	"github.com/shynome/websocket"

	"remoon.net/we-local/relay"
	"remoon.net/we-local/sdk"
	"remoon.net/we-local/tunnel"
)

type testSDKConfig struct{}

func (testSDKConfig) Domain() string { return "we.localhost" }
func (testSDKConfig) Profiles() map[string]sdk.Profile {
	return map[string]sdk.Profile{
		"default": {
			Direct:        relay.DirectConfig{Policy: relay.PolicyAuto},
			TransportMode: sdk.DefaultTransportMode,
		},
	}
}
func (testSDKConfig) DefaultProfile() string            { return "default" }
func (testSDKConfig) Peers() []sdk.PeerConfig           { return nil }
func (testSDKConfig) Device() (*sdk.DeviceConfig, bool) { return nil, false }

// mockLinker mirrors the salt-linker surface we-local relies on: device links
// are yamux sessions over WebSocket and whip requests proxy to the device.
type mockLinker struct {
	mu    sync.Mutex
	links map[string]*yamux.Session
	srv   *httptest.Server
	wsURL string
}

func mockYamuxConfig() *yamux.Config {
	cfg := yamux.DefaultConfig()
	cfg.LogOutput = io.Discard
	cfg.EnableKeepAlive = true
	cfg.KeepAliveInterval = 30 * time.Second
	return cfg
}

func newMockLinker(t *testing.T) *mockLinker {
	t.Helper()
	m := &mockLinker{links: make(map[string]*yamux.Session)}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/salt/link/{ep}/{token}", func(w http.ResponseWriter, r *http.Request) {
		ep := r.PathValue("ep")
		if r.PathValue("token") != "token-"+ep {
			http.Error(w, "token is incorrect", http.StatusUnauthorized)
			return
		}
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{"*"},
			Subprotocols:   []string{"wshttp", "link"},
		})
		if err != nil {
			return
		}
		netConn := websocket.NetConn(r.Context(), conn, websocket.MessageBinary)
		sess, err := yamux.Client(netConn, mockYamuxConfig())
		if err != nil {
			_ = conn.CloseNow()
			return
		}
		m.mu.Lock()
		if old, ok := m.links[ep]; ok {
			_ = old.Close()
		}
		m.links[ep] = sess
		m.mu.Unlock()
		<-sess.CloseChan()
		m.mu.Lock()
		if m.links[ep] == sess {
			delete(m.links, ep)
		}
		m.mu.Unlock()
		_ = conn.CloseNow()
	})
	mux.HandleFunc("/api/salt/whip/{ep}", func(w http.ResponseWriter, r *http.Request) {
		ep := r.PathValue("ep")
		m.mu.Lock()
		sess := m.links[ep]
		m.mu.Unlock()
		if sess == nil {
			http.Error(w, "device is offline", http.StatusServiceUnavailable)
			return
		}
		if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			http.Error(w, "device is online (only allow websocket connection)", http.StatusUpgradeRequired)
			return
		}
		target, _ := url.Parse("http://yamux.proxy/")
		proxy := httputil.NewSingleHostReverseProxy(target)
		proxy.Transport = &http.Transport{
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return sess.Open()
			},
		}
		proxy.ServeHTTP(w, r)
	})
	m.srv = httptest.NewServer(mux)
	m.wsURL = "ws" + strings.TrimPrefix(m.srv.URL, "http")
	t.Cleanup(func() {
		m.mu.Lock()
		for _, sess := range m.links {
			_ = sess.Close()
		}
		m.links = make(map[string]*yamux.Session)
		m.mu.Unlock()
		m.srv.Close()
	})
	return m
}

func (m *mockLinker) waitLink(t *testing.T, ep string, timeout time.Duration) *yamux.Session {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		m.mu.Lock()
		sess := m.links[ep]
		m.mu.Unlock()
		if sess != nil {
			return sess
		}
		if time.Now().After(deadline) {
			t.Fatalf("device link %q did not appear", ep)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestInboundTunnelServiceDispatch(t *testing.T) {
	_, st, mux, token := newStoreTestEnv(t)
	linker := newMockLinker(t)

	caddy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(r.Host); err == nil {
			host = h
		}
		_, _ = io.WriteString(w, host+"|"+r.URL.RequestURI())
	}))
	t.Cleanup(caddy.Close)

	hostNode, err := sdk.NewNode(testSDKConfig{})
	if err != nil {
		t.Fatalf("host NewNode: %v", err)
	}
	t.Cleanup(func() { _ = hostNode.Close() })
	hostCoord := newCoordinator(hostNode, st, NewServiceForwarder(caddy.Listener.Addr().String()))
	st.OnEvent(hostCoord.HandleEvent)
	if err := hostCoord.Sync(); err != nil {
		t.Fatalf("host initial Sync: %v", err)
	}

	aliceID, err := tunnel.GenerateIdentity()
	if err != nil {
		t.Fatalf("generate alice identity: %v", err)
	}
	psk := make([]byte, 32)
	for i := range psk {
		psk[i] = byte(0xc0 + i)
	}
	status, raw := doAPI(t, mux, token, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":       "alice",
		"peer_public": hex.EncodeToString(aliceID.Public),
		"psk":         hex.EncodeToString(psk),
	})
	if status != http.StatusOK {
		t.Fatalf("create friend status = %d, body = %s", status, raw)
	}
	var friendResp struct {
		ID             string `json:"id"`
		IdentityPublic string `json:"identity_public"`
	}
	if err := json.Unmarshal(raw, &friendResp); err != nil {
		t.Fatalf("decode friend: %v", err)
	}
	hostPublic, err := hex.DecodeString(friendResp.IdentityPublic)
	if err != nil || len(hostPublic) != 32 {
		t.Fatalf("host identity_public = %q, err=%v", friendResp.IdentityPublic, err)
	}

	status, raw = doAPI(t, mux, token, http.MethodPost, "/api/collections/linkers/records", map[string]any{
		"linker": linker.wsURL + "/api/salt/link/ep-host/token-ep-host",
	})
	if status != http.StatusOK {
		t.Fatalf("create linker status = %d, body = %s", status, raw)
	}
	status, raw = doAPI(t, mux, token, http.MethodPost, "/api/collections/services/records", map[string]any{
		"name":     "blog",
		"upstream": "127.0.0.1:18080",
	})
	if status != http.StatusOK {
		t.Fatalf("create blog service status = %d, body = %s", status, raw)
	}
	status, raw = doAPI(t, mux, token, http.MethodPost, "/api/collections/services/records", map[string]any{
		"name":     "docs",
		"upstream": "127.0.0.1:18081",
	})
	if status != http.StatusOK {
		t.Fatalf("create docs service status = %d, body = %s", status, raw)
	}
	var docsResp struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &docsResp); err != nil {
		t.Fatalf("decode docs service: %v", err)
	}
	allowProfileServices(t, st.App(), defaultProfileID(t, st.App()), "@", "blog", "docs")
	status, raw = doAPI(t, mux, token, http.MethodPost, "/api/collections/services/records", map[string]any{
		"name":     "secret",
		"upstream": "127.0.0.1:18082",
	})
	if status != http.StatusOK {
		t.Fatalf("create secret service status = %d, body = %s", status, raw)
	}

	linker.waitLink(t, "ep-host", 5*time.Second)

	visitor, err := sdk.NewNode(testSDKConfig{})
	if err != nil {
		t.Fatalf("visitor NewNode: %v", err)
	}
	t.Cleanup(func() { _ = visitor.Close() })
	if err := visitor.AddPeer(sdk.PeerConfig{
		Name: "host",
		ManagerConfig: relay.ManagerConfig{
			WhipURLs: []string{linker.wsURL + "/api/salt/whip/ep-host"},
			Dial: tunnel.DialConfig{
				Identity:         tunnel.Identity{Private: aliceID.Private, Public: aliceID.Public},
				PeerPublic:       hostPublic,
				PSK:              psk,
				HandshakeTimeout: 3 * time.Second,
				Session:          tunnel.SessionConfig{IdleTimeout: -1},
			},
			ReconnectMin: 20 * time.Millisecond,
			ReconnectMax: 50 * time.Millisecond,
		},
	}); err != nil {
		t.Fatalf("visitor AddPeer: %v", err)
	}

	get := func(host, path string, wantStatus int) string {
		t.Helper()
		deadline := time.Now().Add(8 * time.Second)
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
			resp, err := visitor.Do(req)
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

	if body := get("home.host.we.localhost", "/hello?x=1", http.StatusOK); body != "we.localhost|/hello?x=1" {
		t.Errorf("home body = %q", body)
	}
	if body := get("blog.host.we.localhost", "/posts?p=2", http.StatusOK); body != "blog.we-net.localhost|/posts?p=2" {
		t.Errorf("blog body = %q", body)
	}
	if body := get("docs.host.we.localhost", "/docs", http.StatusOK); body != "docs.we-net.localhost|/docs" {
		t.Errorf("docs body = %q", body)
	}
	if body := get("secret.host.we.localhost", "/", http.StatusForbidden); !strings.Contains(body, "service_forbidden") {
		t.Errorf("forbidden service body = %q", body)
	}

	status, raw = doAPI(t, mux, token, http.MethodPatch, "/api/collections/services/records/"+docsResp.ID, map[string]any{
		"enabled": false,
	})
	if status != http.StatusOK {
		t.Fatalf("disable docs status = %d, body = %s", status, raw)
	}

	deadline := time.Now().Add(3 * time.Second)
	var disabledBody string
	for {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://docs.host.we.localhost/docs-off", nil)
		resp, err := visitor.Do(req)
		if err != nil {
			cancel()
			if time.Now().After(deadline) {
				t.Fatalf("disabled docs request failed: %v", err)
			}
			time.Sleep(30 * time.Millisecond)
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		cancel()
		if resp.StatusCode == http.StatusNotFound {
			disabledBody = string(body)
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("disabled docs status = %d body=%s, want 404", resp.StatusCode, body)
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !strings.Contains(disabledBody, "unknown service") {
		t.Errorf("disabled docs body = %q", disabledBody)
	}

	missingBody := get("nope.host.we.localhost", "/", http.StatusNotFound)
	if !strings.Contains(missingBody, "unknown service") {
		t.Errorf("missing service body = %q", missingBody)
	}
}
