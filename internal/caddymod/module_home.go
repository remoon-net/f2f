package caddymod

import (
	"encoding/json"
	"fmt"
	stdhtml "html"
	"net"
	"net/http"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func init() {
	caddy.RegisterModule(Home{})
	httpcaddyfile.RegisterHandlerDirective("wellnet_home", parseHome)
	httpcaddyfile.RegisterDirectiveOrder("wellnet_home", httpcaddyfile.Before, "reverse_proxy")
}

// Home serves well.localhost's homepage and the fixed well-net discovery endpoint.
type Home struct{}

func (Home) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.wellnet_home",
		New: func() caddy.Module { return new(Home) },
	}
}

func (*Home) Provision(caddy.Context) error { return nil }

func (m *Home) ServeHTTP(w http.ResponseWriter, r *http.Request, _ caddyhttp.Handler) error {
	rt := getRuntime()
	host := requestHostname(r)
	isDiscovery := host == "well.localhost" && r.URL.Path == "/.well-known/well-net.json"
	if !isDiscovery && host != "well.localhost" && strings.HasSuffix(host, ".well-net.localhost") {
		writeJSONError(w, http.StatusNotFound, "service_not_configured", "服务未配置")
		return nil
	}

	var info HomeInfo
	if rt != nil && rt.Info != nil {
		var err error
		info, err = rt.Info()
		if err != nil {
			writeJSONError(w, http.StatusServiceUnavailable, "store_unavailable", "读取主页数据失败")
			return nil
		}
	}

	if isDiscovery {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 GET")
			return nil
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return nil
		}
		_ = json.NewEncoder(w).Encode(info.discovery())
		return nil
	}

	if rt != nil && rt.Home != nil {
		rt.Home.ServeHTTP(w, r)
		return nil
	}
	writeHomePage(w, info)
	return nil
}

func requestHostname(r *http.Request) string {
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.TrimSuffix(strings.ToLower(host), ".")
}

func writeHomePage(w http.ResponseWriter, info HomeInfo) {
	title := info.Profile.Title
	if title == "" {
		title = info.Name
	}
	if title == "" {
		title = "well-net"
	}
	bio := info.Profile.Bio
	if bio == "" {
		bio = "well-net 主页"
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>%s</title>
</head>
<body>
<h1>%s</h1>
<p>%s</p>
</body>
</html>
`, stdhtml.EscapeString(title), stdhtml.EscapeString(title), stdhtml.EscapeString(bio))
}

func parseHome(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	h.Next()
	if h.NextArg() {
		return nil, h.ArgErr()
	}
	return new(Home), nil
}

var (
	_ caddy.Module                = (*Home)(nil)
	_ caddy.Provisioner           = (*Home)(nil)
	_ caddyhttp.MiddlewareHandler = (*Home)(nil)
)
