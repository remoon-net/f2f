package node

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

// ServiceForwarder rewrites inbound friend requests to the matching local
// Caddy host and forwards them to the in-process Caddy listener.
type ServiceForwarder struct {
	addr      string
	port      string
	transport *http.Transport
}

func NewServiceForwarder(addr string) *ServiceForwarder {
	f := &ServiceForwarder{
		transport: &http.Transport{
			Proxy: nil,
			DialContext: (&net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
		},
	}
	f.SetAddr(addr)
	return f
}

// SetAddr changes the local Caddy address that new handlers forward to.
func (f *ServiceForwarder) SetAddr(addr string) {
	_, port, _ := net.SplitHostPort(addr)
	f.addr = addr
	f.port = port
}

// Handler returns an inbound service handler that rewrites Host to
// targetHost (with the local Caddy port) and reverse-proxies to local Caddy.
func (f *ServiceForwarder) Handler(targetHost string) http.Handler {
	hostHeader := targetHost
	if f.port != "" {
		hostHeader = net.JoinHostPort(targetHost, f.port)
	}
	target := &url.URL{Scheme: "http", Host: f.addr}
	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.Host = hostHeader
		},
		Transport: f.transport,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			writeForwardError(w, http.StatusBadGateway, "local_route_unavailable", "本机路由不可用")
		},
	}
	return proxy
}

func writeForwardError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
