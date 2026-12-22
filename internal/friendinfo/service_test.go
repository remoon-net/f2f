package friendinfo

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"remoon.net/we-local/sdk"

	"remoon.net/we/internal/store"
)

type fakeStore struct {
	friend  *store.Friend
	friends []store.Friend
	err     error
	listErr error
}

func (f *fakeStore) FindFriend(id string) (*store.Friend, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.friend == nil || f.friend.ID != id {
		return nil, sql.ErrNoRows
	}
	return f.friend, nil
}

func (f *fakeStore) ListFriends() ([]store.Friend, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.friends, nil
}

type fakeNode struct {
	req      *http.Request
	status   int
	body     string
	err      error
	statuses map[string]sdk.PeerStatus
}

func (f *fakeNode) PeerStatuses() map[string]sdk.PeerStatus {
	return f.statuses
}

func (f *fakeNode) Do(req *http.Request) (*http.Response, error) {
	f.req = req
	if f.err != nil {
		return nil, f.err
	}
	status := f.status
	if status == 0 {
		status = http.StatusOK
	}
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(f.body)),
	}, nil
}

type blockingNode struct{}

func (blockingNode) Do(req *http.Request) (*http.Response, error) {
	<-req.Context().Done()
	return nil, req.Context().Err()
}

func serve(t *testing.T, svc *Service, id string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/welocal/friends/"+id+"/services", nil)
	req.SetPathValue("id", id)
	rec := httptest.NewRecorder()
	svc.ServeServices(rec, req)
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v; body = %s", err, rec.Body.String())
	}
	return rec.Code, payload
}

func serveStatuses(t *testing.T, svc *Service) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/welocal/friends/status", nil)
	rec := httptest.NewRecorder()
	svc.ServeStatuses(rec, req)
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v; body = %s", err, rec.Body.String())
	}
	return rec.Code, payload
}

func TestServeStatusesReturnsFriendStatuses(t *testing.T) {
	friends := []store.Friend{
		{ID: "f1", Alias: "alice", Enabled: true, WhipURLs: []string{"wss://example.test/whip"}},
		{ID: "f2", Alias: "bob", Enabled: true, WhipURLs: []string{"wss://example.test/whip"}},
		{ID: "f3", Alias: "carol", Enabled: false, WhipURLs: []string{"wss://example.test/whip"}},
		{ID: "f4", Alias: "dave", Enabled: true},
	}
	node := &fakeNode{statuses: map[string]sdk.PeerStatus{
		"alice": {
			Name:      "alice",
			Connected: true,
			Transport: sdk.PeerTransportDirect,
			Outbound:  true,
			SessionID: "s1",
		},
		"bob": {
			Name:       "bob",
			Connected:  false,
			Connecting: true,
		},
	}}
	svc := NewService(&fakeStore{friends: friends}, node, nil)

	status, payload := serveStatuses(t, svc)
	if status != http.StatusOK {
		t.Fatalf("status = %d, payload = %#v", status, payload)
	}
	items, ok := payload["items"].([]any)
	if !ok || len(items) != 4 {
		t.Fatalf("items = %#v", payload["items"])
	}
	alice := items[0].(map[string]any)
	if alice["id"] != "f1" || alice["alias"] != "alice" || alice["state"] != "direct" ||
		alice["connected"] != true || alice["transport"] != sdk.PeerTransportDirect ||
		alice["outbound"] != true || alice["session_id"] != "s1" {
		t.Fatalf("alice status = %#v", alice)
	}
	bob := items[1].(map[string]any)
	if bob["id"] != "f2" || bob["alias"] != "bob" || bob["state"] != "connecting" ||
		bob["connected"] != false || bob["transport"] != "" {
		t.Fatalf("bob status = %#v", bob)
	}
	carol := items[2].(map[string]any)
	if carol["state"] != "disconnected" {
		t.Fatalf("carol status = %#v", carol)
	}
	dave := items[3].(map[string]any)
	if dave["state"] != "disconnected" {
		t.Fatalf("dave status = %#v", dave)
	}
	if _, ok := bob["session_id"]; ok {
		t.Fatalf("disconnected bob has session_id: %#v", bob)
	}
}

func TestServeStatusesRelayTransport(t *testing.T) {
	friends := []store.Friend{{ID: "f1", Alias: "alice", Enabled: true, WhipURLs: []string{"wss://example.test/whip"}}}
	node := &fakeNode{statuses: map[string]sdk.PeerStatus{
		"alice": {Name: "alice", Connected: true, Transport: sdk.PeerTransportRelay, Inbound: true},
	}}
	svc := NewService(&fakeStore{friends: friends}, node, nil)

	status, payload := serveStatuses(t, svc)
	if status != http.StatusOK {
		t.Fatalf("status = %d, payload = %#v", status, payload)
	}
	items := payload["items"].([]any)
	alice := items[0].(map[string]any)
	if alice["state"] != "relay" || alice["inbound"] != true || alice["transport"] != sdk.PeerTransportRelay {
		t.Fatalf("alice status = %#v", alice)
	}
}

func TestServeStatusesErrors(t *testing.T) {
	t.Run("store error", func(t *testing.T) {
		svc := NewService(&fakeStore{listErr: errors.New("boom")}, &fakeNode{}, nil)
		status, payload := serveStatuses(t, svc)
		if status != http.StatusInternalServerError || payload["message"] == "" {
			t.Fatalf("status = %d, payload = %#v", status, payload)
		}
	})
	t.Run("tunnel unavailable", func(t *testing.T) {
		svc := NewService(&fakeStore{}, blockingNode{}, nil)
		status, payload := serveStatuses(t, svc)
		if status != http.StatusServiceUnavailable || payload["message"] == "" {
			t.Fatalf("status = %d, payload = %#v", status, payload)
		}
	})
}

func TestServeServicesReturnsFriendServices(t *testing.T) {
	node := &fakeNode{body: `{
		"v": 1,
		"services": [
			{"name": "blog", "title": "博客", "description": "我的博客"},
			{"name": "docs", "title": "", "description": ""}
		]
	}`}
	svc := NewService(&fakeStore{friend: &store.Friend{ID: "f1", Alias: "alice", Enabled: true}}, node, func() int { return 7799 })

	status, payload := serve(t, svc, "f1")
	if status != http.StatusOK {
		t.Fatalf("status = %d, payload = %#v", status, payload)
	}
	if node.req == nil {
		t.Fatal("tunnel was not called")
	}
	if got := node.req.URL.String(); got != "http://home.alice.we.localhost/.well-known/we-local.json" {
		t.Fatalf("tunnel URL = %q", got)
	}
	if payload["port"] != float64(7799) {
		t.Fatalf("unexpected payload = %#v", payload)
	}
	if _, ok := payload["name"]; ok {
		t.Fatalf("payload should not include name: %#v", payload)
	}
	if _, ok := payload["profile"]; ok {
		t.Fatalf("payload should not include profile: %#v", payload)
	}
	services, ok := payload["services"].([]any)
	if !ok || len(services) != 2 {
		t.Fatalf("services = %#v", payload["services"])
	}
	first := services[0].(map[string]any)
	if first["name"] != "blog" || first["title"] != "博客" || first["description"] != "我的博客" {
		t.Fatalf("first service = %#v", first)
	}
}

func TestServeServicesNormalizesEmptyServices(t *testing.T) {
	node := &fakeNode{body: `{"v":1,"services":null}`}
	svc := NewService(&fakeStore{friend: &store.Friend{ID: "f2", Alias: "bob", Enabled: true}}, node, nil)

	status, payload := serve(t, svc, "f2")
	if status != http.StatusOK {
		t.Fatalf("status = %d, payload = %#v", status, payload)
	}
	services, ok := payload["services"].([]any)
	if !ok || len(services) != 0 {
		t.Fatalf("services = %#v, want empty array", payload["services"])
	}
	if payload["port"] != float64(0) {
		t.Fatalf("port = %#v, want 0", payload["port"])
	}
}

func TestServeServicesTimeout(t *testing.T) {
	svc := NewService(
		&fakeStore{friend: &store.Friend{ID: "f1", Alias: "alice", Enabled: true}},
		blockingNode{},
		func() int { return 7799 },
	)
	svc.timeout = 20 * time.Millisecond

	started := time.Now()
	status, payload := serve(t, svc, "f1")
	if status != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502; payload = %#v", status, payload)
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("timeout took %v, want <= 1s", elapsed)
	}
}

func TestServeServicesErrors(t *testing.T) {
	enabled := &store.Friend{ID: "f1", Alias: "alice", Enabled: true}
	cases := []struct {
		name   string
		store  *fakeStore
		node   *fakeNode
		id     string
		status int
	}{
		{"not found", &fakeStore{}, &fakeNode{}, "missing", http.StatusNotFound},
		{"store error", &fakeStore{err: errors.New("boom")}, &fakeNode{}, "f1", http.StatusInternalServerError},
		{"disabled", &fakeStore{friend: &store.Friend{ID: "f1", Alias: "alice", Enabled: false}}, &fakeNode{}, "f1", http.StatusConflict},
		{"tunnel error", &fakeStore{friend: enabled}, &fakeNode{err: errors.New("offline")}, "f1", http.StatusBadGateway},
		{"upstream status", &fakeStore{friend: enabled}, &fakeNode{status: http.StatusNotFound, body: `{}`}, "f1", http.StatusBadGateway},
		{"invalid json", &fakeStore{friend: enabled}, &fakeNode{body: `not json`}, "f1", http.StatusBadGateway},
		{"empty id", &fakeStore{friend: enabled}, &fakeNode{}, "", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewService(tc.store, tc.node, func() int { return 7799 })
			status, payload := serve(t, svc, tc.id)
			if status != tc.status {
				t.Fatalf("status = %d, want %d; payload = %#v", status, tc.status, payload)
			}
			if payload["status"] != float64(tc.status) || payload["message"] == "" {
				t.Fatalf("unexpected error payload = %#v", payload)
			}
		})
	}
}
