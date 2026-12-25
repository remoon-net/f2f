package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/egoist/mygo"

	"remoon.net/we-local/sdk"
	"remoon.net/we/internal/caddymod"
	"remoon.net/we/internal/friendinfo"
	"remoon.net/we/internal/mobileui"
	"remoon.net/we/internal/pair"
	"remoon.net/we/internal/store"
)

type recordingDoer struct {
	host string
	err  error
}

func (d *recordingDoer) Do(req *http.Request) (*http.Response, error) {
	d.host = req.URL.Host
	if d.err != nil {
		return nil, d.err
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{},
		Body:       http.NoBody,
	}, nil
}

func TestTunnelHandlerMapsFriendHome(t *testing.T) {
	doer := &recordingDoer{}
	handler := newTunnelHandler(doer)

	req := httptest.NewRequest(http.MethodGet, "http://alice.we.localhost:7799/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if doer.host != "home.alice.we.localhost:7799" {
		t.Fatalf("forwarded host = %q", doer.host)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestTunnelHandlerKeepsServiceHost(t *testing.T) {
	doer := &recordingDoer{}
	handler := newTunnelHandler(doer)

	req := httptest.NewRequest(http.MethodGet, "http://blog.alice.we.localhost:7799/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if doer.host != "blog.alice.we.localhost:7799" {
		t.Fatalf("forwarded host = %q", doer.host)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestTunnelHandlerReportsUnavailable(t *testing.T) {
	doer := &recordingDoer{err: errors.New("unknown friend")}
	handler := newTunnelHandler(doer)

	req := httptest.NewRequest(http.MethodGet, "http://blog.alice.we.localhost:7799/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}
}

func TestTunnelHandlerReportsFriendOffline(t *testing.T) {
	doer := &recordingDoer{err: fmt.Errorf("dial: %w", sdk.ErrPeerNotConnected)}
	handler := newTunnelHandler(doer)

	req := httptest.NewRequest(http.MethodGet, "http://blog.alice.we.localhost:7799/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, `"code":"friend_offline"`) || !strings.Contains(body, "好友未连接") {
		t.Fatalf("body = %q, want friend_offline 好友未连接", body)
	}
}

func TestStaticWebHandlerFallback(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":          &fstest.MapFile{Data: []byte("root-index")},
		"200.html":            &fstest.MapFile{Data: []byte("spa-fallback")},
		"services/index.html": &fstest.MapFile{Data: []byte("services-index")},
		"assets/app.js":       &fstest.MapFile{Data: []byte("console.log(1)")},
	}
	handler := newStaticWebHandler(fsys)
	cases := []struct {
		name   string
		method string
		path   string
		status int
		body   string
	}{
		{"root index", http.MethodGet, "/", http.StatusOK, "root-index"},
		{"prerendered page", http.MethodGet, "/services/", http.StatusOK, "services-index"},
		{"static asset", http.MethodGet, "/assets/app.js", http.StatusOK, "console.log(1)"},
		{"dynamic page fallback", http.MethodGet, "/friends/alice/services/", http.StatusOK, "spa-fallback"},
		{"dynamic edit fallback", http.MethodGet, "/services/blog/edit/", http.StatusOK, "spa-fallback"},
		{"missing asset", http.MethodGet, "/assets/missing.js", http.StatusNotFound, ""},
		{"head fallback", http.MethodHead, "/friends/alice/services/", http.StatusOK, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "http://we-net.localhost"+tc.path, nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d; body = %s", rec.Code, tc.status, rec.Body.String())
			}
			if tc.body != "" && !strings.Contains(rec.Body.String(), tc.body) {
				t.Fatalf("body = %q, want contains %q", rec.Body.String(), tc.body)
			}
		})
	}
}

func newTestPB(t *testing.T) *pocketbase.PocketBase {
	t.Helper()
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  t.TempDir(),
		HideStartBanner: true,
	})
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if err := app.RunAllMigrations(); err != nil {
		t.Fatalf("RunAllMigrations: %v", err)
	}
	app.Settings().Logs.MaxDays = 0
	t.Cleanup(func() {
		if err := app.ResetBootstrapState(); err != nil {
			t.Errorf("ResetBootstrapState: %v", err)
		}
	})
	return app
}

func TestInstallInitialSuperuser(t *testing.T) {
	app := newTestPB(t)
	col, err := app.FindCachedCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatalf("find superusers collection: %v", err)
	}

	placeholder := core.NewRecord(col)
	placeholder.SetEmail(core.DefaultInstallerEmail)
	placeholder.SetRandomPassword()
	if err := app.Save(placeholder); err != nil {
		t.Fatalf("create installer placeholder: %v", err)
	}

	if err := installInitialSuperuser(app, placeholder, ""); err != nil {
		t.Fatalf("installInitialSuperuser: %v", err)
	}
	admin, err := app.FindAuthRecordByEmail(core.CollectionNameSuperusers, initialSuperuserEmail)
	if err != nil {
		t.Fatalf("admin not created: %v", err)
	}
	if !admin.ValidatePassword(initialSuperuserPassword) {
		t.Fatal("admin password does not match")
	}
	total, err := app.CountRecords(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Fatalf("superusers count = %d, want 1 (placeholder should be removed)", total)
	}

	if err := installInitialSuperuser(app, nil, ""); err != nil {
		t.Fatalf("second installInitialSuperuser: %v", err)
	}
	total, err = app.CountRecords(core.CollectionNameSuperusers)
	if err != nil || total != 1 {
		t.Fatalf("superusers count after repeat = %d, err = %v, want 1", total, err)
	}
}

func TestFindInitialSuperuserPrefersAdminEmail(t *testing.T) {
	app := newTestPB(t)
	col, err := app.FindCachedCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatalf("find superusers collection: %v", err)
	}
	createSuperuser := func(email string) *core.Record {
		t.Helper()
		rec := core.NewRecord(col)
		rec.SetEmail(email)
		rec.SetRandomPassword()
		if err := app.Save(rec); err != nil {
			t.Fatalf("create superuser %s: %v", email, err)
		}
		return rec
	}

	legacy := createSuperuser("admin@well-net.localhost")
	rec, err := findInitialSuperuser(app)
	if err != nil || rec.Id != legacy.Id {
		t.Fatalf("fallback superuser = %v, err = %v, want %s", rec, err, legacy.Id)
	}

	preferred := createSuperuser(initialSuperuserEmail)
	rec, err = findInitialSuperuser(app)
	if err != nil || rec.Id != preferred.Id {
		t.Fatalf("preferred superuser = %v, err = %v, want %s", rec, err, preferred.Id)
	}
}

func TestMobileAdminEntryIncludesSuperuserToken(t *testing.T) {
	app := newTestPB(t)
	st := store.New(app)
	if err := st.EnsureDefaults(); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	if err := installInitialSuperuser(app, nil, ""); err != nil {
		t.Fatalf("installInitialSuperuser: %v", err)
	}
	entries, err := loadMobileEntries(st, 7799)
	if err != nil {
		t.Fatalf("loadMobileEntries: %v", err)
	}
	if len(entries) == 0 || entries[0].Kind != mobileui.KindAdmin {
		t.Fatalf("entries = %+v, want admin entry first", entries)
	}
	const prefix = "http://we-net.localhost:7799/#token="
	if !strings.HasPrefix(entries[0].URL, prefix) {
		t.Fatalf("admin entry URL = %q, want prefix %q", entries[0].URL, prefix)
	}
	token := strings.TrimPrefix(entries[0].URL, prefix)

	mux, _ := newTestMux(t, app)
	status, raw := doPBRequest(t, mux, token, http.MethodGet, "/api/collections/settings/records", "127.0.0.1:40000", nil)
	if status != http.StatusOK {
		t.Fatalf("admin token settings list status = %d, body = %s", status, raw)
	}
}

func newTestMux(t *testing.T, app core.App) (http.Handler, string) {
	t.Helper()
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	mux, err := r.BuildMux()
	if err != nil {
		t.Fatalf("BuildMux: %v", err)
	}
	return mux, superuserToken(t, app)
}

func superuserToken(t *testing.T, app core.App) string {
	t.Helper()
	rec, err := findInitialSuperuser(app)
	if err != nil {
		t.Fatalf("find initial superuser: %v", err)
	}
	token, err := rec.NewAuthToken()
	if err != nil {
		t.Fatalf("NewAuthToken: %v", err)
	}
	return token
}

func doPBRequest(t *testing.T, mux http.Handler, token, method, path, remoteAddr string, body any) (int, []byte) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = remoteAddr
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func TestPBRequestsRequireSuperuserAuth(t *testing.T) {
	app := newTestPB(t)
	if err := store.New(app).EnsureDefaults(); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	if err := installInitialSuperuser(app, nil, ""); err != nil {
		t.Fatalf("installInitialSuperuser: %v", err)
	}
	mux, token := newTestMux(t, app)

	const loopback = "127.0.0.1:40000"

	status, raw := doPBRequest(t, mux, "", http.MethodGet, "/api/collections/settings/records", loopback, nil)
	if status != http.StatusForbidden {
		t.Fatalf("unauthenticated loopback settings list status = %d, want 403; body = %s", status, raw)
	}

	status, raw = doPBRequest(t, mux, token, http.MethodGet, "/api/collections/settings/records", loopback, nil)
	if status != http.StatusOK {
		t.Fatalf("authenticated settings list status = %d, body = %s", status, raw)
	}
	var settingsList struct {
		TotalItems int `json:"totalItems"`
	}
	if err := json.Unmarshal(raw, &settingsList); err != nil || settingsList.TotalItems != 4 {
		t.Fatalf("settings list = %s, err = %v", raw, err)
	}

	status, raw = doPBRequest(t, mux, "", http.MethodGet, "/api/collections/settings/records", "203.0.113.9:40000", nil)
	if status != http.StatusForbidden {
		t.Fatalf("non-loopback settings list status = %d, want 403; body = %s", status, raw)
	}

	status, raw = doPBRequest(t, mux, token, http.MethodPost, "/api/collections/services/records", loopback, map[string]any{
		"name":     "blog",
		"upstream": "127.0.0.1:8080",
	})
	if status != http.StatusOK {
		t.Fatalf("create service status = %d, body = %s", status, raw)
	}
	var svc map[string]any
	if err := json.Unmarshal(raw, &svc); err != nil {
		t.Fatal(err)
	}
	if svc["enabled"] != true {
		t.Errorf("service default enabled = %#v, want true", svc["enabled"])
	}

	status, raw = doPBRequest(t, mux, token, http.MethodPost, "/api/collections/services/records", loopback, map[string]any{
		"name":     "blog",
		"upstream": "127.0.0.1:8081",
	})
	if status != http.StatusBadRequest {
		t.Fatalf("duplicate service status = %d, want 400; body = %s", status, raw)
	}
	var pbErr struct {
		Status  int            `json:"status"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &pbErr); err != nil {
		t.Fatalf("decode duplicate error: %v; body = %s", err, raw)
	}
	if pbErr.Status != http.StatusBadRequest || pbErr.Message == "" {
		t.Errorf("unexpected PB error shape: %s", raw)
	}
	if _, ok := pbErr.Data["name"]; !ok {
		t.Errorf("duplicate error missing data.name: %s", raw)
	}

	status, raw = doPBRequest(t, mux, token, http.MethodGet, "/api/collections/services/records/missingid", loopback, nil)
	if status != http.StatusNotFound || !strings.Contains(string(raw), `"status":404`) {
		t.Fatalf("missing service status = %d, body = %s", status, raw)
	}

	psk := strings.Repeat("cd", 32)
	status, raw = doPBRequest(t, mux, token, http.MethodPost, "/api/collections/friends/records", loopback, map[string]any{
		"alias":       "alice",
		"peer_public": strings.Repeat("ab", 32),
		"psk":         psk,
	})
	if status != http.StatusOK {
		t.Fatalf("create friend status = %d, body = %s", status, raw)
	}
	text := string(raw)
	if !strings.Contains(text, `"has_psk":true`) {
		t.Errorf("friend response missing has_psk: %s", text)
	}
	if !strings.Contains(text, psk) {
		t.Errorf("superuser friend response missing psk: %s", text)
	}

	status, raw = doPBRequest(t, mux, token, http.MethodGet, "/api/collections/friends/records", loopback, nil)
	if status != http.StatusOK {
		t.Fatalf("list friends status = %d, body = %s", status, raw)
	}
	if !strings.Contains(string(raw), psk) {
		t.Errorf("superuser friends list missing psk: %s", raw)
	}
}

func TestHomeDiscoveryReflectsStoreChanges(t *testing.T) {
	app := newTestPB(t)
	st := store.New(app)
	if err := st.EnsureDefaults(); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	if err := installInitialSuperuser(app, nil, ""); err != nil {
		t.Fatalf("installInitialSuperuser: %v", err)
	}
	mux, token := newTestMux(t, app)
	homeInfo := newHomeInfoProvider(st)
	st.OnEvent(func(ev store.Event) error {
		if ev.Collection == store.CollectionServices || ev.Collection == store.CollectionProfiles {
			homeInfo.ClearDiscoveryCache()
		}
		return nil
	})
	caddymod.SetRuntime(&caddymod.Runtime{Info: func() (caddymod.HomeInfo, error) {
		return homeInfo.Info("")
	}})
	t.Cleanup(func() { caddymod.SetRuntime(nil) })

	const loopback = "127.0.0.1:40000"

	type discovery struct {
		V        int `json:"v"`
		Services []struct {
			Name        string `json:"name"`
			Title       string `json:"title"`
			Description string `json:"description"`
		} `json:"services"`
	}
	getDiscovery := func() (discovery, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "http://we.localhost/.well-known/we-local.json", nil)
		req.Host = "we.localhost:7799"
		rec := httptest.NewRecorder()
		home := caddymod.Home{}
		if err := home.ServeHTTP(rec, req, nil); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("discovery status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var got discovery
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode discovery: %v; body = %s", err, rec.Body.String())
		}
		return got, rec.Body.String()
	}

	got, _ := getDiscovery()
	if got.V != 1 || len(got.Services) != 1 || got.Services[0].Name != "@" || got.Services[0].Title != "主页" {
		t.Fatalf("initial discovery = %+v", got)
	}

	settingIDs := map[string]string{}
	status, raw := doPBRequest(t, mux, token, http.MethodGet, "/api/collections/settings/records", loopback, nil)
	if status != http.StatusOK {
		t.Fatalf("list settings status = %d, body = %s", status, raw)
	}
	var settingsList struct {
		Items []struct {
			ID  string `json:"id"`
			Key string `json:"key"`
		} `json:"items"`
	}
	if err := json.Unmarshal(raw, &settingsList); err != nil {
		t.Fatal(err)
	}
	for _, item := range settingsList.Items {
		settingIDs[item.Key] = item.ID
	}

	status, raw = doPBRequest(t, mux, token, http.MethodPatch, "/api/collections/settings/records/"+settingIDs["name"], loopback, map[string]any{
		"value": "alice",
	})
	if status != http.StatusOK {
		t.Fatalf("patch name status = %d, body = %s", status, raw)
	}
	status, raw = doPBRequest(t, mux, token, http.MethodPatch, "/api/collections/settings/records/"+settingIDs["profile"], loopback, map[string]any{
		"value": map[string]string{"title": "Alice", "bio": "hi"},
	})
	if status != http.StatusOK {
		t.Fatalf("patch profile status = %d, body = %s", status, raw)
	}

	got, text := getDiscovery()
	if got.V != 1 || len(got.Services) != 1 || got.Services[0].Name != "@" {
		t.Fatalf("discovery after settings patch = %+v", got)
	}
	var rawDiscovery map[string]any
	if err := json.Unmarshal([]byte(text), &rawDiscovery); err != nil {
		t.Fatalf("decode raw discovery: %v", err)
	}
	if _, ok := rawDiscovery["name"]; ok {
		t.Fatalf("discovery leaks name: %s", text)
	}
	if _, ok := rawDiscovery["profile"]; ok {
		t.Fatalf("discovery leaks profile: %s", text)
	}

	createService := func(body map[string]any) {
		t.Helper()
		status, raw := doPBRequest(t, mux, token, http.MethodPost, "/api/collections/services/records", loopback, body)
		if status != http.StatusOK {
			t.Fatalf("create service %v status = %d, body = %s", body, status, raw)
		}
	}
	createService(map[string]any{"name": "blog", "title": "博客", "description": "文章", "upstream": "127.0.0.1:8080"})
	createService(map[string]any{"name": "docs", "upstream": "127.0.0.1:8081", "enabled": false})
	homeRec, err := app.FindFirstRecordByData("services", "name", "@")
	if err != nil {
		t.Fatalf("find preset @ service: %v", err)
	}
	status, raw = doPBRequest(t, mux, token, http.MethodPatch, "/api/collections/services/records/"+homeRec.Id, loopback, map[string]any{
		"title":    "主页",
		"upstream": "127.0.0.1:9000",
	})
	if status != http.StatusOK {
		t.Fatalf("patch @ service status = %d, body = %s", status, raw)
	}

	got, text = getDiscovery()
	if len(got.Services) != 2 || got.Services[0].Name != "@" || got.Services[0].Title != "主页" ||
		got.Services[1].Name != "blog" || got.Services[1].Title != "博客" || got.Services[1].Description != "文章" {
		t.Fatalf("services after create = %+v", got.Services)
	}
	if strings.Contains(text, "127.0.0.1") || strings.Contains(text, "upstream") {
		t.Errorf("discovery leaks upstream: %s", text)
	}

	req := httptest.NewRequest(http.MethodGet, "http://we.localhost/", nil)
	req.Host = "we.localhost:7799"
	rec := httptest.NewRecorder()
	home := caddymod.Home{}
	if err := home.ServeHTTP(rec, req, nil); err != nil {
		t.Fatal(err)
	}
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "<title>Alice</title>") || !strings.Contains(body, "<p>hi</p>") {
		t.Errorf("homepage status = %d, body = %s", rec.Code, body)
	}
}

type fakeHomeStore struct {
	settings     store.Settings
	services     []store.Service
	profiles     []store.PolicyProfile
	serviceCalls int
}

func (s *fakeHomeStore) GetSettings() (store.Settings, error) { return s.settings, nil }

func (s *fakeHomeStore) ListEnabledServices() ([]store.Service, error) {
	s.serviceCalls++
	out := make([]store.Service, 0, len(s.services))
	for _, svc := range s.services {
		if svc.Enabled {
			out = append(out, svc)
		}
	}
	return out, nil
}

func (s *fakeHomeStore) ListProfiles() ([]store.PolicyProfile, error) {
	return append([]store.PolicyProfile(nil), s.profiles...), nil
}

func TestHomeInfoProviderFiltersAndCachesByProfile(t *testing.T) {
	st := &fakeHomeStore{
		settings: store.Settings{Name: "alice"},
		services: []store.Service{
			{Name: "@", Enabled: true},
			{Name: "blog", Title: "博客", Enabled: true},
			{Name: "docs", Enabled: true},
			{Name: "off", Enabled: false},
		},
		profiles: []store.PolicyProfile{
			{ID: "p-default", IsDefault: true, AllowedServices: []string{"@"}},
			{ID: "p-blog", AllowedServices: []string{"@", "blog"}},
		},
	}
	provider := newHomeInfoProvider(st)

	all, err := provider.Info("")
	if err != nil {
		t.Fatalf("Info all: %v", err)
	}
	if len(all.Services) != 3 || all.Services[0].Name != "@" || all.Services[1].Name != "blog" || all.Services[2].Name != "docs" {
		t.Fatalf("all services = %+v", all.Services)
	}
	if _, err := provider.Info(""); err != nil {
		t.Fatalf("Info all cached: %v", err)
	}
	if st.serviceCalls != 1 {
		t.Fatalf("service calls after cached read = %d, want 1", st.serviceCalls)
	}

	defaultProfile, err := provider.Info("p-default")
	if err != nil {
		t.Fatalf("Info default profile: %v", err)
	}
	if len(defaultProfile.Services) != 1 || defaultProfile.Services[0].Name != "@" {
		t.Fatalf("default profile services = %+v, want homepage only", defaultProfile.Services)
	}
	blogProfile, err := provider.Info("p-blog")
	if err != nil {
		t.Fatalf("Info blog profile: %v", err)
	}
	if len(blogProfile.Services) != 2 || blogProfile.Services[0].Name != "@" || blogProfile.Services[1].Name != "blog" {
		t.Fatalf("blog profile services = %+v", blogProfile.Services)
	}
	callsAfterProfiles := st.serviceCalls
	if _, err := provider.Info("p-blog"); err != nil {
		t.Fatalf("Info blog cached: %v", err)
	}
	if st.serviceCalls != callsAfterProfiles {
		t.Fatalf("cached profile read refetched services: %d -> %d", callsAfterProfiles, st.serviceCalls)
	}

	st.settings.Name = "bob"
	updated, err := provider.Info("p-blog")
	if err != nil {
		t.Fatalf("Info after settings change: %v", err)
	}
	if updated.Name != "bob" {
		t.Fatalf("settings not live: name = %q", updated.Name)
	}
	if st.serviceCalls != callsAfterProfiles {
		t.Fatalf("settings change refetched services: %d -> %d", callsAfterProfiles, st.serviceCalls)
	}

	rec := httptest.NewRecorder()
	provider.ServeDiscovery("p-blog", rec, httptest.NewRequest(http.MethodGet, "/.well-known/we-local.json", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("ServeDiscovery status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var doc discoveryDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode discovery: %v; body = %s", err, rec.Body.String())
	}
	if doc.V != 1 || len(doc.Services) != 2 || doc.Services[0].Name != "@" || doc.Services[1].Name != "blog" {
		t.Fatalf("discovery doc = %+v", doc)
	}
	if strings.Contains(rec.Body.String(), "name\">") || strings.Contains(rec.Body.String(), `"profile"`) {
		t.Fatalf("discovery leaks settings fields: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	provider.ServeDiscovery("p-blog", rec, httptest.NewRequest(http.MethodHead, "/.well-known/we-local.json", nil))
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Fatalf("HEAD discovery = %d body=%q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	provider.ServeDiscovery("p-blog", rec, httptest.NewRequest(http.MethodPost, "/.well-known/we-local.json", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST discovery status = %d, want 405", rec.Code)
	}

	provider.ClearDiscoveryCache()
	if _, err := provider.Info("p-blog"); err != nil {
		t.Fatalf("Info after clear: %v", err)
	}
	if st.serviceCalls != callsAfterProfiles+1 {
		t.Fatalf("service calls after clear = %d, want %d", st.serviceCalls, callsAfterProfiles+1)
	}
}

func TestHomeInfoProviderOrdersServicesByProfile(t *testing.T) {
	st := &fakeHomeStore{
		services: []store.Service{
			{Name: "@", Enabled: true},
			{Name: "blog", Enabled: true},
			{Name: "docs", Enabled: true},
			{Name: "off", Enabled: false},
		},
		profiles: []store.PolicyProfile{
			{ID: "p-ordered", AllowedServices: []string{"docs", "@", "blog", "off", "missing"}},
		},
	}
	provider := newHomeInfoProvider(st)

	info, err := provider.Info("p-ordered")
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
	names := make([]string, 0, len(info.Services))
	for _, svc := range info.Services {
		names = append(names, svc.Name)
	}
	if strings.Join(names, ",") != "docs,@,blog" {
		t.Fatalf("profile services order = %v, want [docs @ blog]", names)
	}

	rec := httptest.NewRecorder()
	provider.ServeDiscovery("p-ordered", rec, httptest.NewRequest(http.MethodGet, "/.well-known/we-local.json", nil))
	var doc discoveryDocument
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode discovery: %v; body = %s", err, rec.Body.String())
	}
	names = names[:0]
	for _, svc := range doc.Services {
		names = append(names, svc.Name)
	}
	if strings.Join(names, ",") != "docs,@,blog" {
		t.Fatalf("discovery services order = %v, want [docs @ blog]", names)
	}
}

func TestPairRoutesRegistered(t *testing.T) {
	app := newTestPB(t)
	st := store.New(app)
	if err := st.EnsureDefaults(); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	if err := installInitialSuperuser(app, nil, ""); err != nil {
		t.Fatalf("installInitialSuperuser: %v", err)
	}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	registerPairRoutes(r, pair.NewService(st, nil, nil))
	mux, err := r.BuildMux()
	if err != nil {
		t.Fatalf("BuildMux: %v", err)
	}

	const loopback = "127.0.0.1:40000"
	status, raw := doPBRequest(t, mux, superuserToken(t, app), http.MethodPost, "/api/welocal/pair/join", loopback, map[string]any{
		"link": "http://bad",
		"code": "123456",
	})
	if status != http.StatusBadRequest {
		t.Fatalf("join bad link status = %d, body = %s", status, raw)
	}
	if !strings.Contains(string(raw), "邀请链接无效") || !strings.Contains(string(raw), `"status":400`) {
		t.Fatalf("unexpected join error: %s", raw)
	}
}

func TestVersionRouteRegistered(t *testing.T) {
	app := newTestPB(t)
	mygo.App.SetVersion("1.2.3")
	t.Cleanup(func() { mygo.App.SetVersion("") })

	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	registerVersionRoute(r)
	mux, err := r.BuildMux()
	if err != nil {
		t.Fatalf("BuildMux: %v", err)
	}

	status, raw := doPBRequest(t, mux, "", http.MethodGet, "/api/welocal/version", "127.0.0.1:40000", nil)
	if status != http.StatusOK {
		t.Fatalf("version status = %d, body = %s", status, raw)
	}
	var payload struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode version: %v; body = %s", err, raw)
	}
	if payload.Version != "1.2.3" {
		t.Fatalf("version = %q, want 1.2.3", payload.Version)
	}
}

func TestKeypairRouteRegistered(t *testing.T) {
	app := newTestPB(t)
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	registerKeypairRoute(r)
	mux, err := r.BuildMux()
	if err != nil {
		t.Fatalf("BuildMux: %v", err)
	}

	status, raw := doPBRequest(t, mux, "", http.MethodPost, "/api/welocal/keypair", "127.0.0.1:40000", nil)
	if status != http.StatusOK {
		t.Fatalf("keypair status = %d, body = %s", status, raw)
	}
	var payload struct {
		IdentityPrivate string `json:"identity_private"`
		IdentityPublic  string `json:"identity_public"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode keypair: %v; body = %s", err, raw)
	}
	if len(payload.IdentityPrivate) != 64 || len(payload.IdentityPublic) != 64 {
		t.Fatalf("keypair lengths = (%d, %d), want 64/64; body = %s", len(payload.IdentityPrivate), len(payload.IdentityPublic), raw)
	}
}

func TestAppVersionFallback(t *testing.T) {
	mygo.App.SetVersion("")
	t.Cleanup(func() { mygo.App.SetVersion("") })
	if got := appVersion(); got != "0.0.0" {
		t.Fatalf("appVersion() = %q, want 0.0.0", got)
	}
}

type friendInfoDoer struct {
	req  *http.Request
	body string
}

func (d *friendInfoDoer) Do(req *http.Request) (*http.Response, error) {
	d.req = req
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(d.body)),
	}, nil
}

func TestFriendServicesRouteRegistered(t *testing.T) {
	app := newTestPB(t)
	st := store.New(app)
	if err := st.EnsureDefaults(); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	if err := installInitialSuperuser(app, nil, ""); err != nil {
		t.Fatalf("installInitialSuperuser: %v", err)
	}
	doer := &friendInfoDoer{body: `{"v":1,"name":"alice","profile":{},"services":[{"name":"blog","title":"博客","description":"demo"}]}`}
	r, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	registerFriendRoutes(r, friendinfo.NewService(st, doer, func() int { return 7799 }))
	mux, err := r.BuildMux()
	if err != nil {
		t.Fatalf("BuildMux: %v", err)
	}
	token := superuserToken(t, app)

	const loopback = "127.0.0.1:40000"
	status, raw := doPBRequest(t, mux, token, http.MethodPost, "/api/collections/friends/records", loopback, map[string]any{
		"alias":       "alice",
		"peer_public": strings.Repeat("ab", 32),
		"psk":         strings.Repeat("cd", 32),
	})
	if status != http.StatusOK {
		t.Fatalf("create friend status = %d, body = %s", status, raw)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &created); err != nil || created.ID == "" {
		t.Fatalf("decode friend: %v; body = %s", err, raw)
	}

	status, raw = doPBRequest(t, mux, token, http.MethodGet, "/api/welocal/friends/"+created.ID+"/services", loopback, nil)
	if status != http.StatusOK {
		t.Fatalf("friend services status = %d, body = %s", status, raw)
	}
	var payload struct {
		Port     int `json:"port"`
		Services []struct {
			Name        string `json:"name"`
			Title       string `json:"title"`
			Description string `json:"description"`
		} `json:"services"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode friend services: %v; body = %s", err, raw)
	}
	if payload.Port != 7799 || len(payload.Services) != 1 || payload.Services[0].Name != "blog" || payload.Services[0].Title != "博客" {
		t.Fatalf("unexpected friend services payload: %s", raw)
	}
	if doer.req == nil || doer.req.URL.String() != "http://home.alice.we.localhost/.well-known/we-local.json" {
		t.Fatalf("unexpected tunnel request: %#v", doer.req)
	}

	status, raw = doPBRequest(t, mux, token, http.MethodGet, "/api/welocal/friends/missing/services", loopback, nil)
	if status != http.StatusNotFound || !strings.Contains(string(raw), `"status":404`) {
		t.Fatalf("missing friend status = %d, body = %s", status, raw)
	}
}

func TestServiceCaddyfileValidatedBeforeSave(t *testing.T) {
	app := newTestPB(t)
	st := store.New(app)
	if err := st.EnsureDefaults(); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	if err := installInitialSuperuser(app, nil, ""); err != nil {
		t.Fatalf("installInitialSuperuser: %v", err)
	}
	st.SetServiceConfigValidator(newServiceConfigValidator(caddyfile, func() int { return 7799 }))
	mux, token := newTestMux(t, app)

	const loopback = "127.0.0.1:40000"
	status, raw := doPBRequest(t, mux, token, http.MethodPost, "/api/collections/services/records", loopback, map[string]any{
		"name":      "bad-config",
		"caddyfile": "not_a_real_directive foo",
	})
	if status != http.StatusBadRequest {
		t.Fatalf("invalid caddyfile status = %d, want 400; body = %s", status, raw)
	}
	var pbErr struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &pbErr); err != nil {
		t.Fatalf("decode error: %v; body = %s", err, raw)
	}
	if _, ok := pbErr.Data["caddyfile"]; !ok {
		t.Fatalf("validation error missing data.caddyfile: %s", raw)
	}
	status, raw = doPBRequest(t, mux, token, http.MethodGet, "/api/collections/services/records", loopback, nil)
	if status != http.StatusOK || !strings.Contains(string(raw), `"totalItems":1`) || strings.Contains(string(raw), `"bad-config"`) {
		t.Fatalf("invalid service should not be saved: status = %d, body = %s", status, raw)
	}

	status, raw = doPBRequest(t, mux, token, http.MethodPost, "/api/collections/services/records", loopback, map[string]any{
		"name":      "good-config",
		"caddyfile": `respond "ok"`,
	})
	if status != http.StatusOK {
		t.Fatalf("valid caddyfile status = %d, body = %s", status, raw)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &created); err != nil || created.ID == "" {
		t.Fatalf("decode created service: %v; body = %s", err, raw)
	}
	status, raw = doPBRequest(t, mux, token, http.MethodPatch, "/api/collections/services/records/"+created.ID, loopback, map[string]any{
		"caddyfile": `bad_directive "nope"`,
	})
	if status != http.StatusBadRequest || !strings.Contains(string(raw), `"caddyfile"`) {
		t.Fatalf("invalid patch status = %d, body = %s", status, raw)
	}
}

func TestParseHeadlessArgs(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantHeadless bool
		wantRest     []string
	}{
		{name: "no args", args: nil, wantHeadless: false, wantRest: []string{}},
		{name: "long flag", args: []string{"--headless"}, wantHeadless: true, wantRest: []string{}},
		{name: "short flag", args: []string{"-headless"}, wantHeadless: true, wantRest: []string{}},
		{
			name:         "keeps pocketbase args",
			args:         []string{"serve", "--http=127.0.0.1:8090", "--headless"},
			wantHeadless: true,
			wantRest:     []string{"serve", "--http=127.0.0.1:8090"},
		},
		{
			name:         "does not touch other args",
			args:         []string{"serve", "--dir=/tmp/pb"},
			wantHeadless: false,
			wantRest:     []string{"serve", "--dir=/tmp/pb"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			headless, rest := parseHeadlessArgs(tt.args)
			if headless != tt.wantHeadless {
				t.Fatalf("headless = %v, want %v", headless, tt.wantHeadless)
			}
			if !slices.Equal(rest, tt.wantRest) {
				t.Fatalf("rest = %q, want %q", rest, tt.wantRest)
			}
		})
	}
}

func TestWaitForShutdownReturnsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		waitForShutdown(ctx)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("waitForShutdown did not return after context cancellation")
	}
}
