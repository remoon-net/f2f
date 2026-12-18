package caddymod

import (
	"net/http"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func init() {
	caddy.RegisterModule(PB{})
	httpcaddyfile.RegisterHandlerDirective("wellnet_pb", parsePB)
	httpcaddyfile.RegisterDirectiveOrder("wellnet_pb", httpcaddyfile.Before, "reverse_proxy")
}

// PB forwards requests to the in-process PocketBase HTTP handler.
type PB struct{}

func (PB) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.wellnet_pb",
		New: func() caddy.Module { return new(PB) },
	}
}

func (*PB) Provision(caddy.Context) error { return nil }

func (p *PB) ServeHTTP(w http.ResponseWriter, r *http.Request, _ caddyhttp.Handler) error {
	rt := getRuntime()
	if rt == nil || rt.PB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "pb_unavailable", "PocketBase 未就绪")
		return nil
	}
	rt.PB.ServeHTTP(w, r)
	return nil
}

func parsePB(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	h.Next()
	if h.NextArg() {
		return nil, h.ArgErr()
	}
	return new(PB), nil
}

var (
	_ caddy.Module                = (*PB)(nil)
	_ caddy.Provisioner           = (*PB)(nil)
	_ caddyhttp.MiddlewareHandler = (*PB)(nil)
)
