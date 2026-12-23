package caddymod

import (
	"net/http"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func init() {
	caddy.RegisterModule(Whip{})
	httpcaddyfile.RegisterHandlerDirective("welocal_whip", parseWhip)
	httpcaddyfile.RegisterDirectiveOrder("welocal_whip", httpcaddyfile.Before, "reverse_proxy")
}

// Whip accepts direct friend whip WebSocket connections from other nodes.
type Whip struct{}

func (Whip) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.welocal_whip",
		New: func() caddy.Module { return new(Whip) },
	}
}

func (*Whip) Provision(caddy.Context) error { return nil }

func (m *Whip) ServeHTTP(w http.ResponseWriter, r *http.Request, _ caddyhttp.Handler) error {
	rt := getRuntime()
	if rt == nil || rt.Whip == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "whip_unavailable", "whip 未就绪")
		return nil
	}
	rt.Whip.ServeHTTP(w, r)
	return nil
}

func parseWhip(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	h.Next()
	if h.NextArg() {
		return nil, h.ArgErr()
	}
	return new(Whip), nil
}

var (
	_ caddy.Module                = (*Whip)(nil)
	_ caddy.Provisioner           = (*Whip)(nil)
	_ caddyhttp.MiddlewareHandler = (*Whip)(nil)
)
