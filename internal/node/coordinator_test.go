package node

import (
	"encoding/hex"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"

	"remoon.net/we-local/relay"
	"remoon.net/we-local/sdk"

	"remoon.net/we/internal/store"
)

type fakeNode struct {
	mu             sync.Mutex
	addPeers       []sdk.PeerConfig
	updatePeers    []sdk.PeerConfig
	removedPeers   []string
	profiles       map[string]sdk.Profile
	defaultProfile string
	profileSetCnt  int
	deviceOptions  []sdk.DeviceOptions
	linkURLSets    [][]string
	serviceSets    []map[string]http.Handler
	linkStatuses   map[string]sdk.LinkStatus
}

func (n *fakeNode) SetProfiles(profiles map[string]sdk.Profile, defaultProfile string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	copied := make(map[string]sdk.Profile, len(profiles))
	for name, profile := range profiles {
		copied[name] = profile
	}
	n.profiles = copied
	n.defaultProfile = defaultProfile
	n.profileSetCnt++
	return nil
}

func (n *fakeNode) profilesSnapshot() (map[string]sdk.Profile, string, int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	copied := make(map[string]sdk.Profile, len(n.profiles))
	for name, profile := range n.profiles {
		copied[name] = profile
	}
	return copied, n.defaultProfile, n.profileSetCnt
}

func (n *fakeNode) AddPeer(p sdk.PeerConfig) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.addPeers = append(n.addPeers, p)
	return nil
}

func (n *fakeNode) UpdatePeer(p sdk.PeerConfig) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.updatePeers = append(n.updatePeers, p)
	return nil
}

func (n *fakeNode) RemovePeer(name string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.removedPeers = append(n.removedPeers, name)
	return nil
}

func (n *fakeNode) SetDeviceOptions(opts sdk.DeviceOptions) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.deviceOptions = append(n.deviceOptions, opts)
	return nil
}

func (n *fakeNode) SetLinkURLs(urls []string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.linkURLSets = append(n.linkURLSets, append([]string(nil), urls...))
	return nil
}

func (n *fakeNode) SetServices(services map[string]http.Handler) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	copied := make(map[string]http.Handler, len(services))
	for k, v := range services {
		copied[k] = v
	}
	n.serviceSets = append(n.serviceSets, copied)
	return nil
}

func (n *fakeNode) LinkStatuses() map[string]sdk.LinkStatus {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make(map[string]sdk.LinkStatus, len(n.linkStatuses))
	for linkURL, st := range n.linkStatuses {
		out[linkURL] = st
	}
	return out
}

func (n *fakeNode) setLinkStatuses(statuses map[string]sdk.LinkStatus) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.linkStatuses = statuses
}

func (n *fakeNode) serviceSnapshot() []map[string]http.Handler {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := make([]map[string]http.Handler, len(n.serviceSets))
	copy(out, n.serviceSets)
	return out
}

func (n *fakeNode) reset() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.addPeers = nil
	n.updatePeers = nil
	n.removedPeers = nil
	n.profileSetCnt = 0
	n.deviceOptions = nil
	n.linkURLSets = nil
	n.serviceSets = nil
}

func (n *fakeNode) snapshot() (adds []sdk.PeerConfig, updates []sdk.PeerConfig, removed []string, devices []sdk.DeviceOptions, linkSets [][]string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]sdk.PeerConfig(nil), n.addPeers...),
		append([]sdk.PeerConfig(nil), n.updatePeers...),
		append([]string(nil), n.removedPeers...),
		append([]sdk.DeviceOptions(nil), n.deviceOptions...),
		append([][]string(nil), n.linkURLSets...)
}

type fakeStore struct {
	settings      store.Settings
	friends       []store.Friend
	linkers       []store.Linker
	services      []store.Service
	profiles      []store.PolicyProfile
	statusUpdates map[string]string
}

func (s *fakeStore) GetSettings() (store.Settings, error) {
	return s.settings, nil
}

func (s *fakeStore) ListFriends() ([]store.Friend, error) {
	return append([]store.Friend(nil), s.friends...), nil
}

func (s *fakeStore) ListLinkers() ([]store.Linker, error) {
	return append([]store.Linker(nil), s.linkers...), nil
}

func (s *fakeStore) ListProfiles() ([]store.PolicyProfile, error) {
	return append([]store.PolicyProfile(nil), s.profiles...), nil
}

func (s *fakeStore) ListEnabledServices() ([]store.Service, error) {
	out := make([]store.Service, 0, len(s.services))
	for _, svc := range s.services {
		if svc.Enabled {
			out = append(out, svc)
		}
	}
	return out, nil
}

func (s *fakeStore) SetLinkerStatus(id, status string) error {
	if s.statusUpdates == nil {
		s.statusUpdates = make(map[string]string)
	}
	s.statusUpdates[id] = status
	return nil
}

func testFriend(id, alias string) store.Friend {
	return store.Friend{
		ID:              id,
		Alias:           alias,
		IdentityPrivate: strings.Repeat("11", 32),
		IdentityPublic:  strings.Repeat("22", 32),
		PeerPublic:      strings.Repeat("33", 32),
		PSK:             strings.Repeat("44", 32),
		WhipURLs:        []string{"wss://whip/" + alias},
		OnDemand:        true,
		Enabled:         true,
	}
}

func TestCoordinatorSyncMappingAndDiff(t *testing.T) {
	fs := &fakeStore{
		settings: store.Settings{StunURLs: []string{"stun:a:3478"}},
		profiles: []store.PolicyProfile{
			{ID: "p-default", Name: "默认", DirectPolicy: store.DirectPolicyAuto, AllowedServices: []string{"@"}, IsDefault: true},
		},
		friends: []store.Friend{
			testFriend("f-alice", "alice"),
			func() store.Friend {
				f := testFriend("f-bob", "bob")
				f.Enabled = false
				return f
			}(),
			func() store.Friend {
				f := testFriend("f-carol", "carol")
				f.PSK = ""
				f.PairingCode = "123456"
				f.WhipURLs = nil
				return f
			}(),
		},
		linkers: []store.Linker{
			{ID: "l-1", Linker: "ws://link/1"},
			{ID: "l-2", Linker: "ws://link/2", Disabled: true},
		},
	}
	fn := &fakeNode{}
	c := New(fn, fs)

	if err := c.Sync(); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	adds, updates, removed, devices, linkSets := fn.snapshot()
	if len(devices) != 1 {
		t.Fatalf("device options = %+v", devices)
	}
	if devices[0].Session.IdleTimeout != sessionIdleTimeout {
		t.Fatalf("device idle timeout = %v, want %v", devices[0].Session.IdleTimeout, sessionIdleTimeout)
	}
	profiles, defaultProfile, profileSetCnt := fn.profilesSnapshot()
	if defaultProfile != "p-default" || profileSetCnt != 1 {
		t.Fatalf("profiles = %+v default = %q sets = %d", profiles, defaultProfile, profileSetCnt)
	}
	profile := profiles["p-default"]
	if !reflect.DeepEqual(profile.Direct.STUN, []string{"stun:a:3478"}) ||
		profile.Direct.Policy != relay.PolicyAuto {
		t.Fatalf("default profile = %+v", profile)
	}
	if len(adds) != 2 || adds[0].Name != "alice" || adds[1].Name != "carol" {
		t.Fatalf("added peers = %+v", adds)
	}
	if len(removed) != 0 {
		t.Fatalf("removed peers = %v", removed)
	}
	alice := adds[0]
	priv, _ := hex.DecodeString(strings.Repeat("11", 32))
	pub, _ := hex.DecodeString(strings.Repeat("22", 32))
	peerPub, _ := hex.DecodeString(strings.Repeat("33", 32))
	psk, _ := hex.DecodeString(strings.Repeat("44", 32))
	if !reflect.DeepEqual(alice.Dial.Identity.Private, priv) ||
		!reflect.DeepEqual(alice.Dial.Identity.Public, pub) ||
		!reflect.DeepEqual(alice.Dial.PeerPublic, peerPub) ||
		!reflect.DeepEqual(alice.Dial.PSK, psk) ||
		alice.Dial.Session.IdleTimeout != sessionIdleTimeout ||
		!alice.OnDemand {
		t.Errorf("alice dial keys mismatch: %+v", alice.Dial)
	}
	if !reflect.DeepEqual(alice.WhipURLs, []string{"wss://whip/alice"}) || !alice.Offerer {
		t.Errorf("alice config = %+v", alice)
	}
	if alice.Profile != "" {
		t.Errorf("alice profile = %q, want default", alice.Profile)
	}
	carol := adds[1]
	if len(carol.Dial.PSK) != 0 || carol.Dial.PairingCode != "123456" {
		t.Errorf("carol dial = %+v", carol.Dial)
	}
	if len(linkSets) != 1 || !reflect.DeepEqual(linkSets[0], []string{"ws://link/1"}) {
		t.Fatalf("link url sets = %v", linkSets)
	}
	if fs.statusUpdates["l-1"] != LinkerStatusConnecting || fs.statusUpdates["l-2"] != LinkerStatusDisabled {
		t.Fatalf("status updates = %+v", fs.statusUpdates)
	}

	// Idempotent sync should not touch the node again.
	fn.reset()
	if err := c.Sync(); err != nil {
		t.Fatalf("second Sync: %v", err)
	}
	adds, updates, removed, devices, linkSets = fn.snapshot()
	if len(adds) != 0 || len(updates) != 0 || len(removed) != 0 || len(devices) != 0 || len(linkSets) != 0 || len(fn.serviceSnapshot()) != 0 {
		t.Fatalf("second sync made changes: adds=%v updates=%v removed=%v devices=%v links=%v services=%v", adds, updates, removed, devices, linkSets, fn.serviceSnapshot())
	}
	if _, _, profileSetCnt = fn.profilesSnapshot(); profileSetCnt != 0 {
		t.Fatalf("second sync changed profiles (%d sets)", profileSetCnt)
	}

	// STUN change updates profiles; peers pick it up without rebuilds.
	fs.settings.StunURLs = []string{"stun:b:3478"}
	fn.reset()
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync after stun change: %v", err)
	}
	adds, updates, _, devices, _ = fn.snapshot()
	if len(devices) != 0 || len(adds) != 0 || len(updates) != 0 {
		t.Fatalf("stun change made peer/device changes: adds=%v updates=%v devices=%v", adds, updates, devices)
	}
	profiles, _, profileSetCnt = fn.profilesSnapshot()
	if profileSetCnt != 1 || !reflect.DeepEqual(profiles["p-default"].Direct.STUN, []string{"stun:b:3478"}) {
		t.Fatalf("updated profiles = %+v (sets=%d)", profiles, profileSetCnt)
	}

	// Disabling a friend removes the peer; disabling l-1 and enabling l-2 swaps link URLs.
	fs.friends[0].Enabled = false
	fs.friends[1].Enabled = true
	fs.linkers[0].Disabled = true
	fs.linkers[1].Disabled = false
	fn.reset()
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync after disable: %v", err)
	}
	adds, updates, removed, _, linkSets = fn.snapshot()
	if !reflect.DeepEqual(removed, []string{"alice"}) {
		t.Fatalf("removed peers = %v", removed)
	}
	if len(updates) != 0 || len(adds) != 1 || adds[0].Name != "bob" {
		t.Fatalf("adds=%v updates=%v", adds, updates)
	}
	if len(linkSets) != 1 || !reflect.DeepEqual(linkSets[0], []string{"ws://link/2"}) {
		t.Fatalf("link url sets = %v", linkSets)
	}
	if fs.statusUpdates["l-1"] != LinkerStatusDisabled || fs.statusUpdates["l-2"] != LinkerStatusConnecting {
		t.Fatalf("status updates = %+v", fs.statusUpdates)
	}
}

func TestCoordinatorTracksLinkerConnectionStatus(t *testing.T) {
	linkURL := "ws://link/1"
	fs := &fakeStore{
		linkers: []store.Linker{{ID: "l-1", Linker: linkURL}},
	}
	fn := &fakeNode{}
	c := New(fn, fs)
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if fs.statusUpdates["l-1"] != LinkerStatusConnecting {
		t.Fatalf("initial status = %q", fs.statusUpdates["l-1"])
	}

	fn.setLinkStatuses(map[string]sdk.LinkStatus{linkURL: {Connected: true}})
	if err := c.RefreshLinkerStatus(); err != nil {
		t.Fatalf("RefreshLinkerStatus: %v", err)
	}
	if fs.statusUpdates["l-1"] != LinkerStatusConnected {
		t.Fatalf("status after connect = %q", fs.statusUpdates["l-1"])
	}

	fn.setLinkStatuses(map[string]sdk.LinkStatus{linkURL: {Err: errors.New("dial failed")}})
	if err := c.RefreshLinkerStatus(); err != nil {
		t.Fatalf("RefreshLinkerStatus after error: %v", err)
	}
	if fs.statusUpdates["l-1"] != LinkerStatusError {
		t.Fatalf("status after error = %q", fs.statusUpdates["l-1"])
	}

	// Disabling the linker clears runtime state; re-enabling starts connecting.
	fn.setLinkStatuses(nil)
	fs.linkers[0].Disabled = true
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync after disable: %v", err)
	}
	if fs.statusUpdates["l-1"] != LinkerStatusDisabled {
		t.Fatalf("status after disable = %q", fs.statusUpdates["l-1"])
	}
	fs.linkers[0].Disabled = false
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync after enable: %v", err)
	}
	if fs.statusUpdates["l-1"] != LinkerStatusConnecting {
		t.Fatalf("status after enable = %q", fs.statusUpdates["l-1"])
	}
}

func TestCoordinatorActions(t *testing.T) {
	friend := testFriend("f-alice", "alice")
	fs := &fakeStore{
		friends: []store.Friend{friend},
		linkers: []store.Linker{{ID: "l-1", Linker: "ws://link/1"}},
	}
	fn := &fakeNode{}
	c := New(fn, fs)
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync: %v", err)
	}

	fn.reset()
	fs.friends[0].Enabled = false
	if err := c.HandleEvent(store.Event{Collection: store.CollectionFriends, RecordID: "f-alice", Action: store.ActionDisconnect}); err != nil {
		t.Fatalf("disconnect friend: %v", err)
	}
	_, _, removed, _, _ := fn.snapshot()
	if !reflect.DeepEqual(removed, []string{"alice"}) {
		t.Fatalf("disconnect removed peers = %v", removed)
	}

	fn.reset()
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync while disconnected: %v", err)
	}
	adds, _, removed, _, _ := fn.snapshot()
	if len(adds) != 0 || len(removed) != 0 {
		t.Fatalf("disconnected friend reconnected unexpectedly: adds=%v removed=%v", adds, removed)
	}

	fn.reset()
	if err := c.HandleEvent(store.Event{Collection: store.CollectionFriends, RecordID: "f-alice", Action: store.ActionReconnect}); err != nil {
		t.Fatalf("reconnect disabled friend: %v", err)
	}
	adds, _, removed, _, _ = fn.snapshot()
	if len(adds) != 0 || len(removed) != 0 {
		t.Fatalf("reconnect should not revive disabled friend: adds=%v removed=%v", adds, removed)
	}

	fn.reset()
	fs.friends[0].Enabled = true
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync after enable: %v", err)
	}
	adds, _, _, _, _ = fn.snapshot()
	if len(adds) != 1 || adds[0].Name != "alice" {
		t.Fatalf("enabled friend adds = %v", adds)
	}

	// Reconnect on an active friend rebuilds it (remove then add).
	fn.reset()
	if err := c.HandleEvent(store.Event{Collection: store.CollectionFriends, RecordID: "f-alice", Action: store.ActionReconnect}); err != nil {
		t.Fatalf("force reconnect friend: %v", err)
	}
	adds, _, removed, _, _ = fn.snapshot()
	if !reflect.DeepEqual(removed, []string{"alice"}) || len(adds) != 1 || adds[0].Name != "alice" {
		t.Fatalf("force reconnect removed=%v adds=%v", removed, adds)
	}

	fn.reset()
	if err := c.HandleEvent(store.Event{Collection: store.CollectionLinkers, RecordID: "l-1", Action: store.ActionDisconnect}); err != nil {
		t.Fatalf("disconnect linker: %v", err)
	}
	_, _, _, _, linkSets := fn.snapshot()
	if len(linkSets) != 1 || len(linkSets[0]) != 0 {
		t.Fatalf("disconnect linker url sets = %v", linkSets)
	}
	if fs.statusUpdates["l-1"] != LinkerStatusStopped {
		t.Fatalf("linker status after disconnect = %q", fs.statusUpdates["l-1"])
	}

	fn.reset()
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync while linker disconnected: %v", err)
	}
	_, _, _, _, linkSets = fn.snapshot()
	if len(linkSets) != 0 {
		t.Fatalf("disconnected linker re-added: %v", linkSets)
	}

	fn.reset()
	if err := c.HandleEvent(store.Event{Collection: store.CollectionLinkers, RecordID: "l-1", Action: store.ActionReconnect}); err != nil {
		t.Fatalf("reconnect linker: %v", err)
	}
	_, _, _, _, linkSets = fn.snapshot()
	if len(linkSets) != 1 || !reflect.DeepEqual(linkSets[0], []string{"ws://link/1"}) {
		t.Fatalf("reconnect linker url sets = %v", linkSets)
	}
	if fs.statusUpdates["l-1"] != LinkerStatusConnecting {
		t.Fatalf("linker status after reconnect = %q", fs.statusUpdates["l-1"])
	}

	// Reconnect on an active linker removes the URL then re-adds it.
	fn.reset()
	if err := c.HandleEvent(store.Event{Collection: store.CollectionLinkers, RecordID: "l-1", Action: store.ActionReconnect}); err != nil {
		t.Fatalf("force reconnect linker: %v", err)
	}
	_, _, _, _, linkSets = fn.snapshot()
	if len(linkSets) != 2 || len(linkSets[0]) != 0 || !reflect.DeepEqual(linkSets[1], []string{"ws://link/1"}) {
		t.Fatalf("force reconnect linker url sets = %v", linkSets)
	}
}

func TestCoordinatorMapsFriendDirectPolicy(t *testing.T) {
	storeProfiles := []store.PolicyProfile{
		{ID: "p-default", Name: "默认", DirectPolicy: store.DirectPolicyAuto, IsDefault: true},
		{ID: "p-relay", Name: "仅 WS 中继", DirectPolicy: store.DirectPolicyRelayOnly},
		{ID: "p-direct", Name: "仅 WebRTC 直连", DirectPolicy: store.DirectPolicyDirectOnly},
	}
	alice := testFriend("f-alice", "alice")
	alice.Profile = "p-relay"
	bob := testFriend("f-bob", "bob")
	fs := &fakeStore{friends: []store.Friend{alice, bob}, profiles: storeProfiles}
	fn := &fakeNode{}
	c := New(fn, fs)

	if err := c.Sync(); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	adds, _, _, devices, _ := fn.snapshot()
	if len(adds) != 2 {
		t.Fatalf("added peers = %+v", adds)
	}
	peerProfiles := map[string]string{}
	for _, p := range adds {
		peerProfiles[p.Name] = p.Profile
	}
	if peerProfiles["alice"] != "p-relay" || peerProfiles["bob"] != "" {
		t.Fatalf("peer profiles = %+v", peerProfiles)
	}
	profiles, defaultProfile, profileSetCnt := fn.profilesSnapshot()
	if defaultProfile != "p-default" || profileSetCnt != 1 {
		t.Fatalf("default profile = %q, sets = %d", defaultProfile, profileSetCnt)
	}
	if profiles["p-default"].Direct.Policy != relay.PolicyAuto ||
		profiles["p-relay"].Direct.Policy != relay.PolicyRelayOnly ||
		profiles["p-direct"].Direct.Policy != relay.PolicyDirectOnly {
		t.Fatalf("sdk profiles = %+v", profiles)
	}
	if len(devices) != 1 || devices[0].Session.IdleTimeout != sessionIdleTimeout {
		t.Fatalf("device options = %+v", devices)
	}

	// Switching alice's profile rebuilds that peer; changing the default
	// profile policy updates the sdk profiles (Node restarts affected peers).
	fs.friends[0].Profile = "p-direct"
	fs.profiles[0].DirectPolicy = store.DirectPolicyRelayOnly
	fn.reset()
	if err := c.Sync(); err != nil {
		t.Fatalf("Sync after policy change: %v", err)
	}
	adds, updates, removed, _, _ := fn.snapshot()
	if len(updates) != 0 || len(adds) != 1 || adds[0].Name != "alice" || adds[0].Profile != "p-direct" {
		t.Fatalf("policy change: adds=%+v updates=%+v", adds, updates)
	}
	if !reflect.DeepEqual(removed, []string{"alice"}) {
		t.Fatalf("removed peers on policy change = %v", removed)
	}
	profiles, _, profileSetCnt = fn.profilesSnapshot()
	if profileSetCnt != 1 || profiles["p-default"].Direct.Policy != relay.PolicyRelayOnly {
		t.Fatalf("profiles after change = %+v (sets=%d)", profiles, profileSetCnt)
	}
}
