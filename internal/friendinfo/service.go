package friendinfo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"remoon.net/we-local/sdk"

	"remoon.net/we/internal/store"
)

const (
	friendWellKnownPath   = "/.well-known/we-local.json"
	defaultRequestTimeout = 3 * time.Second
	maxResponseBytes      = 1 << 20
)

// Store is the subset of *store.Store needed to look up friends.
type Store interface {
	FindFriend(id string) (*store.Friend, error)
	ListFriends() ([]store.Friend, error)
}

// TunnelNode dials through the we-local tunnel node.
type TunnelNode interface {
	Do(*http.Request) (*http.Response, error)
}

// StatusNode exposes peer connection status from the we-local tunnel node.
type StatusNode interface {
	PeerStatuses() map[string]sdk.PeerStatus
}

// Service reads a friend's discovery document through the tunnel so the admin
// panel can show which services the friend exposes.
type Service struct {
	store      Store
	node       TunnelNode
	statusNode StatusNode
	port       func() int
	timeout    time.Duration
}

func NewService(store Store, node TunnelNode, port func() int) *Service {
	statusNode, _ := node.(StatusNode)
	return &Service{
		store:      store,
		node:       node,
		statusNode: statusNode,
		port:       port,
		timeout:    defaultRequestTimeout,
	}
}

type Profile struct {
	Title  string `json:"title"`
	Bio    string `json:"bio"`
	Avatar string `json:"avatar"`
}

type ServiceInfo struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type wellKnown struct {
	V        int           `json:"v"`
	Name     string        `json:"name"`
	Profile  Profile       `json:"profile"`
	Services []ServiceInfo `json:"services"`
}

type servicesResponse struct {
	Port     int           `json:"port"`
	Name     string        `json:"name"`
	Profile  Profile       `json:"profile"`
	Services []ServiceInfo `json:"services"`
}

const (
	friendStateDisconnected = "disconnected"
	friendStateConnecting   = "connecting"
	friendStateRelay        = "relay"
	friendStateDirect       = "direct"
)

type friendStatus struct {
	ID        string `json:"id"`
	Alias     string `json:"alias"`
	State     string `json:"state"`
	Connected bool   `json:"connected"`
	Transport string `json:"transport"`
	Inbound   bool   `json:"inbound"`
	Outbound  bool   `json:"outbound"`
	SessionID string `json:"session_id,omitempty"`
}

type statusesResponse struct {
	Items []friendStatus `json:"items"`
}

// ServeStatuses handles GET /api/welocal/friends/status.
func (s *Service) ServeStatuses(w http.ResponseWriter, r *http.Request) {
	if s.statusNode == nil {
		writeError(w, http.StatusServiceUnavailable, "隧道未就绪", nil)
		return
	}
	friends, err := s.store.ListFriends()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "读取好友失败", nil)
		return
	}
	statuses := s.statusNode.PeerStatuses()
	items := make([]friendStatus, 0, len(friends))
	for _, friend := range friends {
		item := friendStatus{ID: friend.ID, Alias: friend.Alias, State: friendStateDisconnected}
		status, ok := statuses[friend.Alias]
		if ok {
			item.Connected = status.Connected
			item.Transport = status.Transport
			item.Inbound = status.Inbound
			item.Outbound = status.Outbound
			item.SessionID = status.SessionID
		}
		item.State = friendConnectionState(friend, status, ok)
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, statusesResponse{Items: items})
}

func friendConnectionState(friend store.Friend, status sdk.PeerStatus, hasStatus bool) string {
	if status.Connected {
		if status.Transport == sdk.PeerTransportDirect {
			return friendStateDirect
		}
		return friendStateRelay
	}
	if hasStatus && friend.Enabled && len(friend.WhipURLs) > 0 {
		return friendStateConnecting
	}
	return friendStateDisconnected
}

// ServeServices handles GET /api/welocal/friends/{id}/services.
func (s *Service) ServeServices(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺少好友 ID", map[string]any{"id": "好友 ID 不能为空"})
		return
	}
	friend, err := s.store.FindFriend(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "好友不存在", nil)
			return
		}
		writeError(w, http.StatusInternalServerError, "读取好友失败", nil)
		return
	}
	if !friend.Enabled {
		writeError(w, http.StatusConflict, "好友已禁用，无法读取其提供的服务", nil)
		return
	}
	if s.node == nil {
		writeError(w, http.StatusServiceUnavailable, "隧道未就绪", nil)
		return
	}

	info, status, message := s.fetch(r.Context(), friend.Alias)
	if status != http.StatusOK {
		writeError(w, status, message, nil)
		return
	}

	port := 0
	if s.port != nil {
		port = s.port()
	}
	writeJSON(w, http.StatusOK, servicesResponse{
		Port:     port,
		Name:     info.Name,
		Profile:  info.Profile,
		Services: info.Services,
	})
}

func (s *Service) fetch(ctx context.Context, alias string) (wellKnown, int, string) {
	timeout := s.timeout
	if timeout <= 0 {
		timeout = defaultRequestTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://home."+alias+".we.localhost"+friendWellKnownPath, nil)
	if err != nil {
		return wellKnown{}, http.StatusInternalServerError, "构造请求失败"
	}
	resp, err := s.node.Do(req)
	if err != nil {
		return wellKnown{}, http.StatusBadGateway, "无法连接好友，请检查隧道连接是否正常"
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return wellKnown{}, http.StatusBadGateway, "好友返回异常状态（" + strconv.Itoa(resp.StatusCode) + "）"
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return wellKnown{}, http.StatusBadGateway, "读取好友服务信息失败"
	}
	if len(body) > maxResponseBytes {
		return wellKnown{}, http.StatusBadGateway, "好友服务信息过大"
	}
	var info wellKnown
	if err := json.Unmarshal(body, &info); err != nil {
		return wellKnown{}, http.StatusBadGateway, "好友服务信息格式错误"
	}
	if info.Services == nil {
		info.Services = []ServiceInfo{}
	}
	return info, http.StatusOK, ""
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string, data map[string]any) {
	if data == nil {
		data = map[string]any{}
	}
	writeJSON(w, status, map[string]any{
		"status":  status,
		"message": message,
		"data":    data,
	})
}
