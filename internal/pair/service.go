package pair

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"remoon.net/we-local/relay"
	"remoon.net/we-local/sdk"
	"remoon.net/we-local/tunnel"

	"remoon.net/we/internal/store"
)

const (
	// PairServiceName is the internal sdk service used by the joining side.
	PairServiceName = "_pair"

	joinRequestTimeout = 5 * time.Second
	maxWireBodyBytes   = 64 << 10

	aliasPattern      = `^[a-z0-9-]{1,32}$`
	maxDisplayNameLen = 100
)

var (
	ErrNoWhipURLs       = errors.New("pair: no enabled linker whip url")
	ErrHandshakeMissing = errors.New("pair: handshake not observed")
	ErrPeerKeyMismatch  = errors.New("pair: peer public key mismatch")
	ErrTunnel           = errors.New("pair: tunnel request failed")
	ErrFriendNotFound   = errors.New("pair: friend not found")
	ErrInvalidInput     = errors.New("pair: invalid input")
	ErrInvalidAlias     = errors.New("pair: invalid alias")
	ErrAliasTaken       = errors.New("pair: alias already exists")
	ErrInvalidName      = errors.New("pair: invalid display name")
	ErrProfileNotFound  = errors.New("pair: profile not found")

	aliasValidator = regexp.MustCompile(aliasPattern)
)

// Store is the subset of *store.Store used by the pairing service.
type Store interface {
	GetSettings() (store.Settings, error)
	ListFriends() ([]store.Friend, error)
	ListLinkers() ([]store.Linker, error)
	ListProfiles() ([]store.PolicyProfile, error)
	FindFriend(id string) (*store.Friend, error)
	CreatePairingFriend(in store.PairingFriendInput) (*store.Friend, error)
	CompletePairingFriend(id string, in store.PairingFriendInput) (*store.Friend, error)
	DeleteFriend(id string) error
	OnAction(collection, action string, fn func(recordID string) error)
}

// TunnelNode is the subset of *sdk.Node used by the pairing service.
type TunnelNode interface {
	AddPeer(sdk.PeerConfig) error
	RemovePeer(string) error
	Do(*http.Request) (*http.Response, error)
	SetOnPaired(func(name string, peerPublic []byte))
}

// InternalServiceRouter exposes in-process sdk services on the coordinator.
type InternalServiceRouter interface {
	SetInternalService(name string, handler http.Handler) error
}

type InviteResponse struct {
	InviteID    string    `json:"invite_id"`
	Link        string    `json:"link"`
	Code        string    `json:"code"`
	ExpiresAt   time.Time `json:"expires_at"`
	Alias       string    `json:"alias"`
	DisplayName string    `json:"display_name"`
	Profile     string    `json:"profile"`
}

type InviteListResponse struct {
	Items []InviteResponse `json:"items"`
}

type InviteOptions struct {
	Alias       string
	DisplayName string
	Profile     string
}

type JoinRequest struct {
	Link         string   `json:"link"`
	Code         string   `json:"code"`
	Alias        string   `json:"alias,omitempty"`
	DisplayName  string   `json:"display_name,omitempty"`
	Profile      string   `json:"profile,omitempty"`
	WhipURLs     []string `json:"whip_urls,omitempty"`
	PeerWhipURLs []string `json:"peer_whip_urls,omitempty"`
	OnDemand     *bool    `json:"on_demand,omitempty"`
	Enabled      *bool    `json:"enabled,omitempty"`
}

type FriendInfo struct {
	ID             string   `json:"id"`
	Alias          string   `json:"alias"`
	DisplayName    string   `json:"display_name"`
	IdentityPublic string   `json:"identity_public"`
	PeerPublic     string   `json:"peer_public"`
	HasPSK         bool     `json:"has_psk"`
	WhipURLs       []string `json:"whip_urls"`
	Enabled        bool     `json:"enabled"`
}

type JoinResponse struct {
	Friend FriendInfo `json:"friend"`
}

// RemoteError carries an error response returned by the inviting side.
type RemoteError struct {
	Status  int
	Message string
	Data    map[string]any
}

func (e *RemoteError) Error() string { return e.Message }

type joinWireRequest struct {
	InviteID    string   `json:"invite_id"`
	Code        string   `json:"code"`
	PublicKey   string   `json:"public_key"`
	DisplayName string   `json:"display_name"`
	WhipURLs    []string `json:"whip_urls"`
}

type joinWireResponse struct {
	PSK string `json:"psk"`
}

// Service implements the pairing protocol on both sides: generating invites and
// acting as the host handler, plus joining an invite over the tunnel.
type Service struct {
	store   Store
	node    TunnelNode
	router  InternalServiceRouter
	manager *Manager

	mu sync.Mutex
}

func NewService(st Store, node TunnelNode, router InternalServiceRouter) *Service {
	return &Service{
		store:   st,
		node:    node,
		router:  router,
		manager: NewManager(),
	}
}

// Register wires the OnPaired callback and the internal _pair sdk service.
func (s *Service) Register() error {
	s.syncPendingInvites()
	if s.node != nil {
		s.node.SetOnPaired(s.handlePaired)
	}
	if s.router != nil {
		if err := s.router.SetInternalService(PairServiceName, http.HandlerFunc(s.handleInternalJoin)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) handlePaired(name string, peerPublic []byte) {
	s.manager.SetPeerPublicByAlias(name, peerPublic)
}

// syncPendingInvites keeps in-memory invite state aligned with pending friend
// records in the store. Pending records are never deleted automatically.
func (s *Service) syncPendingInvites() {
	s.mu.Lock()
	defer s.mu.Unlock()
	friends, err := s.store.ListFriends()
	if err != nil {
		return
	}
	active := make(map[string]struct{}, len(friends))
	for _, f := range friends {
		if f.PairingCode == "" || f.PeerPublic != "" || f.PSK != "" {
			continue
		}
		active[f.ID] = struct{}{}
		_, _ = s.ensureInviteForFriend(f)
	}
	for _, inv := range s.manager.List() {
		if _, ok := active[inv.ID]; !ok {
			s.manager.Delete(inv.ID)
		}
	}
}

func (s *Service) ensureInviteForFriend(f store.Friend) (Invite, error) {
	inv, err := s.manager.Restore(f.ID, f.PairingCode, f.Alias)
	if err != nil {
		return Invite{}, err
	}
	link := inv.Link
	if link == "" {
		settings, err := s.store.GetSettings()
		if err != nil {
			return Invite{}, err
		}
		whipURLs, err := s.enabledWhipURLs()
		if err != nil {
			return Invite{}, err
		}
		link, err = FormatLink(LinkPayload{
			Version:   LinkVersion,
			ID:        f.ID,
			Name:      settings.Name,
			PublicKey: f.IdentityPublic,
			WhipURLs:  whipURLs,
			Secret:    f.PairingCode,
		})
		if err != nil {
			return Invite{}, err
		}
	}
	if link != inv.Link || inv.DisplayName != f.DisplayName || inv.Profile != f.Profile {
		if err := s.manager.SetDetails(f.ID, link, f.DisplayName, f.Profile); err != nil {
			return Invite{}, err
		}
		inv.Link = link
		inv.DisplayName = f.DisplayName
		inv.Profile = f.Profile
	}
	return inv, nil
}

func (s *Service) enabledWhipURLs() ([]string, error) {
	linkers, err := s.store.ListLinkers()
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(linkers))
	urls := make([]string, 0, len(linkers))
	for _, l := range linkers {
		if l.Disabled {
			continue
		}
		u := strings.TrimSpace(l.Whip)
		if u == "" {
			continue
		}
		if _, ok := seen[u]; ok {
			continue
		}
		seen[u] = struct{}{}
		urls = append(urls, u)
	}
	return urls, nil
}

// CreateInvite creates a pairing invite and its pending friend record.
func (s *Service) CreateInvite(opts InviteOptions) (InviteResponse, error) {
	alias := strings.TrimSpace(opts.Alias)
	displayName := strings.TrimSpace(opts.DisplayName)
	profile := strings.TrimSpace(opts.Profile)
	if !aliasValidator.MatchString(alias) {
		return InviteResponse{}, ErrInvalidAlias
	}
	if utf8.RuneCountInString(displayName) > maxDisplayNameLen {
		return InviteResponse{}, ErrInvalidName
	}
	if profile != "" {
		profiles, err := s.store.ListProfiles()
		if err != nil {
			return InviteResponse{}, err
		}
		found := false
		for _, item := range profiles {
			if item.ID == profile {
				found = true
				break
			}
		}
		if !found {
			return InviteResponse{}, ErrProfileNotFound
		}
	}

	whipURLs, err := s.enabledWhipURLs()
	if err != nil {
		return InviteResponse{}, err
	}
	if len(whipURLs) == 0 {
		return InviteResponse{}, ErrNoWhipURLs
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		return InviteResponse{}, err
	}
	friends, err := s.store.ListFriends()
	if err != nil {
		return InviteResponse{}, err
	}
	for _, f := range friends {
		if f.Alias == alias {
			return InviteResponse{}, ErrAliasTaken
		}
	}

	secret, err := randomToken(32)
	if err != nil {
		return InviteResponse{}, err
	}
	priv, pub, err := store.GenerateIdentityKeyPair()
	if err != nil {
		return InviteResponse{}, err
	}
	friend, err := s.store.CreatePairingFriend(store.PairingFriendInput{
		Alias:           alias,
		DisplayName:     displayName,
		IdentityPrivate: priv,
		IdentityPublic:  pub,
		PairingCode:     secret,
		Profile:         profile,
		Enabled:         true,
	})
	if err != nil {
		return InviteResponse{}, err
	}
	inv, err := s.manager.Ensure(friend.ID, secret, alias)
	if err != nil {
		_ = s.store.DeleteFriend(friend.ID)
		return InviteResponse{}, err
	}
	link, err := FormatLink(LinkPayload{
		Version:   LinkVersion,
		ID:        friend.ID,
		Name:      settings.Name,
		PublicKey: pub,
		WhipURLs:  whipURLs,
		Secret:    secret,
	})
	if err != nil {
		_ = s.store.DeleteFriend(friend.ID)
		s.manager.Delete(friend.ID)
		return InviteResponse{}, err
	}
	if err := s.manager.SetDetails(friend.ID, link, displayName, profile); err != nil {
		_ = s.store.DeleteFriend(friend.ID)
		s.manager.Delete(friend.ID)
		return InviteResponse{}, err
	}
	inv.Link = link
	inv.DisplayName = displayName
	inv.Profile = profile
	return inviteResponse(inv), nil
}

// ListInvites returns all pending pairing invites, including expired ones.
func (s *Service) ListInvites() (InviteListResponse, error) {
	s.syncPendingInvites()
	invites := s.manager.List()
	items := make([]InviteResponse, 0, len(invites))
	for _, inv := range invites {
		items = append(items, inviteResponse(inv))
	}
	return InviteListResponse{Items: items}, nil
}

// RegenerateInviteCode issues a fresh 6-digit code and refreshes expiry,
// invalidating the previous code without changing the invite link.
func (s *Service) RegenerateInviteCode(inviteID string) (InviteResponse, error) {
	s.syncPendingInvites()
	inv, err := s.manager.RegenerateCode(strings.TrimSpace(inviteID))
	if err != nil {
		return InviteResponse{}, err
	}
	return inviteResponse(inv), nil
}

func inviteResponse(inv Invite) InviteResponse {
	return InviteResponse{
		InviteID:    inv.ID,
		Link:        inv.Link,
		Code:        inv.Code,
		ExpiresAt:   inv.ExpiresAt,
		Alias:       inv.Alias,
		DisplayName: inv.DisplayName,
		Profile:     inv.Profile,
	}
}

// Join joins a remote invite using its link and 6-digit confirmation code.
func (s *Service) Join(ctx context.Context, req JoinRequest) (JoinResponse, error) {
	link, err := ParseLink(req.Link)
	if err != nil {
		return JoinResponse{}, err
	}
	if len(link.WhipURLs) == 0 {
		return JoinResponse{}, fmt.Errorf("%w: 邀请链接缺少 whip_urls", ErrInvalidInput)
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return JoinResponse{}, fmt.Errorf("%w: 缺少配对码", ErrInvalidInput)
	}
	alias := strings.TrimSpace(req.Alias)
	if !aliasValidator.MatchString(alias) {
		return JoinResponse{}, ErrInvalidAlias
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if utf8.RuneCountInString(displayName) > maxDisplayNameLen {
		return JoinResponse{}, ErrInvalidName
	}
	profile := strings.TrimSpace(req.Profile)
	if profile != "" {
		profiles, err := s.store.ListProfiles()
		if err != nil {
			return JoinResponse{}, err
		}
		found := false
		for _, item := range profiles {
			if item.ID == profile {
				found = true
				break
			}
		}
		if !found {
			return JoinResponse{}, ErrProfileNotFound
		}
	}
	friends, err := s.store.ListFriends()
	if err != nil {
		return JoinResponse{}, err
	}
	for _, f := range friends {
		if f.Alias == alias {
			return JoinResponse{}, ErrAliasTaken
		}
	}

	whipURLs := cleanStringList(req.WhipURLs)
	if len(whipURLs) == 0 {
		whipURLs, err = s.enabledWhipURLs()
		if err != nil {
			return JoinResponse{}, err
		}
	}
	settings, err := s.store.GetSettings()
	if err != nil {
		return JoinResponse{}, err
	}

	priv, pub, err := store.GenerateIdentityKeyPair()
	if err != nil {
		return JoinResponse{}, err
	}
	privBytes, err := hex.DecodeString(priv)
	if err != nil {
		return JoinResponse{}, err
	}
	pubBytes, err := hex.DecodeString(pub)
	if err != nil {
		return JoinResponse{}, err
	}
	aPubBytes, err := hex.DecodeString(link.PublicKey)
	if err != nil {
		return JoinResponse{}, err
	}
	tempName := "pair-" + link.ID
	direct := relay.DirectConfig{STUN: append([]string(nil), settings.StunURLs...)}
	if err := s.node.AddPeer(sdk.PeerConfig{
		Name: tempName,
		ManagerConfig: relay.ManagerConfig{
			WhipURLs: append([]string(nil), link.WhipURLs...),
			Dial: tunnel.DialConfig{
				Identity:         tunnel.Identity{Private: privBytes, Public: pubBytes},
				PeerPublic:       aPubBytes,
				PairingCode:      link.Secret,
				HandshakeTimeout: 10 * time.Second,
			},
			Direct:       direct,
			Offerer:      true,
			ReconnectMin: 200 * time.Millisecond,
			ReconnectMax: 2 * time.Second,
		},
	}); err != nil {
		return JoinResponse{}, fmt.Errorf("pair: 添加配对节点失败: %w", err)
	}
	defer func() { _ = s.node.RemovePeer(tempName) }()

	wire, err := json.Marshal(joinWireRequest{
		InviteID:    link.ID,
		Code:        code,
		PublicKey:   pub,
		DisplayName: settings.Name,
		WhipURLs:    whipURLs,
	})
	if err != nil {
		return JoinResponse{}, err
	}
	reqCtx, cancel := context.WithTimeout(ctx, joinRequestTimeout)
	defer cancel()
	joinURL := "http://" + PairServiceName + "." + tempName + ".we.localhost/pair/join"
	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, joinURL, bytes.NewReader(wire))
	if err != nil {
		return JoinResponse{}, fmt.Errorf("%w: %v", ErrTunnel, err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := s.node.Do(httpReq)
	if err != nil {
		return JoinResponse{}, fmt.Errorf("%w: %w", ErrTunnel, err)
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxWireBodyBytes))
	_ = resp.Body.Close()
	if readErr != nil {
		return JoinResponse{}, fmt.Errorf("%w: %v", ErrTunnel, readErr)
	}
	if resp.StatusCode != http.StatusOK {
		return JoinResponse{}, parseRemoteError(resp.StatusCode, body)
	}
	var remote joinWireResponse
	if err := json.Unmarshal(body, &remote); err != nil {
		return JoinResponse{}, fmt.Errorf("%w: 响应格式错误", ErrTunnel)
	}
	psk := strings.TrimSpace(remote.PSK)
	if b, err := hex.DecodeString(psk); err != nil || len(b) != 32 {
		return JoinResponse{}, fmt.Errorf("%w: 无效的 PSK", ErrTunnel)
	}

	_ = s.node.RemovePeer(tempName)
	peerWhipURLs := cleanStringList(req.PeerWhipURLs)
	if len(peerWhipURLs) == 0 {
		peerWhipURLs = cleanStringList(link.WhipURLs)
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	created, err := s.store.CreatePairingFriend(store.PairingFriendInput{
		Alias:           alias,
		DisplayName:     displayName,
		IdentityPrivate: priv,
		IdentityPublic:  pub,
		PeerPublic:      link.PublicKey,
		PSK:             psk,
		Profile:         profile,
		WhipURLs:        peerWhipURLs,
		OnDemand:        req.OnDemand,
		Enabled:         enabled,
	})
	if err != nil {
		return JoinResponse{}, fmt.Errorf("pair: 写入好友失败: %w", err)
	}
	return JoinResponse{Friend: friendInfo(created)}, nil
}

func (s *Service) handleInternalJoin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writePairError(w, http.StatusMethodNotAllowed, "仅支持 POST", nil)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxWireBodyBytes)
	var req joinWireRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writePairError(w, http.StatusBadRequest, "请求体格式错误", nil)
		return
	}
	req.InviteID = strings.TrimSpace(req.InviteID)
	req.Code = strings.TrimSpace(req.Code)
	if req.InviteID == "" || req.Code == "" {
		writePairError(w, http.StatusBadRequest, "缺少 invite_id 或配对码", nil)
		return
	}

	if _, err := s.manager.Get(req.InviteID); err != nil {
		s.respondInviteFailure(w, r, req.InviteID, err, nil)
		return
	}

	verified, err := s.manager.Consume(req.InviteID, req.Code)
	if err != nil {
		var data map[string]any
		if errors.Is(err, ErrInvalidCode) {
			if snap, getErr := s.manager.Get(req.InviteID); getErr == nil {
				data = map[string]any{"attempts_remaining": MaxAttempts - snap.Attempts}
			}
		}
		s.respondInviteFailure(w, r, req.InviteID, err, data)
		return
	}

	if len(verified.PeerPublic) == 0 {
		s.failJoinAfterResponse(w, r, req.InviteID, http.StatusBadRequest, "未检测到配对握手", nil)
		return
	}
	reqPub, err := hex.DecodeString(strings.TrimSpace(req.PublicKey))
	if err != nil || len(reqPub) != 32 || !bytes.Equal(reqPub, verified.PeerPublic) {
		s.failJoinAfterResponse(w, r, req.InviteID, http.StatusBadRequest, "配对公钥不一致", nil)
		return
	}
	whipURLs := cleanStringList(req.WhipURLs)
	friend, err := s.store.FindFriend(verified.FriendID)
	if err != nil {
		s.failJoinAfterResponse(w, r, req.InviteID, http.StatusNotFound, "好友记录不存在", nil)
		return
	}
	psk, err := GeneratePSKHex()
	if err != nil {
		s.failJoinAfterResponse(w, r, req.InviteID, http.StatusInternalServerError, "生成 PSK 失败", nil)
		return
	}
	peerPubHex := hex.EncodeToString(verified.PeerPublic)
	if _, err := s.store.CompletePairingFriend(friend.ID, store.PairingFriendInput{
		Alias:       friend.Alias,
		DisplayName: friend.DisplayName,
		PeerPublic:  peerPubHex,
		PSK:         psk,
		WhipURLs:    whipURLs,
		Enabled:     true,
	}); err != nil {
		s.failJoinAfterResponse(w, r, req.InviteID, http.StatusInternalServerError, "保存配对信息失败", nil)
		return
	}
	writePairJSON(w, http.StatusOK, joinWireResponse{PSK: psk})
}

func (s *Service) respondInviteFailure(w http.ResponseWriter, _ *http.Request, _ string, err error, data map[string]any) {
	writePairError(w, errorStatus(err), publicErrorMessage(err), data)
}

func (s *Service) failJoinAfterResponse(w http.ResponseWriter, _ *http.Request, _ string, status int, message string, data map[string]any) {
	writePairError(w, status, message, data)
}

func (s *Service) ServeJoin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writePairError(w, http.StatusMethodNotAllowed, "仅支持 POST", nil)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxWireBodyBytes)
	var req JoinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writePairError(w, http.StatusBadRequest, "请求体格式错误", nil)
		return
	}
	resp, err := s.Join(r.Context(), req)
	if err != nil {
		writePairError(w, errorStatus(err), publicErrorMessage(err), errorData(err))
		return
	}
	writePairJSON(w, http.StatusOK, resp)
}

func friendInfo(f *store.Friend) FriendInfo {
	whipURLs := append([]string(nil), f.WhipURLs...)
	if whipURLs == nil {
		whipURLs = []string{}
	}
	return FriendInfo{
		ID:             f.ID,
		Alias:          f.Alias,
		DisplayName:    f.DisplayName,
		IdentityPublic: f.IdentityPublic,
		PeerPublic:     f.PeerPublic,
		HasPSK:         f.PSK != "",
		WhipURLs:       whipURLs,
		Enabled:        f.Enabled,
	}
}

func cleanStringList(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		s := strings.TrimSpace(item)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func parseRemoteError(status int, body []byte) error {
	var payload struct {
		Message string         `json:"message"`
		Data    map[string]any `json:"data"`
	}
	_ = json.Unmarshal(body, &payload)
	message := strings.TrimSpace(payload.Message)
	if message == "" {
		message = fmt.Sprintf("配对失败（%d）", status)
	}
	return &RemoteError{Status: status, Message: message, Data: payload.Data}
}

func errorStatus(err error) int {
	var remote *RemoteError
	if errors.As(err, &remote) {
		if remote.Status >= 400 && remote.Status < 600 {
			return remote.Status
		}
		return http.StatusBadGateway
	}
	switch {
	case errors.Is(err, ErrInviteNotFound), errors.Is(err, ErrFriendNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrInviteExpired):
		return http.StatusGone
	case errors.Is(err, ErrTooManyAttempts):
		return http.StatusTooManyRequests
	case errors.Is(err, ErrInvalidLink), errors.Is(err, ErrUnsupportedVersion),
		errors.Is(err, ErrInvalidCode), errors.Is(err, ErrInvalidInput),
		errors.Is(err, ErrInvalidAlias), errors.Is(err, ErrAliasTaken), errors.Is(err, ErrInvalidName),
		errors.Is(err, ErrProfileNotFound), errors.Is(err, ErrNoWhipURLs),
		errors.Is(err, ErrHandshakeMissing), errors.Is(err, ErrPeerKeyMismatch):
		return http.StatusBadRequest
	case errors.Is(err, ErrTunnel):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

func errorData(err error) map[string]any {
	var remote *RemoteError
	if errors.As(err, &remote) && remote.Data != nil {
		return remote.Data
	}
	switch {
	case errors.Is(err, ErrInvalidAlias), errors.Is(err, ErrAliasTaken):
		return map[string]any{"alias": publicErrorMessage(err)}
	case errors.Is(err, ErrInvalidName):
		return map[string]any{"display_name": publicErrorMessage(err)}
	}
	return nil
}

func publicErrorMessage(err error) string {
	var remote *RemoteError
	if errors.As(err, &remote) {
		return remote.Message
	}
	switch {
	case errors.Is(err, ErrInviteNotFound):
		return "邀请不存在或已失效"
	case errors.Is(err, ErrInviteExpired):
		return "邀请已过期"
	case errors.Is(err, ErrInvalidCode):
		return "配对码错误"
	case errors.Is(err, ErrTooManyAttempts):
		return "配对尝试次数过多，邀请已失效"
	case errors.Is(err, ErrInvalidLink), errors.Is(err, ErrUnsupportedVersion):
		return "邀请链接无效"
	case errors.Is(err, ErrNoWhipURLs):
		return "未配置启用的 linker whip 地址"
	case errors.Is(err, ErrHandshakeMissing):
		return "未检测到配对握手"
	case errors.Is(err, ErrPeerKeyMismatch):
		return "配对公钥不一致"
	case errors.Is(err, ErrTunnel):
		return "无法连接好友，请确认邀请链接与链路状态"
	case errors.Is(err, ErrFriendNotFound):
		return "好友记录不存在"
	case errors.Is(err, ErrInvalidAlias):
		return "别名格式无效，需为小写字母、数字或 -，长度 1-32"
	case errors.Is(err, ErrAliasTaken):
		return "别名已存在"
	case errors.Is(err, ErrInvalidName):
		return "显示名称不能超过 100 个字符"
	case errors.Is(err, ErrProfileNotFound):
		return "策略方案不存在"
	default:
		if err == nil {
			return ""
		}
		return err.Error()
	}
}

func writePairJSON(w http.ResponseWriter, status int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		writePairError(w, http.StatusInternalServerError, "响应编码失败", nil)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func writePairError(w http.ResponseWriter, status int, message string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	writePairJSON(w, status, map[string]any{
		"status":  status,
		"message": message,
		"data":    data,
	})
}
