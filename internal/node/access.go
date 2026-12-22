package node

import (
	"crypto/sha256"
	"fmt"
	"net"
	"net/http"
	"sort"

	"remoon.net/we/internal/store"
)

const wellKnownPath = "/.well-known/we-local.json"

func peerIPsByFriend(friends []store.Friend) map[string]string {
	ordered := append([]store.Friend(nil), friends...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })

	used := make(map[string]struct{}, len(ordered))
	result := make(map[string]string, len(ordered))
	for _, friend := range ordered {
		if _, seen := result[friend.ID]; seen {
			continue
		}
		key := friend.ID
		if key == "" {
			key = friend.Alias
		}
		ip := peerIPFromKey(key)
		for {
			if _, taken := used[ip]; !taken && ip != "127.0.0.0" && ip != "127.0.0.1" && ip != "127.0.0.2" {
				used[ip] = struct{}{}
				result[friend.ID] = ip
				break
			}
			ip = nextPeerIP(ip)
		}
	}
	return result
}

func peerIPFromKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return fmt.Sprintf("127.%d.%d.%d", sum[0], sum[1], sum[2])
}

func nextPeerIP(ip string) string {
	parsed := net.ParseIP(ip).To4()
	if parsed == nil {
		return "127.0.0.3"
	}
	n := uint32(parsed[1])<<16 | uint32(parsed[2])<<8 | uint32(parsed[3])
	n = (n + 1) & 0xFFFFFF
	return fmt.Sprintf("127.%d.%d.%d", byte(n>>16), byte(n>>8), byte(n))
}

func requestPeerIP(remoteAddr string) string {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	return ip.String()
}

func (c *Coordinator) authorizeService(r *http.Request, serviceKey string) bool {
	ip := requestPeerIP(r.RemoteAddr)
	if ip == "" {
		return false
	}
	permission := serviceKey
	if serviceKey == homeInboundService {
		permission = homeServiceName
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	allowed, ok := c.peerAccess[ip]
	if !ok {
		return false
	}
	_, ok = allowed[permission]
	return ok
}

func (c *Coordinator) requestPeerProfile(r *http.Request) string {
	ip := requestPeerIP(r.RemoteAddr)
	if ip == "" {
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.peerProfiles[ip]
}

// SetDiscoveryHandler installs the profile-aware well-known handler used for
// authenticated friend discovery requests.
func (c *Coordinator) SetDiscoveryHandler(handler func(profileID string, w http.ResponseWriter, r *http.Request)) {
	c.mu.Lock()
	c.discoveryHandler = handler
	c.mu.Unlock()
}

func (c *Coordinator) getDiscoveryHandler() func(profileID string, w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.discoveryHandler
}

func (c *Coordinator) withServiceAccess(serviceKey string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !c.authorizeService(r, serviceKey) {
			writeForwardError(w, http.StatusForbidden, "service_forbidden", "无权访问该服务")
			return
		}
		if serviceKey == homeInboundService && r.URL.Path == wellKnownPath {
			if handler := c.getDiscoveryHandler(); handler != nil {
				handler(c.requestPeerProfile(r), w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
