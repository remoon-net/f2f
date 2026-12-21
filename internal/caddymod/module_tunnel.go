package caddymod

import (
	"net/http"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func init() {
	caddy.RegisterModule(Tunnel{})
	httpcaddyfile.RegisterHandlerDirective("welocal_tunnel", parseTunnel)
	httpcaddyfile.RegisterDirectiveOrder("welocal_tunnel", httpcaddyfile.Before, "reverse_proxy")
}

// Tunnel forwards requests for friend hosts through the we-local tunnel node.
type Tunnel struct{}

func (Tunnel) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.welocal_tunnel",
		New: func() caddy.Module { return new(Tunnel) },
	}
}

func (*Tunnel) Provision(caddy.Context) error { return nil }

func (m *Tunnel) ServeHTTP(w http.ResponseWriter, r *http.Request, _ caddyhttp.Handler) error {
	rt := getRuntime()
	if rt == nil || rt.Tunnel == nil {
		writeJSONError(w, http.StatusBadGateway, "tunnel_unavailable", "隧道未就绪")
		return nil
	}
	rt.Tunnel.ServeHTTP(w, r)
	return nil
}

func parseTunnel(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	h.Next()
	if h.NextArg() {
		return nil, h.ArgErr()
	}
	return new(Tunnel), nil
}

var (
	_ caddy.Module                = (*Tunnel)(nil)
	_ caddy.Provisioner           = (*Tunnel)(nil)
	_ caddyhttp.MiddlewareHandler = (*Tunnel)(nil)
)
