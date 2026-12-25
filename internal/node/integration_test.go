package node

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"remoon.net/we/internal/store"
)

func defaultProfileID(t *testing.T, app core.App) string {
	t.Helper()
	records, err := app.FindAllRecords(store.CollectionProfiles)
	if err != nil {
		t.Fatalf("find profiles: %v", err)
	}
	for _, rec := range records {
		if rec.GetBool("is_default") {
			return rec.Id
		}
	}
	t.Fatal("default profile not found")
	return ""
}

func allowProfileServices(t *testing.T, app core.App, profileID string, serviceNames ...string) {
	t.Helper()
	ids := make([]string, 0, len(serviceNames))
	for _, name := range serviceNames {
		rec, err := app.FindFirstRecordByData(store.CollectionServices, "name", name)
		if err != nil {
			t.Fatalf("find service %q: %v", name, err)
		}
		ids = append(ids, rec.Id)
	}
	rec, err := app.FindRecordById(store.CollectionProfiles, profileID)
	if err != nil {
		t.Fatalf("find profile %q: %v", profileID, err)
	}
	rec.Set("allowed_services", ids)
	if err := app.Save(rec); err != nil {
		t.Fatalf("save profile %q allowed_services: %v", profileID, err)
	}
}

func newStoreTestEnv(t *testing.T) (*pocketbase.PocketBase, *store.Store, http.Handler, string) {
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

	st := store.New(app)
	if err := st.EnsureDefaults(); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	col, err := app.FindCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		t.Fatalf("find superusers: %v", err)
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

	router, err := apis.NewRouter(app)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	mux, err := router.BuildMux()
	if err != nil {
		t.Fatalf("BuildMux: %v", err)
	}
	return app, st, mux, token
}

func newIntegrationEnv(t *testing.T) (*pocketbase.PocketBase, *fakeNode, *Coordinator, http.Handler, string) {
	t.Helper()
	app, st, mux, token := newStoreTestEnv(t)
	fn := &fakeNode{}
	coord := New(fn, st)
	st.OnEvent(coord.HandleEvent)
	if err := coord.Sync(); err != nil {
		t.Fatalf("initial Sync: %v", err)
	}
	return app, fn, coord, mux, token
}

func doAPI(t *testing.T, mux http.Handler, token, method, path string, body any) (int, []byte) {
	t.Helper()
	var reader io.Reader = bytes.NewReader(nil)
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Authorization", token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func TestCoordinatorStoreIntegration(t *testing.T) {
	app, fn, _, mux, token := newIntegrationEnv(t)

	peerPubHex := strings.Repeat("ab", 32)
	pskHex := strings.Repeat("cd", 32)
	fn.reset()
	status, raw := doAPI(t, mux, token, http.MethodPost, "/api/collections/friends/records", map[string]any{
		"alias":       "alice",
		"peer_public": peerPubHex,
		"psk":         pskHex,
		"whip_urls":   []string{"wss://whip/alice"},
	})
	if status != http.StatusOK {
		t.Fatalf("create friend status = %d, body = %s", status, raw)
	}
	var friendRec map[string]any
	if err := json.Unmarshal(raw, &friendRec); err != nil {
		t.Fatal(err)
	}
	friendID, _ := friendRec["id"].(string)
	if friendID == "" {
		t.Fatalf("friend response missing id: %s", raw)
	}
	adds, _, _, _, _ := fn.snapshot()
	if len(adds) != 1 || adds[0].Name != "alice" {
		t.Fatalf("created friend adds = %+v", adds)
	}
	peerPub, _ := hex.DecodeString(peerPubHex)
	psk, _ := hex.DecodeString(pskHex)
	if !reflect.DeepEqual(adds[0].Dial.PeerPublic, peerPub) || !reflect.DeepEqual(adds[0].Dial.PSK, psk) {
		t.Errorf("friend dial keys = %+v", adds[0].Dial)
	}
	if len(adds[0].Dial.Identity.Private) != 32 || len(adds[0].Dial.Identity.Public) != 32 {
		t.Errorf("friend identity lengths = %d/%d", len(adds[0].Dial.Identity.Private), len(adds[0].Dial.Identity.Public))
	}
	if !reflect.DeepEqual(adds[0].WhipURLs, []string{"wss://whip/alice"}) {
		t.Errorf("friend whip urls = %v", adds[0].WhipURLs)
	}

	stunRec, err := app.FindFirstRecordByData("settings", "key", "stun_urls")
	if err != nil {
		t.Fatalf("find stun_urls setting: %v", err)
	}
	fn.reset()
	status, raw = doAPI(t, mux, token, http.MethodPatch, "/api/collections/settings/records/"+stunRec.Id, map[string]any{
		"value": []string{"stun:stun.example:3478"},
	})
	if status != http.StatusOK {
		t.Fatalf("patch stun_urls status = %d, body = %s", status, raw)
	}
	adds, updates, _, devices, _ := fn.snapshot()
	if len(devices) != 0 || len(adds) != 0 || len(updates) != 0 {
		t.Fatalf("stun patch made peer/device changes: adds=%+v updates=%+v devices=%+v", adds, updates, devices)
	}
	profiles, _, profileSetCnt := fn.profilesSnapshot()
	if profileSetCnt != 1 {
		t.Fatalf("profile sets after stun patch = %d", profileSetCnt)
	}
	for id, profile := range profiles {
		if !reflect.DeepEqual(profile.Direct.STUN, []string{"stun:stun.example:3478"}) {
			t.Fatalf("profile %q stun after patch = %+v", id, profile.Direct.STUN)
		}
	}

	fn.reset()
	status, raw = doAPI(t, mux, token, http.MethodPost, "/api/collections/linkers/records", map[string]any{
		"linker": "ws://link/1",
	})
	if status != http.StatusOK {
		t.Fatalf("create linker status = %d, body = %s", status, raw)
	}
	var linkerRec map[string]any
	if err := json.Unmarshal(raw, &linkerRec); err != nil {
		t.Fatal(err)
	}
	linkerID, _ := linkerRec["id"].(string)
	_, _, _, _, linkSets := fn.snapshot()
	if len(linkSets) != 1 || !reflect.DeepEqual(linkSets[0], []string{"ws://link/1"}) {
		t.Fatalf("link url sets after create = %v", linkSets)
	}
	storedLinker, err := app.FindRecordById("linkers", linkerID)
	if err != nil {
		t.Fatal(err)
	}
	if storedLinker.GetString("status") != LinkerStatusConnecting {
		t.Errorf("stored linker status = %q, want %q", storedLinker.GetString("status"), LinkerStatusConnecting)
	}

	fn.reset()
	status, raw = doAPI(t, mux, token, http.MethodPatch, "/api/collections/linkers/records/"+linkerID, map[string]any{
		"do_action": "disconnect",
	})
	if status != http.StatusOK {
		t.Fatalf("disconnect linker status = %d, body = %s", status, raw)
	}
	var patched map[string]any
	if err := json.Unmarshal(raw, &patched); err != nil {
		t.Fatal(err)
	}
	if action, _ := patched["do_action"].(string); action != "" {
		t.Errorf("response do_action = %q, want empty", action)
	}
	_, _, _, _, linkSets = fn.snapshot()
	if len(linkSets) != 1 || len(linkSets[0]) != 0 {
		t.Fatalf("link url sets after disconnect = %v", linkSets)
	}
	storedLinker, err = app.FindRecordById("linkers", linkerID)
	if err != nil {
		t.Fatal(err)
	}
	if storedLinker.GetString("do_action") != "" || storedLinker.GetString("status") != LinkerStatusStopped {
		t.Errorf("stored linker after disconnect: do_action=%q status=%q", storedLinker.GetString("do_action"), storedLinker.GetString("status"))
	}

	fn.reset()
	status, raw = doAPI(t, mux, token, http.MethodPatch, "/api/collections/linkers/records/"+linkerID, map[string]any{
		"do_action": "reconnect",
	})
	if status != http.StatusOK {
		t.Fatalf("reconnect linker status = %d, body = %s", status, raw)
	}
	_, _, _, _, linkSets = fn.snapshot()
	if len(linkSets) != 1 || !reflect.DeepEqual(linkSets[0], []string{"ws://link/1"}) {
		t.Fatalf("link url sets after reconnect = %v", linkSets)
	}
	storedLinker, err = app.FindRecordById("linkers", linkerID)
	if err != nil {
		t.Fatal(err)
	}
	if storedLinker.GetString("status") != LinkerStatusConnecting {
		t.Errorf("stored linker status after reconnect = %q", storedLinker.GetString("status"))
	}

	fn.reset()
	status, raw = doAPI(t, mux, token, http.MethodPatch, "/api/collections/friends/records/"+friendID, map[string]any{
		"do_action": "disconnect",
	})
	if status != http.StatusOK {
		t.Fatalf("disconnect friend status = %d, body = %s", status, raw)
	}
	_, _, removed, _, _ := fn.snapshot()
	if !reflect.DeepEqual(removed, []string{"alice"}) {
		t.Fatalf("removed peers after disconnect = %v", removed)
	}
	storedFriend, err := app.FindRecordById("friends", friendID)
	if err != nil {
		t.Fatal(err)
	}
	if storedFriend.GetString("do_action") != "" {
		t.Errorf("stored friend do_action = %q, want empty", storedFriend.GetString("do_action"))
	}
	if storedFriend.GetBool("enabled") {
		t.Error("stored friend enabled after disconnect = true, want false")
	}

	fn.reset()
	status, raw = doAPI(t, mux, token, http.MethodDelete, "/api/collections/linkers/records/"+linkerID, nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete linker status = %d, body = %s", status, raw)
	}
	_, _, _, _, linkSets = fn.snapshot()
	if len(linkSets) != 1 || len(linkSets[0]) != 0 {
		t.Fatalf("link url sets after delete = %v", linkSets)
	}
}
