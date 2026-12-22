package node

import (
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"sync"
	"time"

	"remoon.net/we-local/relay"
	"remoon.net/we-local/sdk"
	"remoon.net/we-local/tunnel"

	"remoon.net/we/internal/store"
)

const (
	LinkerStatusConnecting = "connecting"
	LinkerStatusConnected  = "connected"
	LinkerStatusError      = "error"
	LinkerStatusStopped    = "stopped"
	LinkerStatusDisabled   = "disabled"

	homeServiceName    = "@"
	homeInboundService = "home"
	defaultLocalPort   = 7799

	transportMode = tunnel.TransportRelay | tunnel.TransportDirect

	sessionIdleTimeout = 120 * time.Second
)

func localCaddyAddr(port int) string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}

// SDKNode is the subset of *sdk.Node used by the coordinator.
type SDKNode interface {
	AddPeer(sdk.PeerConfig) error
	UpdatePeer(sdk.PeerConfig) error
	RemovePeer(string) error
	SetProfiles(map[string]sdk.Profile, string) error
	SetDeviceOptions(sdk.DeviceOptions) error
	SetLinkURLs([]string) error
	SetServices(map[string]http.Handler) error
	LinkStatuses() map[string]sdk.LinkStatus
}

// ConfigStore is the subset of *store.Store used by the coordinator.
type ConfigStore interface {
	GetSettings() (store.Settings, error)
	ListFriends() ([]store.Friend, error)
	ListLinkers() ([]store.Linker, error)
	ListProfiles() ([]store.PolicyProfile, error)
	ListEnabledServices() ([]store.Service, error)
	SetLinkerStatus(id, status string) error
}

type linkerStatusUpdate struct {
	id     string
	status string
}

// Coordinator reconciles the sdk node with the store configuration.
type Coordinator struct {
	node      SDKNode
	store     ConfigStore
	forwarder *ServiceForwarder
	mu        sync.Mutex

	deviceApplied         bool
	profilesApplied       bool
	appliedProfiles       map[string]sdk.Profile
	appliedDefaultProfile string

	appliedPeers map[string]sdk.PeerConfig

	linksApplied bool
	appliedLinks map[string]struct{}

	servicesApplied bool
	appliedServices []string

	internalServices map[string]http.Handler

	disconnectedFriends   map[string]bool
	forceReconnectFriends map[string]bool
	disconnectedLinkers   map[string]bool
	forceReconnectLinkers map[string]bool
	appliedLinkerStatus   map[string]string
	linkStates            map[string]string

	peerAccess       map[string]map[string]struct{}
	peerProfiles     map[string]string
	discoveryHandler func(profileID string, w http.ResponseWriter, r *http.Request)
}

func New(n SDKNode, st ConfigStore) *Coordinator {
	return NewWithPort(n, st, defaultLocalPort)
}

// NewWithPort makes a Coordinator forwarding inbound services to local Caddy
// listening on port.
func NewWithPort(n SDKNode, st ConfigStore, port int) *Coordinator {
	if port < 1 || port > 65535 {
		port = defaultLocalPort
	}
	return newCoordinator(n, st, NewServiceForwarder(localCaddyAddr(port)))
}

// SetLocalPort retargets inbound service forwarding to the given local port
// and re-registers the service handlers.
func (c *Coordinator) SetLocalPort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("端口 %d 无效", port)
	}
	c.mu.Lock()
	c.forwarder.SetAddr(localCaddyAddr(port))
	c.servicesApplied = false
	c.mu.Unlock()
	return c.Sync()
}

func newCoordinator(n SDKNode, st ConfigStore, forwarder *ServiceForwarder) *Coordinator {
	c := &Coordinator{
		node:                  n,
		store:                 st,
		forwarder:             forwarder,
		appliedPeers:          make(map[string]sdk.PeerConfig),
		internalServices:      make(map[string]http.Handler),
		appliedLinks:          make(map[string]struct{}),
		disconnectedFriends:   make(map[string]bool),
		forceReconnectFriends: make(map[string]bool),
		disconnectedLinkers:   make(map[string]bool),
		forceReconnectLinkers: make(map[string]bool),
		appliedLinkerStatus:   make(map[string]string),
		linkStates:            make(map[string]string),
		peerAccess:            make(map[string]map[string]struct{}),
		peerProfiles:          make(map[string]string),
	}
	return c
}

// HandleEvent applies store mutations and do_action requests to the node.
func (c *Coordinator) HandleEvent(ev store.Event) error {
	switch ev.Collection {
	case store.CollectionSettings, store.CollectionFriends, store.CollectionLinkers, store.CollectionServices, store.CollectionProfiles:
	default:
		return nil
	}

	if ev.Action == "" {
		return c.Sync()
	}

	c.mu.Lock()
	switch ev.Collection {
	case store.CollectionFriends:
		switch ev.Action {
		case store.ActionDisconnect:
			c.disconnectedFriends[ev.RecordID] = true
			delete(c.forceReconnectFriends, ev.RecordID)
		case store.ActionReconnect:
			delete(c.disconnectedFriends, ev.RecordID)
			c.forceReconnectFriends[ev.RecordID] = true
		}
	case store.CollectionLinkers:
		switch ev.Action {
		case store.ActionDisconnect:
			c.disconnectedLinkers[ev.RecordID] = true
			delete(c.forceReconnectLinkers, ev.RecordID)
		case store.ActionReconnect:
			delete(c.disconnectedLinkers, ev.RecordID)
			c.forceReconnectLinkers[ev.RecordID] = true
		}
	}
	c.mu.Unlock()
	return c.Sync()
}

// Sync reconciles the node with the current store state.
func (c *Coordinator) Sync() error {
	c.mu.Lock()
	updates, err := c.syncLocked()
	c.mu.Unlock()
	if err != nil {
		return err
	}
	return c.applyLinkerStatusUpdates(updates)
}

// RefreshLinkerStatus polls the node for live device link states and writes
// changed linker statuses to the store.
func (c *Coordinator) RefreshLinkerStatus() error {
	c.mu.Lock()
	c.refreshLinkStatesLocked()
	updates, err := c.linkerStatusUpdatesLocked()
	c.mu.Unlock()
	if err != nil {
		return err
	}
	return c.applyLinkerStatusUpdates(updates)
}

func (c *Coordinator) applyLinkerStatusUpdates(updates []linkerStatusUpdate) error {
	for _, u := range updates {
		if err := c.store.SetLinkerStatus(u.id, u.status); err != nil {
			c.mu.Lock()
			delete(c.appliedLinkerStatus, u.id)
			c.mu.Unlock()
			return err
		}
	}
	return nil
}

func (c *Coordinator) syncLocked() ([]linkerStatusUpdate, error) {
	settings, err := c.store.GetSettings()
	if err != nil {
		return nil, err
	}
	profiles, err := c.store.ListProfiles()
	if err != nil {
		return nil, err
	}
	stun := append([]string{}, settings.StunURLs...)
	sdkProfiles, defaultProfile := buildSDKProfiles(profiles, stun)
	if !c.profilesApplied || c.appliedDefaultProfile != defaultProfile || !reflect.DeepEqual(c.appliedProfiles, sdkProfiles) {
		if err := c.node.SetProfiles(sdkProfiles, defaultProfile); err != nil {
			return nil, err
		}
		c.appliedProfiles = sdkProfiles
		c.appliedDefaultProfile = defaultProfile
		c.profilesApplied = true
	}
	if !c.deviceApplied {
		if err := c.node.SetDeviceOptions(sdk.DeviceOptions{
			Session: tunnel.SessionConfig{IdleTimeout: sessionIdleTimeout},
		}); err != nil {
			return nil, err
		}
		c.deviceApplied = true
	}

	if err := c.syncPeersLocked(profiles); err != nil {
		return nil, err
	}
	updates, err := c.syncLinkersLocked()
	if err != nil {
		return nil, err
	}
	if err := c.syncServicesLocked(); err != nil {
		return nil, err
	}
	return updates, nil
}

// SetInternalService registers (or removes when handler is nil) an in-process
// sdk service handler that is not backed by the services collection.
func (c *Coordinator) SetInternalService(name string, handler http.Handler) error {
	if name == "" {
		return fmt.Errorf("internal service name is required")
	}
	c.mu.Lock()
	if c.internalServices == nil {
		c.internalServices = make(map[string]http.Handler)
	}
	if handler == nil {
		delete(c.internalServices, name)
	} else {
		c.internalServices[name] = handler
	}
	c.servicesApplied = false
	c.mu.Unlock()
	return c.Sync()
}

func (c *Coordinator) syncServicesLocked() error {
	services, err := c.store.ListEnabledServices()
	if err != nil {
		return err
	}
	extras := make([]string, 0, len(services))
	for _, svc := range services {
		// "home" is reserved for the homepage; "@" configures local Caddy routing only.
		if svc.Name == homeServiceName || svc.Name == homeInboundService {
			continue
		}
		extras = append(extras, svc.Name)
	}
	sort.Strings(extras)
	internalKeys := make([]string, 0, len(c.internalServices))
	for name := range c.internalServices {
		internalKeys = append(internalKeys, name)
	}
	sort.Strings(internalKeys)
	keys := append([]string{homeInboundService}, extras...)
	keys = append(keys, internalKeys...)
	if c.servicesApplied && slices.Equal(c.appliedServices, keys) {
		return nil
	}
	handlers := make(map[string]http.Handler, len(keys))
	for _, key := range keys {
		targetHost := "we.localhost"
		if key != homeInboundService {
			targetHost = key + ".we-net.localhost"
		}
		handlers[key] = c.withServiceAccess(key, c.forwarder.Handler(targetHost))
	}
	for name, handler := range c.internalServices {
		handlers[name] = handler
	}
	if err := c.node.SetServices(handlers); err != nil {
		return err
	}
	c.appliedServices = keys
	c.servicesApplied = true
	return nil
}

func buildSDKProfiles(profiles []store.PolicyProfile, stun []string) (map[string]sdk.Profile, string) {
	out := make(map[string]sdk.Profile, len(profiles))
	defaultProfile := ""
	for _, p := range profiles {
		policy := p.DirectPolicy
		if policy == "" {
			policy = store.DirectPolicyAuto
		}
		out[p.ID] = sdk.Profile{
			Direct: relay.DirectConfig{
				STUN:   append([]string(nil), stun...),
				Policy: relay.Policy(policy),
			},
			TransportMode: transportMode,
		}
		if p.IsDefault {
			defaultProfile = p.ID
		}
	}
	return out, defaultProfile
}

func (c *Coordinator) syncPeersLocked(profiles []store.PolicyProfile) error {
	friends, err := c.store.ListFriends()
	if err != nil {
		return err
	}

	profileConfigs := make(map[string]map[string]struct{}, len(profiles))
	defaultAllowed := make(map[string]struct{})
	defaultProfileID := ""
	for _, p := range profiles {
		allowed := make(map[string]struct{}, len(p.AllowedServices))
		for _, name := range p.AllowedServices {
			allowed[name] = struct{}{}
		}
		profileConfigs[p.ID] = allowed
		if p.IsDefault {
			defaultAllowed = allowed
			defaultProfileID = p.ID
		}
	}

	ips := peerIPsByFriend(friends)
	peerAccess := make(map[string]map[string]struct{}, len(friends))
	peerProfiles := make(map[string]string, len(friends))
	existingIDs := make(map[string]struct{}, len(friends))
	desired := make(map[string]sdk.PeerConfig, len(friends))
	for _, f := range friends {
		existingIDs[f.ID] = struct{}{}
		if !f.Enabled {
			delete(c.disconnectedFriends, f.ID)
			delete(c.forceReconnectFriends, f.ID)
			continue
		}
		if c.disconnectedFriends[f.ID] {
			delete(c.forceReconnectFriends, f.ID)
			continue
		}
		profileID := ""
		effectiveProfileID := defaultProfileID
		allowed := defaultAllowed
		if f.Profile != "" {
			if p, ok := profileConfigs[f.Profile]; ok {
				profileID = f.Profile
				effectiveProfileID = f.Profile
				allowed = p
			}
		}
		cfg, err := peerConfigFromFriend(f, profileID)
		if err != nil {
			return err
		}
		ip := ips[f.ID]
		cfg.IP = ip
		desired[f.Alias] = cfg
		peerAccess[ip] = allowed
		peerProfiles[ip] = effectiveProfileID
	}
	for id := range c.disconnectedFriends {
		if _, ok := existingIDs[id]; !ok {
			delete(c.disconnectedFriends, id)
		}
	}
	for id := range c.forceReconnectFriends {
		if _, ok := existingIDs[id]; !ok {
			delete(c.forceReconnectFriends, id)
		}
	}

	for _, f := range friends {
		if !c.forceReconnectFriends[f.ID] {
			continue
		}
		delete(c.forceReconnectFriends, f.ID)
		if _, ok := c.appliedPeers[f.Alias]; !ok {
			continue
		}
		if err := c.node.RemovePeer(f.Alias); err != nil {
			return err
		}
		delete(c.appliedPeers, f.Alias)
	}

	for alias := range c.appliedPeers {
		if _, ok := desired[alias]; ok {
			continue
		}
		if err := c.node.RemovePeer(alias); err != nil {
			return err
		}
		delete(c.appliedPeers, alias)
	}

	aliases := make([]string, 0, len(desired))
	for alias := range desired {
		aliases = append(aliases, alias)
	}
	sort.Strings(aliases)
	for _, alias := range aliases {
		want := desired[alias]
		if have, ok := c.appliedPeers[alias]; ok {
			if reflect.DeepEqual(have, want) {
				continue
			}
			if have.Profile != want.Profile || have.OnDemand != want.OnDemand {
				if err := c.node.RemovePeer(alias); err != nil {
					return err
				}
				if err := c.node.AddPeer(want); err != nil {
					return err
				}
			} else if err := c.node.UpdatePeer(want); err != nil {
				return err
			}
		} else if err := c.node.AddPeer(want); err != nil {
			return err
		}
		c.appliedPeers[alias] = want
	}
	c.peerAccess = peerAccess
	c.peerProfiles = peerProfiles
	return nil
}

func (c *Coordinator) syncLinkersLocked() ([]linkerStatusUpdate, error) {
	linkers, err := c.store.ListLinkers()
	if err != nil {
		return nil, err
	}
	c.refreshLinkStatesLocked()

	type linkerEntry struct {
		rec    store.Linker
		active bool
	}
	existingIDs := make(map[string]struct{}, len(linkers))
	entries := make([]linkerEntry, 0, len(linkers))
	desired := make(map[string]struct{}, len(linkers))
	for _, l := range linkers {
		existingIDs[l.ID] = struct{}{}
		entry := linkerEntry{rec: l}
		switch {
		case l.Disabled:
			delete(c.disconnectedLinkers, l.ID)
			delete(c.forceReconnectLinkers, l.ID)
		case c.disconnectedLinkers[l.ID]:
			delete(c.forceReconnectLinkers, l.ID)
		default:
			entry.active = true
			desired[l.Linker] = struct{}{}
		}
		entries = append(entries, entry)
	}
	for id := range c.disconnectedLinkers {
		if _, ok := existingIDs[id]; !ok {
			delete(c.disconnectedLinkers, id)
		}
	}
	for id := range c.forceReconnectLinkers {
		if _, ok := existingIDs[id]; !ok {
			delete(c.forceReconnectLinkers, id)
		}
	}

	for _, entry := range entries {
		if !c.forceReconnectLinkers[entry.rec.ID] {
			continue
		}
		delete(c.forceReconnectLinkers, entry.rec.ID)
		if !entry.active {
			continue
		}
		if _, ok := c.appliedLinks[entry.rec.Linker]; !ok {
			continue
		}
		delete(c.appliedLinks, entry.rec.Linker)
		if err := c.node.SetLinkURLs(sortedStringSet(c.appliedLinks)); err != nil {
			return nil, err
		}
		c.linksApplied = true
	}

	if !c.linksApplied || !equalStringSets(c.appliedLinks, desired) {
		if err := c.node.SetLinkURLs(sortedStringSet(desired)); err != nil {
			return nil, err
		}
		c.appliedLinks = desired
		c.linksApplied = true
	}

	return c.linkerStatusUpdatesLocked()
}

func (c *Coordinator) refreshLinkStatesLocked() {
	statuses := c.node.LinkStatuses()
	states := make(map[string]string, len(statuses))
	for linkURL, st := range statuses {
		switch {
		case st.Connected:
			states[linkURL] = LinkerStatusConnected
		case st.Err != nil:
			states[linkURL] = LinkerStatusError
		default:
			states[linkURL] = LinkerStatusConnecting
		}
	}
	c.linkStates = states
}

func (c *Coordinator) linkerStatusUpdatesLocked() ([]linkerStatusUpdate, error) {
	linkers, err := c.store.ListLinkers()
	if err != nil {
		return nil, err
	}
	updates := make([]linkerStatusUpdate, 0, len(linkers))
	existingIDs := make(map[string]struct{}, len(linkers))
	for _, l := range linkers {
		existingIDs[l.ID] = struct{}{}
		status := c.linkerStatusLocked(l)
		if c.appliedLinkerStatus[l.ID] == status {
			continue
		}
		c.appliedLinkerStatus[l.ID] = status
		updates = append(updates, linkerStatusUpdate{id: l.ID, status: status})
	}
	for id := range c.appliedLinkerStatus {
		if _, ok := existingIDs[id]; !ok {
			delete(c.appliedLinkerStatus, id)
		}
	}
	return updates, nil
}

func (c *Coordinator) linkerStatusLocked(rec store.Linker) string {
	switch {
	case rec.Disabled:
		return LinkerStatusDisabled
	case c.disconnectedLinkers[rec.ID]:
		return LinkerStatusStopped
	}
	if status, ok := c.linkStates[rec.Linker]; ok {
		return status
	}
	return LinkerStatusConnecting
}

func peerConfigFromFriend(f store.Friend, profile string) (sdk.PeerConfig, error) {
	priv, err := decodeHex("identity_private", f.IdentityPrivate)
	if err != nil {
		return sdk.PeerConfig{}, err
	}
	pub, err := decodeHex("identity_public", f.IdentityPublic)
	if err != nil {
		return sdk.PeerConfig{}, err
	}
	peerPub, err := decodeHex("peer_public", f.PeerPublic)
	if err != nil {
		return sdk.PeerConfig{}, err
	}
	psk, err := decodeHex("psk", f.PSK)
	if err != nil {
		return sdk.PeerConfig{}, err
	}
	pairing := f.PairingCode != "" && f.PeerPublic == ""
	return sdk.PeerConfig{
		Name:    f.Alias,
		Profile: profile,
		Pairing: pairing,
		ManagerConfig: relay.ManagerConfig{
			WhipURLs: append([]string(nil), f.WhipURLs...),
			Dial: tunnel.DialConfig{
				Identity:    tunnel.Identity{Private: priv, Public: pub},
				PeerPublic:  peerPub,
				PSK:         psk,
				PairingCode: f.PairingCode,
				Session:     tunnel.SessionConfig{IdleTimeout: sessionIdleTimeout},
			},
			Offerer:  true,
			OnDemand: f.OnDemand,
		},
	}, nil
}

func decodeHex(field, value string) ([]byte, error) {
	if value == "" {
		return nil, nil
	}
	b, err := hex.DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("friends.%s 无效 hex: %w", field, err)
	}
	return b, nil
}

func sortedStringSet(set map[string]struct{}) []string {
	items := make([]string, 0, len(set))
	for item := range set {
		items = append(items, item)
	}
	sort.Strings(items)
	return items
}

func equalStringSets(a, b map[string]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for item := range a {
		if _, ok := b[item]; !ok {
			return false
		}
	}
	return true
}
