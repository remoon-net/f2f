package store

import (
	"bytes"
	"crypto/ecdh"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type testEnv struct {
	st    *Store
	app   *pocketbase.PocketBase
	token string
}

func bootstrapTestApp(t *testing.T) *pocketbase.PocketBase {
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

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	app := bootstrapTestApp(t)
	st := New(app)
	if err := st.EnsureDefaults(); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}

	col, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatalf("find superusers collection: %v", err)
	}
	su := core.NewRecord(col)
	su.SetEmail("admin@we-net.localhost")
	su.SetPassword("admin@we-net.localhost")
	if err := app.Save(su); err != nil {
		t.Fatalf("create superuser: %v", err)
	}
	token, err := su.NewAuthToken()
	if err != nil {
		t.Fatalf("NewAuthToken: %v", err)
	}
	return &testEnv{st: st, app: app, token: token}
}

func (env *testEnv) do(t *testing.T, method, path string, body any) (int, []byte) {
	t.Helper()
	router, err := apis.NewRouter(env.app)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatalf("BuildMux: %v", err)
	}

	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", env.token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func decodeMap(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode %q: %v", string(raw), err)
	}
	return out
}

func assertValidationField(t *testing.T, status int, raw []byte, field string) {
	t.Helper()
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body = %s", status, raw)
	}
	var payload struct {
		Code    int            `json:"code"`
		Status  int            `json:"status"`
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode error response %q: %v", raw, err)
	}
	if payload.Code != http.StatusBadRequest && payload.Status != http.StatusBadRequest {
		t.Fatalf("error status = %d/%d, want 400; body = %s", payload.Code, payload.Status, raw)
	}
	if _, ok := payload.Data[field]; !ok {
		t.Fatalf("data missing field %q: %s", field, raw)
	}
}

func TestMigrationCreatesCollectionsAndDefaultSettings(t *testing.T) {
	app := bootstrapTestApp(t)

	for _, name := range []string{settingsCollection, friendsCollection, servicesCollection, linkersCollection, profilesCollection} {
		if _, err := app.FindCollectionByNameOrId(name); err != nil {
			t.Fatalf("collection %q missing: %v", name, err)
		}
	}

	total, err := app.CountRecords(settingsCollection)
	if err != nil {
		t.Fatal(err)
	}
	if total != int64(len(defaultSettingKeys)) {
		t.Fatalf("settings count = %d, want %d", total, len(defaultSettingKeys))
	}

	settingsCol, err := app.FindCollectionByNameOrId(settingsCollection)
	if err != nil {
		t.Fatal(err)
	}
	if settingsCol.Fields.GetByName("key") == nil || settingsCol.Fields.GetByName("value") == nil {
		t.Fatalf("settings collection must have key/value fields")
	}
	if settingsCol.Fields.GetByName("do_action") != nil {
		t.Errorf("settings collection must not have do_action")
	}

	friendsCol, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"identity_private", "psk"} {
		field, ok := friendsCol.Fields.GetByName(name).(*core.TextField)
		if !ok || !field.Hidden {
			t.Errorf("friends.%s must be hidden", name)
		}
	}
	doAction, ok := friendsCol.Fields.GetByName("do_action").(*core.SelectField)
	if !ok || len(doAction.Values) != 3 || doAction.Values[0] != actionReconnect || doAction.Values[1] != actionDisconnect || doAction.Values[2] != actionRegenerateCode {
		t.Errorf("friends.do_action = %#v", doAction)
	}
	profilesCol, err := app.FindCollectionByNameOrId(profilesCollection)
	if err != nil {
		t.Fatal(err)
	}
	directPolicy, ok := profilesCol.Fields.GetByName("direct_policy").(*core.SelectField)
	if !ok || !strings.EqualFold(strings.Join(directPolicy.Values, ","), "auto,relay_only,direct_only") {
		t.Errorf("profiles.direct_policy = %#v", directPolicy)
	}
	if _, ok := profilesCol.Fields.GetByName("is_default").(*core.BoolField); !ok {
		t.Errorf("profiles.is_default missing")
	}
	profileField, ok := friendsCol.Fields.GetByName("profile").(*core.RelationField)
	if !ok || profileField.CollectionId != profilesCol.Id || profileField.MaxSelect != 1 || profileField.CascadeDelete {
		t.Errorf("friends.profile = %#v", profileField)
	}
	if friendsCol.Fields.GetByName("direct_policy") != nil {
		t.Errorf("friends.direct_policy should be removed")
	}
	profileRecords, err := app.FindAllRecords(profilesCollection)
	if err != nil {
		t.Fatal(err)
	}
	if len(profileRecords) != 1 {
		t.Fatalf("profiles count = %d, want 1", len(profileRecords))
	}
	defaultProfile := profileRecords[0]
	if !defaultProfile.GetBool("is_default") || defaultProfile.GetString("direct_policy") != DirectPolicyAuto || defaultProfile.GetString("name") != defaultProfileName {
		t.Errorf("default profile = %+v", defaultProfile)
	}
	servicesCol, err := app.FindCollectionByNameOrId(servicesCollection)
	if err != nil {
		t.Fatal(err)
	}
	if f, ok := servicesCol.Fields.GetByName("do_action").(*core.SelectField); !ok || len(f.Values) != 1 || f.Values[0] != actionReload {
		t.Errorf("services.do_action = %#v", f)
	}
	homeRec, err := app.FindFirstRecordByData(servicesCollection, "name", homeServiceName)
	if err != nil {
		t.Fatalf("preset @ service missing: %v", err)
	}
	if !homeRec.GetBool("enabled") || homeRec.GetString("upstream") != "" || homeRec.GetString("caddyfile") != "" {
		t.Errorf("preset @ service = %+v", homeRec)
	}
	allowedField, ok := profilesCol.Fields.GetByName("allowed_services").(*core.RelationField)
	if !ok || allowedField.CollectionId != servicesCol.Id || allowedField.MaxSelect <= 1 || allowedField.CascadeDelete {
		t.Errorf("profiles.allowed_services = %#v", allowedField)
	}
	if got := defaultProfile.GetStringSlice("allowed_services"); len(got) != 1 || got[0] != homeRec.Id {
		t.Errorf("default profile allowed_services = %v, want [%s]", got, homeRec.Id)
	}
	linkersCol, err := app.FindCollectionByNameOrId(linkersCollection)
	if err != nil {
		t.Fatal(err)
	}
	if f, ok := linkersCol.Fields.GetByName("do_action").(*core.SelectField); !ok || len(f.Values) != 2 ||
		f.Values[0] != actionReconnect || f.Values[1] != actionDisconnect {
		t.Errorf("linkers.do_action = %#v", f)
	}

	st := New(app)
	settings, err := st.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Name != "" {
		t.Errorf("unexpected default settings: %+v", settings)
	}
	if settings.Profile != (Profile{}) {
		t.Errorf("default profile = %+v", settings.Profile)
	}
	if len(settings.StunURLs) != 1 || settings.StunURLs[0] != "stun:stun.remoon.net:80" {
		t.Errorf("default stun_urls = %#v", settings.StunURLs)
	}
	if settings.LocalListen {
		t.Errorf("default local_listen = true, want false")
	}

	if err := st.EnsureDefaults(); err != nil {
		t.Fatal(err)
	}
	again, err := st.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if again.Name != "" {
		t.Errorf("settings changed after EnsureDefaults: %+v", again)
	}
	total, err = app.CountRecords(settingsCollection)
	if err != nil {
		t.Fatal(err)
	}
	if total != int64(len(defaultSettingKeys)) {
		t.Fatalf("settings count after EnsureDefaults = %d, want %d", total, len(defaultSettingKeys))
	}
}

func TestMigrationsWithStoreHooksRegistered(t *testing.T) {
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  t.TempDir(),
		HideStartBanner: true,
	})
	New(app)
	if err := app.Bootstrap(); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if err := app.RunAllMigrations(); err != nil {
		t.Fatalf("RunAllMigrations: %v", err)
	}
	t.Cleanup(func() {
		if err := app.ResetBootstrapState(); err != nil {
			t.Errorf("ResetBootstrapState: %v", err)
		}
	})
	records, err := app.FindAllRecords(profilesCollection)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || !records[0].GetBool("is_default") {
		t.Fatalf("profiles after migrations = %+v", records)
	}
}

func TestMigrateProfilesFromFriendDirectPolicy(t *testing.T) {
	app := bootstrapTestApp(t)
	if err := migrateProfilesDown(app); err != nil {
		t.Fatalf("migrateProfilesDown: %v", err)
	}
	friendsCol, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		t.Fatal(err)
	}
	createFriend := func(alias, policy string) {
		t.Helper()
		rec := core.NewRecord(friendsCol)
		rec.Set("alias", alias)
		rec.Set("identity_private", strings.Repeat("11", 32))
		rec.Set("identity_public", strings.Repeat("22", 32))
		rec.Set("peer_public", strings.Repeat("33", 32))
		rec.Set("psk", strings.Repeat("44", 32))
		rec.Set("direct_policy", policy)
		rec.Set("enabled", true)
		if err := app.Save(rec); err != nil {
			t.Fatalf("create friend %s: %v", alias, err)
		}
	}
	createFriend("auto", DirectPolicyAuto)
	createFriend("relay", DirectPolicyRelayOnly)
	createFriend("direct", DirectPolicyDirectOnly)

	if err := migrateProfilesUp(app); err != nil {
		t.Fatalf("migrateProfilesUp: %v", err)
	}

	friendsCol, err = app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		t.Fatal(err)
	}
	if friendsCol.Fields.GetByName("direct_policy") != nil {
		t.Errorf("friends.direct_policy should be removed")
	}
	profileRecords, err := app.FindAllRecords(profilesCollection)
	if err != nil {
		t.Fatal(err)
	}
	policyByProfile := map[string]string{}
	defaults := 0
	for _, rec := range profileRecords {
		policyByProfile[rec.Id] = rec.GetString("direct_policy")
		if rec.GetBool("is_default") {
			defaults++
			if rec.GetString("direct_policy") != DirectPolicyAuto {
				t.Errorf("default profile policy = %q", rec.GetString("direct_policy"))
			}
		}
	}
	if defaults != 1 {
		t.Fatalf("default profiles = %d, want 1", defaults)
	}
	expectPolicy := map[string]string{
		"auto":  "",
		"relay": DirectPolicyRelayOnly,
	}
	for alias, want := range expectPolicy {
		rec, err := app.FindFirstRecordByData(friendsCollection, "alias", alias)
		if err != nil {
			t.Fatal(err)
		}
		profileID := rec.GetString("profile")
		if want == "" {
			if profileID != "" {
				t.Errorf("friend %s profile = %q, want empty", alias, profileID)
			}
			continue
		}
		if profileID == "" || policyByProfile[profileID] != want {
			t.Errorf("friend %s profile = %q (policy %q), want %q", alias, profileID, policyByProfile[profileID], want)
		}
	}
	directRec, err := app.FindFirstRecordByData(friendsCollection, "alias", "direct")
	if err != nil {
		t.Fatal(err)
	}
	if got := policyByProfile[directRec.GetString("profile")]; got != DirectPolicyDirectOnly {
		t.Errorf("friend direct profile policy = %q, want %q", got, DirectPolicyDirectOnly)
	}
}

func TestFriendsAPIAndHooks(t *testing.T) {
	env := newTestEnv(t)
	peerPublic := strings.Repeat("ab", 32)
	psk := strings.Repeat("cd", 32)

	status, raw := env.do(t, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":        "alice",
		"display_name": "Alice",
		"peer_public":  peerPublic,
		"psk":          psk,
	})
	if status != http.StatusOK {
		t.Fatalf("create alice status = %d, body = %s", status, raw)
	}
	created := decodeMap(t, raw)
	if got, _ := created["psk"].(string); got != psk {
		t.Errorf("superuser create response psk = %#v, want %q", created["psk"], psk)
	}
	if got, _ := created["identity_private"].(string); len(got) != 64 {
		t.Errorf("superuser create response identity_private = %#v, want 64 hex chars", created["identity_private"])
	}
	if created["has_psk"] != true {
		t.Errorf("has_psk = %#v, want true", created["has_psk"])
	}
	if created["enabled"] != true {
		t.Errorf("default enabled = %#v, want true", created["enabled"])
	}
	if created["profile"] != "" {
		t.Errorf("default profile = %#v, want empty", created["profile"])
	}

	rec, err := env.app.FindFirstRecordByData(friendsCollection, "alias", "alice")
	if err != nil {
		t.Fatal(err)
	}
	privateHex := rec.GetString("identity_private")
	publicHex := rec.GetString("identity_public")
	privBytes, err := hex.DecodeString(privateHex)
	if err != nil {
		t.Fatal(err)
	}
	privKey, err := ecdh.X25519().NewPrivateKey(privBytes)
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(privKey.PublicKey().Bytes()); got != publicHex {
		t.Errorf("identity_public %q does not match private key (%q)", publicHex, got)
	}
	if rec.GetString("psk") != psk {
		t.Errorf("stored psk = %q, want %q", rec.GetString("psk"), psk)
	}
	if !rec.GetBool("has_psk") {
		t.Error("stored has_psk = false, want true")
	}

	status, raw = env.do(t, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":       "alice",
		"peer_public": peerPublic,
		"psk":         psk,
	})
	assertValidationField(t, status, raw, "alias")

	invalidCreates := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"bad alias", map[string]any{"alias": "Alice!", "peer_public": peerPublic, "psk": psk}, "alias"},
		{"bad peer key", map[string]any{"alias": "bad-pe", "peer_public": "xyz", "psk": psk}, "peer_public"},
		{"missing secrets", map[string]any{"alias": "no-secret", "peer_public": peerPublic}, "psk"},
		{"bad psk", map[string]any{"alias": "bad-psk", "peer_public": peerPublic, "psk": "1234"}, "psk"},
		{"bad whip urls", map[string]any{"alias": "bad-whip", "peer_public": peerPublic, "psk": psk, "whip_urls": "bad"}, "whip_urls"},
		{"bad profile", map[string]any{"alias": "bad-profile", "peer_public": peerPublic, "psk": psk, "profile": "missing-profile"}, "profile"},
	}
	for _, tc := range invalidCreates {
		status, raw := env.do(t, http.MethodPost, "/api/collections/friends/records", tc.body)
		t.Run(tc.name, func(t *testing.T) {
			assertValidationField(t, status, raw, tc.field)
		})
	}

	status, raw = env.do(t, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":        "bob",
		"peer_public":  strings.Repeat("ef", 32),
		"pairing_code": "abc123",
		"enabled":      false,
	})
	if status != http.StatusOK {
		t.Fatalf("create bob status = %d, body = %s", status, raw)
	}
	bobCreated := decodeMap(t, raw)
	if bobCreated["enabled"] != false || bobCreated["has_psk"] != false {
		t.Errorf("pairing-only bob = %#v", bobCreated)
	}
	bobID, _ := bobCreated["id"].(string)
	if bobID == "" {
		t.Fatalf("bob id missing: %s", raw)
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/friends/records/"+bobID, map[string]any{
		"pairing_code": "",
	})
	assertValidationField(t, status, raw, "psk")

	status, raw = env.do(t, http.MethodPost, "/api/collections/profiles/records", map[string]any{
		"name":          "仅 WS 中继",
		"direct_policy": DirectPolicyRelayOnly,
	})
	if status != http.StatusOK {
		t.Fatalf("create profile status = %d, body = %s", status, raw)
	}
	relayProfile := decodeMap(t, raw)
	relayProfileID, _ := relayProfile["id"].(string)
	if relayProfileID == "" {
		t.Fatalf("profile id missing: %s", raw)
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/friends/records/"+bobID, map[string]any{
		"display_name": "Bob",
		"psk":          psk,
		"pairing_code": "",
		"enabled":      true,
		"profile":      relayProfileID,
	})
	if status != http.StatusOK {
		t.Fatalf("patch bob status = %d, body = %s", status, raw)
	}
	bobUpdated := decodeMap(t, raw)
	if bobUpdated["has_psk"] != true || bobUpdated["enabled"] != true || bobUpdated["display_name"] != "Bob" {
		t.Errorf("updated bob = %#v", bobUpdated)
	}
	if bobUpdated["profile"] != relayProfileID {
		t.Errorf("updated bob profile = %#v, want %q", bobUpdated["profile"], relayProfileID)
	}
	bobRec, err := env.app.FindRecordById(friendsCollection, bobID)
	if err != nil {
		t.Fatal(err)
	}
	if !bobRec.GetBool("has_psk") || bobRec.GetString("psk") != psk {
		t.Errorf("stored bob psk/has_psk = %q/%v", bobRec.GetString("psk"), bobRec.GetBool("has_psk"))
	}
	if bobRec.GetString("profile") != relayProfileID {
		t.Errorf("stored bob profile = %q, want %q", bobRec.GetString("profile"), relayProfileID)
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/friends/records/"+bobID, map[string]any{
		"do_action": "reconnect",
	})
	if status != http.StatusOK {
		t.Fatalf("patch do_action status = %d, body = %s", status, raw)
	}
	if action, _ := decodeMap(t, raw)["do_action"].(string); action != "" {
		t.Errorf("response do_action = %q, want empty", action)
	}
	bobRec, err = env.app.FindRecordById(friendsCollection, bobID)
	if err != nil {
		t.Fatal(err)
	}
	if bobRec.GetString("do_action") != "" {
		t.Errorf("stored do_action = %q, want empty", bobRec.GetString("do_action"))
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/friends/records/"+bobID, map[string]any{
		"do_action": "disconnect",
	})
	if status != http.StatusOK {
		t.Fatalf("patch disconnect status = %d, body = %s", status, raw)
	}
	disconnected := decodeMap(t, raw)
	if action, _ := disconnected["do_action"].(string); action != "" {
		t.Errorf("disconnect response do_action = %q, want empty", action)
	}
	if disconnected["enabled"] != false {
		t.Errorf("disconnect response enabled = %#v, want false", disconnected["enabled"])
	}
	bobRec, err = env.app.FindRecordById(friendsCollection, bobID)
	if err != nil {
		t.Fatal(err)
	}
	if bobRec.GetString("do_action") != "" || bobRec.GetBool("enabled") {
		t.Errorf("stored bob after disconnect do_action=%q enabled=%v, want empty/false", bobRec.GetString("do_action"), bobRec.GetBool("enabled"))
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/friends/records/"+bobID, map[string]any{
		"do_action": "bogus",
	})
	assertValidationField(t, status, raw, "do_action")

	status, raw = env.do(t, http.MethodGet, "/api/collections/friends/records", nil)
	if status != http.StatusOK {
		t.Fatalf("list friends status = %d, body = %s", status, raw)
	}
	listText := string(raw)
	for _, expected := range []string{privateHex, psk} {
		if !strings.Contains(listText, expected) {
			t.Errorf("friends list missing superuser-visible secret %q: %s", expected, listText)
		}
	}

	status, raw = env.do(t, http.MethodDelete, "/api/collections/friends/records/"+bobID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete bob status = %d, body = %s", status, raw)
	}
	status, _ = env.do(t, http.MethodGet, "/api/collections/friends/records/"+bobID, nil)
	if status != http.StatusNotFound {
		t.Fatalf("get deleted bob status = %d, want 404", status)
	}
}

func TestProfilesAPIAndHooks(t *testing.T) {
	env := newTestEnv(t)

	homeRec, err := env.app.FindFirstRecordByData(servicesCollection, "name", homeServiceName)
	if err != nil {
		t.Fatalf("preset @ service missing: %v", err)
	}
	status, raw := env.do(t, http.MethodPost, "/api/collections/services/records", map[string]any{
		"name":     "blog",
		"upstream": "127.0.0.1:8080",
	})
	if status != http.StatusOK {
		t.Fatalf("create blog service status = %d, body = %s", status, raw)
	}
	blogID, _ := decodeMap(t, raw)["id"].(string)

	status, raw = env.do(t, http.MethodGet, "/api/collections/profiles/records", nil)
	if status != http.StatusOK {
		t.Fatalf("list profiles status = %d, body = %s", status, raw)
	}
	list := decodeMap(t, raw)
	items, _ := list["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("default profiles = %#v", items)
	}
	defaultItem, _ := items[0].(map[string]any)
	defaultID, _ := defaultItem["id"].(string)
	if defaultItem["is_default"] != true || defaultItem["direct_policy"] != DirectPolicyAuto {
		t.Fatalf("default profile = %#v", defaultItem)
	}
	defaultAllowed, _ := defaultItem["allowed_services"].([]any)
	if len(defaultAllowed) != 1 || defaultAllowed[0] != homeRec.Id {
		t.Fatalf("default allowed_services = %#v, want [%s]", defaultItem["allowed_services"], homeRec.Id)
	}

	create := func(body map[string]any) map[string]any {
		t.Helper()
		status, raw := env.do(t, http.MethodPost, "/api/collections/profiles/records", body)
		if status != http.StatusOK {
			t.Fatalf("create profile %v status = %d, body = %s", body, status, raw)
		}
		return decodeMap(t, raw)
	}

	autoProfile := create(map[string]any{"name": "自动"})
	if autoProfile["direct_policy"] != DirectPolicyAuto {
		t.Errorf("default direct_policy = %#v, want %q", autoProfile["direct_policy"], DirectPolicyAuto)
	}
	if allowed, _ := autoProfile["allowed_services"].([]any); len(allowed) != 0 {
		t.Errorf("new profile allowed_services = %#v, want empty", autoProfile["allowed_services"])
	}
	workProfile := create(map[string]any{"name": "仅中继", "direct_policy": DirectPolicyRelayOnly})
	workID, _ := workProfile["id"].(string)
	if workID == "" {
		t.Fatalf("work profile id missing: %#v", workProfile)
	}

	status, raw = env.do(t, http.MethodPost, "/api/collections/profiles/records", map[string]any{
		"name":             "bad-services",
		"allowed_services": []string{"missing-service"},
	})
	assertValidationField(t, status, raw, "allowed_services")

	status, raw = env.do(t, http.MethodPost, "/api/collections/profiles/records", map[string]any{
		"name":          "bad-policy",
		"direct_policy": "webrtc",
	})
	assertValidationField(t, status, raw, "direct_policy")

	status, raw = env.do(t, http.MethodPost, "/api/collections/profiles/records", map[string]any{
		"name": "仅中继",
	})
	assertValidationField(t, status, raw, "name")

	status, raw = env.do(t, http.MethodPatch, "/api/collections/profiles/records/"+workID, map[string]any{
		"is_default": true,
	})
	assertValidationField(t, status, raw, "is_default")

	status, raw = env.do(t, http.MethodPatch, "/api/collections/profiles/records/"+defaultID, map[string]any{
		"is_default": false,
	})
	assertValidationField(t, status, raw, "is_default")

	status, raw = env.do(t, http.MethodPatch, "/api/collections/profiles/records/"+workID, map[string]any{
		"name":             "仅 WS 中继",
		"direct_policy":    DirectPolicyDirectOnly,
		"allowed_services": []string{blogID, homeRec.Id},
	})
	if status != http.StatusOK {
		t.Fatalf("patch profile status = %d, body = %s", status, raw)
	}
	updated := decodeMap(t, raw)
	if updated["name"] != "仅 WS 中继" || updated["direct_policy"] != DirectPolicyDirectOnly {
		t.Errorf("updated profile = %#v", updated)
	}
	if allowed, _ := updated["allowed_services"].([]any); len(allowed) != 2 || allowed[0] != blogID || allowed[1] != homeRec.Id {
		t.Errorf("updated allowed_services = %#v", updated["allowed_services"])
	}
	profiles, err := env.st.ListProfiles()
	if err != nil {
		t.Fatalf("ListProfiles: %v", err)
	}
	var listedProfile *PolicyProfile
	for i := range profiles {
		if profiles[i].ID == workID {
			listedProfile = &profiles[i]
			break
		}
	}
	if listedProfile == nil || len(listedProfile.AllowedServices) != 2 || listedProfile.AllowedServices[0] != "blog" || listedProfile.AllowedServices[1] != homeServiceName {
		t.Errorf("ListProfiles allowed_services order = %+v, want [blog @]", listedProfile)
	}

	status, raw = env.do(t, http.MethodDelete, "/api/collections/services/records/"+blogID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete blog service status = %d, body = %s", status, raw)
	}
	workRec, err := env.app.FindRecordById(profilesCollection, workID)
	if err != nil {
		t.Fatal(err)
	}
	if got := workRec.GetStringSlice("allowed_services"); len(got) != 1 || got[0] != homeRec.Id {
		t.Errorf("allowed_services after service delete = %v, want [%s]", got, homeRec.Id)
	}
	status, raw = env.do(t, http.MethodPatch, "/api/collections/profiles/records/"+workID, map[string]any{
		"allowed_services": []string{homeRec.Id},
	})
	if status != http.StatusOK {
		t.Fatalf("restore work profile allowed_services status = %d, body = %s", status, raw)
	}

	status, raw = env.do(t, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":       "carol",
		"peer_public": strings.Repeat("ab", 32),
		"psk":         strings.Repeat("cd", 32),
		"profile":     workID,
	})
	if status != http.StatusOK {
		t.Fatalf("create carol status = %d, body = %s", status, raw)
	}
	carol := decodeMap(t, raw)
	carolID, _ := carol["id"].(string)

	status, raw = env.do(t, http.MethodDelete, "/api/collections/profiles/records/"+defaultID, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("delete default profile status = %d, want 400; body = %s", status, raw)
	}
	if !strings.Contains(string(raw), "默认 profile 不可删除") {
		t.Errorf("delete default profile body = %s", raw)
	}

	status, raw = env.do(t, http.MethodDelete, "/api/collections/profiles/records/"+workID, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("delete referenced profile status = %d, want 400; body = %s", status, raw)
	}
	if !strings.Contains(string(raw), "引用") {
		t.Errorf("delete referenced profile body = %s", raw)
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/friends/records/"+carolID, map[string]any{
		"profile": "",
	})
	if status != http.StatusOK {
		t.Fatalf("clear carol profile status = %d, body = %s", status, raw)
	}
	if cleared := decodeMap(t, raw); cleared["profile"] != "" {
		t.Errorf("cleared profile = %#v, want empty", cleared["profile"])
	}

	status, raw = env.do(t, http.MethodDelete, "/api/collections/profiles/records/"+workID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete unreferenced profile status = %d, body = %s", status, raw)
	}

	autoID, _ := autoProfile["id"].(string)
	status, raw = env.do(t, http.MethodDelete, "/api/collections/profiles/records/"+autoID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete auto profile status = %d, body = %s", status, raw)
	}
}

func TestServicesAPIAndHooks(t *testing.T) {
	env := newTestEnv(t)

	create := func(body map[string]any) map[string]any {
		t.Helper()
		status, raw := env.do(t, http.MethodPost, "/api/collections/services/records", body)
		if status != http.StatusOK {
			t.Fatalf("create service %v status = %d, body = %s", body, status, raw)
		}
		return decodeMap(t, raw)
	}

	blog := create(map[string]any{
		"name":        "blog",
		"title":       "博客",
		"description": "my blog",
		"upstream":    "127.0.0.1:8080",
	})
	if blog["enabled"] != true {
		t.Errorf("blog default enabled = %#v, want true", blog["enabled"])
	}
	api := create(map[string]any{
		"name":     "api",
		"upstream": "http://localhost:3000/",
		"enabled":  false,
	})
	if api["enabled"] != false {
		t.Errorf("api explicit enabled = %#v, want false", api["enabled"])
	}
	create(map[string]any{
		"name":     "unix-svc",
		"upstream": "unix//run/svc.sock",
	})

	status, raw := env.do(t, http.MethodPost, "/api/collections/services/records", map[string]any{
		"name":     "blog",
		"upstream": "127.0.0.1:8081",
	})
	assertValidationField(t, status, raw, "name")

	invalid := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"bad name", map[string]any{"name": "Blog!", "upstream": "127.0.0.1:8080"}, "name"},
		{"bad special name", map[string]any{"name": "@@", "upstream": "127.0.0.1:8080"}, "name"},
		{"empty upstream", map[string]any{"name": "bad-1", "upstream": ""}, "upstream"},
		{"missing port", map[string]any{"name": "bad-2", "upstream": "127.0.0.1"}, "upstream"},
		{"bad port", map[string]any{"name": "bad-3", "upstream": "127.0.0.1:70000"}, "upstream"},
		{"unsupported scheme", map[string]any{"name": "bad-4", "upstream": "ftp://127.0.0.1:21"}, "upstream"},
		{"http with path", map[string]any{"name": "bad-5", "upstream": "http://127.0.0.1:8080/foo"}, "upstream"},
		{"unix without path", map[string]any{"name": "bad-6", "upstream": "unix//"}, "upstream"},
	}
	for _, tc := range invalid {
		status, raw := env.do(t, http.MethodPost, "/api/collections/services/records", tc.body)
		t.Run(tc.name, func(t *testing.T) {
			assertValidationField(t, status, raw, tc.field)
		})
	}

	enabled, err := env.st.ListEnabledServices()
	if err != nil {
		t.Fatal(err)
	}
	if len(enabled) != 3 || enabled[0].Name != homeServiceName || enabled[1].Name != "blog" || enabled[2].Name != "unix-svc" {
		t.Fatalf("ListEnabledServices = %+v", enabled)
	}

	homeRec, err := env.app.FindFirstRecordByData(servicesCollection, "name", homeServiceName)
	if err != nil {
		t.Fatalf("preset @ service missing: %v", err)
	}
	status, raw = env.do(t, http.MethodPatch, "/api/collections/services/records/"+homeRec.Id, map[string]any{
		"title":    "主页",
		"upstream": "http://127.0.0.1:9000/",
	})
	if status != http.StatusOK {
		t.Fatalf("patch home service status = %d, body = %s", status, raw)
	}
	home := decodeMap(t, raw)
	if home["name"] != homeServiceName || home["enabled"] != true || home["upstream"] != "http://127.0.0.1:9000/" {
		t.Errorf("home service = %#v", home)
	}
	status, raw = env.do(t, http.MethodPost, "/api/collections/services/records", map[string]any{
		"name":     homeServiceName,
		"upstream": "127.0.0.1:9001",
	})
	assertValidationField(t, status, raw, "name")

	status, raw = env.do(t, http.MethodPatch, "/api/collections/services/records/"+homeRec.Id, map[string]any{
		"title":     "主页",
		"upstream":  "",
		"caddyfile": "",
	})
	if status != http.StatusOK {
		t.Fatalf("clear home service config status = %d, body = %s", status, raw)
	}

	apiID, _ := api["id"].(string)
	status, raw = env.do(t, http.MethodPatch, "/api/collections/services/records/"+apiID, map[string]any{
		"title":    "API",
		"upstream": "https://127.0.0.1:8443",
		"enabled":  true,
	})
	if status != http.StatusOK {
		t.Fatalf("patch api status = %d, body = %s", status, raw)
	}
	updated := decodeMap(t, raw)
	if updated["title"] != "API" || updated["upstream"] != "https://127.0.0.1:8443" || updated["enabled"] != true {
		t.Errorf("updated api = %#v", updated)
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/services/records/"+apiID, map[string]any{
		"upstream": "bad",
	})
	assertValidationField(t, status, raw, "upstream")

	status, raw = env.do(t, http.MethodPatch, "/api/collections/services/records/"+apiID, map[string]any{
		"do_action": "reload",
	})
	if status != http.StatusOK {
		t.Fatalf("patch service do_action status = %d, body = %s", status, raw)
	}
	if action, _ := decodeMap(t, raw)["do_action"].(string); action != "" {
		t.Errorf("response do_action = %q, want empty", action)
	}
	apiRec, err := env.app.FindRecordById(servicesCollection, apiID)
	if err != nil {
		t.Fatal(err)
	}
	if apiRec.GetString("do_action") != "" {
		t.Errorf("stored service do_action = %q, want empty", apiRec.GetString("do_action"))
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/services/records/"+apiID, map[string]any{
		"do_action": "reconnect",
	})
	assertValidationField(t, status, raw, "do_action")

	blogID, _ := blog["id"].(string)
	status, raw = env.do(t, http.MethodDelete, "/api/collections/services/records/"+blogID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete blog status = %d, body = %s", status, raw)
	}
}

func TestSettingsAPIAndValidation(t *testing.T) {
	env := newTestEnv(t)

	settingID := func(t *testing.T, key string) string {
		t.Helper()
		rec, err := env.app.FindFirstRecordByData(settingsCollection, "key", key)
		if err != nil {
			t.Fatalf("find setting %q: %v", key, err)
		}
		return rec.Id
	}

	status, raw := env.do(t, http.MethodGet, "/api/collections/settings/records", nil)
	if status != http.StatusOK {
		t.Fatalf("list settings status = %d, body = %s", status, raw)
	}
	if total, _ := decodeMap(t, raw)["totalItems"].(float64); total != float64(len(defaultSettingKeys)) {
		t.Errorf("settings totalItems = %v, want %d", total, len(defaultSettingKeys))
	}

	updates := []struct {
		key   string
		value any
	}{
		{settingKeyName, "alice"},
		{settingKeyProfile, map[string]string{"title": "Alice", "bio": "hi", "avatar": "https://example.com/a.png"}},
		{settingKeyStunURLs, []string{"stun:stun.example.com:3478"}},
		{settingKeyLocalListen, true},
	}
	for _, u := range updates {
		status, raw := env.do(t, http.MethodPatch, "/api/collections/settings/records/"+settingID(t, u.key), map[string]any{
			"value": u.value,
		})
		if status != http.StatusOK {
			t.Fatalf("patch %s status = %d, body = %s", u.key, status, raw)
		}
	}

	got, err := env.st.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "alice" {
		t.Errorf("unexpected settings: %+v", got)
	}
	if got.Profile.Title != "Alice" || got.Profile.Bio != "hi" || got.Profile.Avatar != "https://example.com/a.png" {
		t.Errorf("unexpected profile: %+v", got.Profile)
	}
	if len(got.StunURLs) != 1 || got.StunURLs[0] != "stun:stun.example.com:3478" {
		t.Errorf("stun_urls = %#v", got.StunURLs)
	}
	if !got.LocalListen {
		t.Errorf("local_listen = false, want true")
	}

	invalid := []struct {
		name  string
		key   string
		value any
	}{
		{"long name", settingKeyName, strings.Repeat("a", 101)},
		{"bad name type", settingKeyName, 123},
		{"bad profile", settingKeyProfile, map[string]any{"title": 123}},
		{"bad local listen", settingKeyLocalListen, "yes"},
	}
	for _, tc := range invalid {
		status, raw := env.do(t, http.MethodPatch, "/api/collections/settings/records/"+settingID(t, tc.key), map[string]any{
			"value": tc.value,
		})
		t.Run(tc.name, func(t *testing.T) {
			assertValidationField(t, status, raw, "value")
		})
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/settings/records/"+settingID(t, settingKeyName), map[string]any{
		"key": "renamed",
	})
	assertValidationField(t, status, raw, "key")

	status, raw = env.do(t, http.MethodPost, "/api/collections/settings/records", map[string]any{
		"key":   settingKeyName,
		"value": "dup",
	})
	assertValidationField(t, status, raw, "key")

	status, raw = env.do(t, http.MethodPost, "/api/collections/settings/records", map[string]any{
		"key":   "custom_setting",
		"value": map[string]any{"any": []int{1, 2}},
	})
	if status != http.StatusOK {
		t.Fatalf("create unknown setting status = %d, body = %s", status, raw)
	}
	if created := decodeMap(t, raw); created["key"] != "custom_setting" {
		t.Errorf("unknown setting = %#v", created)
	}
	status, raw = env.do(t, http.MethodPatch, "/api/collections/settings/records/"+settingID(t, "custom_setting"), map[string]any{
		"value": "anything",
	})
	if status != http.StatusOK {
		t.Fatalf("patch unknown setting status = %d, body = %s", status, raw)
	}
}

func TestLinkersAPIAndValidation(t *testing.T) {
	env := newTestEnv(t)

	create := func(body map[string]any) map[string]any {
		t.Helper()
		status, raw := env.do(t, http.MethodPost, "/api/collections/linkers/records", body)
		if status != http.StatusOK {
			t.Fatalf("create linker %v status = %d, body = %s", body, status, raw)
		}
		return decodeMap(t, raw)
	}

	second := create(map[string]any{
		"name":   "backup",
		"linker": "wss://linker-b.example.com/api/salt/link/ep2/tok",
		"whip":   "https://linker-b.example.com/api/salt/whip/ep2/tok",
	})
	if second["disabled"] != false || second["status"] != "" {
		t.Errorf("default linker fields = %#v", second)
	}
	first := create(map[string]any{
		"name":   "primary",
		"linker": "wss://linker-a.example.com/api/salt/link/ep1/tok",
	})
	create(map[string]any{
		"linker": "ws://127.0.0.1:8080/api/salt/link/ep3/tok",
	})
	create(map[string]any{
		"name":   "ssh",
		"linker": "ssh://tunnel:secret@sshd.example.com:22/8080/127.0.0.1",
	})
	create(map[string]any{
		"name":   "plain",
		"linker": "http://linker-p.example.com/api/salt/link/ep4/tok",
	})
	create(map[string]any{
		"name":   "tls",
		"linker": "https://linker-t.example.com/api/salt/link/ep5/tok",
	})

	for _, invalid := range []struct {
		name string
		body map[string]any
	}{
		{"empty linker", map[string]any{"linker": ""}},
		{"ftp scheme", map[string]any{"linker": "ftp://linker.example.com/api/salt/link/ep/tok"}},
		{"missing host", map[string]any{"linker": "wss:///api/salt/link/ep/tok"}},
		{"ssh missing user", map[string]any{"linker": "ssh://:secret@sshd.example.com:22/80"}},
		{"ssh missing password", map[string]any{"linker": "ssh://tunnel@sshd.example.com:22/80"}},
		{"ssh missing host", map[string]any{"linker": "ssh://tunnel:secret@/80"}},
		{"ssh invalid port", map[string]any{"linker": "ssh://tunnel:secret@sshd.example.com:99999/80"}},
		{"ssh invalid remote port", map[string]any{"linker": "ssh://tunnel:secret@sshd.example.com:22/http"}},
		{"ssh too many path segments", map[string]any{"linker": "ssh://tunnel:secret@sshd.example.com:22/80/127.0.0.1/extra"}},
	} {
		status, raw := env.do(t, http.MethodPost, "/api/collections/linkers/records", invalid.body)
		t.Run(invalid.name, func(t *testing.T) {
			assertValidationField(t, status, raw, "linker")
		})
	}
	status, raw := env.do(t, http.MethodPost, "/api/collections/linkers/records", map[string]any{
		"linker": "wss://linker-a.example.com/api/salt/link/ep1/tok",
		"whip":   "not a url",
	})
	assertValidationField(t, status, raw, "whip")

	linkers, err := env.st.ListLinkers()
	if err != nil {
		t.Fatal(err)
	}
	if len(linkers) != 6 || linkers[0].Linker != "http://linker-p.example.com/api/salt/link/ep4/tok" ||
		linkers[1].Linker != "https://linker-t.example.com/api/salt/link/ep5/tok" ||
		linkers[2].Linker != "ssh://tunnel:secret@sshd.example.com:22/8080/127.0.0.1" ||
		linkers[3].Linker != "ws://127.0.0.1:8080/api/salt/link/ep3/tok" ||
		linkers[4].Linker != "wss://linker-a.example.com/api/salt/link/ep1/tok" ||
		linkers[5].Linker != "wss://linker-b.example.com/api/salt/link/ep2/tok" {
		t.Fatalf("ListLinkers = %#v", linkers)
	}
	if linkers[0].Name != "plain" || linkers[1].Name != "tls" {
		t.Errorf("http(s) linker fields = %#v / %#v", linkers[0], linkers[1])
	}
	if linkers[2].Name != "ssh" {
		t.Errorf("ssh linker fields = %#v", linkers[2])
	}
	if linkers[5].Name != "backup" || linkers[5].Whip != "https://linker-b.example.com/api/salt/whip/ep2/tok" {
		t.Errorf("linker fields = %#v", linkers[5])
	}

	firstID, _ := first["id"].(string)
	status, raw = env.do(t, http.MethodPatch, "/api/collections/linkers/records/"+firstID, map[string]any{
		"name":     "primary2",
		"linker":   "wss://linker-c.example.com/api/salt/link/ep1/tok",
		"whip":     "wss://linker-c.example.com/api/salt/whip/ep1/tok",
		"disabled": true,
		"status":   "stopped",
	})
	if status != http.StatusOK {
		t.Fatalf("patch linker status = %d, body = %s", status, raw)
	}
	updated := decodeMap(t, raw)
	if updated["name"] != "primary2" || updated["disabled"] != true || updated["status"] != "stopped" ||
		updated["linker"] != "wss://linker-c.example.com/api/salt/link/ep1/tok" {
		t.Errorf("updated linker = %#v", updated)
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/linkers/records/"+firstID, map[string]any{
		"do_action": "reconnect",
	})
	if status != http.StatusOK {
		t.Fatalf("patch linker do_action status = %d, body = %s", status, raw)
	}
	if action, _ := decodeMap(t, raw)["do_action"].(string); action != "" {
		t.Errorf("response do_action = %q, want empty", action)
	}
	firstRec, err := env.app.FindRecordById(linkersCollection, firstID)
	if err != nil {
		t.Fatal(err)
	}
	if firstRec.GetString("do_action") != "" {
		t.Errorf("stored linker do_action = %q, want empty", firstRec.GetString("do_action"))
	}
	status, raw = env.do(t, http.MethodPatch, "/api/collections/linkers/records/"+firstID, map[string]any{
		"do_action": "reload",
	})
	assertValidationField(t, status, raw, "do_action")

	secondID, _ := second["id"].(string)
	status, raw = env.do(t, http.MethodDelete, "/api/collections/linkers/records/"+secondID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete linker status = %d, body = %s", status, raw)
	}
	remaining, err := env.st.ListLinkers()
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 5 {
		t.Fatalf("remaining linkers = %#v", remaining)
	}
}

func TestServicesCaddyfileField(t *testing.T) {
	env := newTestEnv(t)

	col, err := env.app.FindCollectionByNameOrId(servicesCollection)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := col.Fields.GetByName("caddyfile").(*core.TextField); !ok {
		t.Fatalf("services.caddyfile field missing or wrong type")
	}
	upstream, ok := col.Fields.GetByName("upstream").(*core.TextField)
	if !ok || upstream.Required {
		t.Fatalf("services.upstream should be optional, got %#v", upstream)
	}

	status, raw := env.do(t, http.MethodPost, "/api/collections/services/records", map[string]any{
		"name":      "static",
		"caddyfile": "file_server /srv/static",
	})
	if status != http.StatusOK {
		t.Fatalf("create caddyfile-only service status = %d, body = %s", status, raw)
	}
	created := decodeMap(t, raw)
	if created["caddyfile"] != "file_server /srv/static" || created["upstream"] != "" {
		t.Fatalf("created service = %#v", created)
	}
	id, _ := created["id"].(string)

	enabled, err := env.st.ListEnabledServices()
	if err != nil {
		t.Fatal(err)
	}
	if len(enabled) != 2 || enabled[0].Name != homeServiceName ||
		enabled[1].Name != "static" || enabled[1].Caddyfile != "file_server /srv/static" || enabled[1].Upstream != "" {
		t.Fatalf("ListEnabledServices = %+v", enabled)
	}

	status, raw = env.do(t, http.MethodPost, "/api/collections/services/records", map[string]any{
		"name": "nothing",
	})
	assertValidationField(t, status, raw, "upstream")

	status, raw = env.do(t, http.MethodPatch, "/api/collections/services/records/"+id, map[string]any{
		"caddyfile": "respond \"ok\"",
		"upstream":  "",
	})
	if status != http.StatusOK {
		t.Fatalf("patch caddyfile status = %d, body = %s", status, raw)
	}
	if decodeMap(t, raw)["caddyfile"] != "respond \"ok\"" {
		t.Fatalf("patched caddyfile = %s", raw)
	}

	status, raw = env.do(t, http.MethodPatch, "/api/collections/services/records/"+id, map[string]any{
		"caddyfile": "respond \"ok\"\u0000",
	})
	assertValidationField(t, status, raw, "caddyfile")
}

func TestFriendCreateUsesProvidedIdentityKeyPair(t *testing.T) {
	env := newTestEnv(t)
	priv, pub, err := GenerateIdentityKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	status, raw := env.do(t, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":            "bob",
		"peer_public":      strings.Repeat("ab", 32),
		"psk":              strings.Repeat("cd", 32),
		"identity_private": priv,
		"identity_public":  pub,
	})
	if status != http.StatusOK {
		t.Fatalf("create bob status = %d, body = %s", status, raw)
	}
	rec, err := env.app.FindFirstRecordByData(friendsCollection, "alias", "bob")
	if err != nil {
		t.Fatal(err)
	}
	if rec.GetString("identity_private") != priv || rec.GetString("identity_public") != pub {
		t.Errorf("stored identity = (%q, %q), want (%q, %q)", rec.GetString("identity_private"), rec.GetString("identity_public"), priv, pub)
	}

	_, otherPub, err := GenerateIdentityKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	status, raw = env.do(t, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":            "carol",
		"peer_public":      strings.Repeat("ab", 32),
		"psk":              strings.Repeat("cd", 32),
		"identity_private": priv,
		"identity_public":  otherPub,
	})
	assertValidationField(t, status, raw, "identity_private")
}
