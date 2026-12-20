package caddymod

import (
	"net/http"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func init() {
	caddy.RegisterModule(Web{})
	httpcaddyfile.RegisterHandlerDirective("welocal_web", parseWeb)
	httpcaddyfile.RegisterDirectiveOrder("welocal_web", httpcaddyfile.Before, "reverse_proxy")
}

// Web serves the embedded SvelteKit static build.
type Web struct{}

func (Web) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.welocal_web",
		New: func() caddy.Module { return new(Web) },
	}
}

func (*Web) Provision(caddy.Context) error { return nil }

func (m *Web) ServeHTTP(w http.ResponseWriter, r *http.Request, _ caddyhttp.Handler) error {
	rt := getRuntime()
	if rt == nil || rt.Web == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "web_unavailable", "前端资源未就绪")
		return nil
	}
	rt.Web.ServeHTTP(w, r)
	return nil
}

func parseWeb(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	h.Next()
	if h.NextArg() {
		return nil, h.ArgErr()
	}
	return new(Web), nil
}

var (
	_ caddy.Module                = (*Web)(nil)
	_ caddy.Provisioner           = (*Web)(nil)
	_ caddyhttp.MiddlewareHandler = (*Web)(nil)
)
