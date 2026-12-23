package caddymod

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

const (
	homeServiceName = "@"
	defaultPort     = 7799
)

// ServiceRoute describes one enabled exposed service.
type ServiceRoute struct {
	Name      string
	Upstream  string
	Caddyfile string
}

type ServiceRouteProvider func() ([]ServiceRoute, error)

// CaddyfileOptions controls optional generated site blocks.
type CaddyfileOptions struct {
	// LocalListen enables the direct whip site block used by other nodes.
	LocalListen bool
}

// BuildCaddyfile returns the base Caddyfile with the dynamic service routes
// generated from services on the given local port. Local listening is off by
// default; use BuildCaddyfileWithOptions to enable it.
func BuildCaddyfile(base []byte, services []ServiceRoute, port int) ([]byte, error) {
	return BuildCaddyfileWithOptions(base, services, port, CaddyfileOptions{})
}

// BuildCaddyfileWithOptions returns the base Caddyfile with the dynamic service
// routes generated from services on the given local port. The base Caddyfile
// stays the fixed routing source; only service site blocks, the "@" homepage
// proxy, the local port and the optional local listen block are substituted.
func BuildCaddyfileWithOptions(base []byte, services []ServiceRoute, port int, opts CaddyfileOptions) ([]byte, error) {
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("端口 %d 无效", port)
	}
	var homeRoute ServiceRoute
	hasHome := false
	serviceRoutes := make([]ServiceRoute, 0, len(services))
	seen := make(map[string]struct{}, len(services))
	for _, svc := range services {
		route, err := normalizeServiceRoute(svc)
		if err != nil {
			return nil, err
		}
		if _, dup := seen[route.Name]; dup {
			continue
		}
		seen[route.Name] = struct{}{}
		if route.Name == homeServiceName {
			homeRoute = route
			hasHome = true
			continue
		}
		serviceRoutes = append(serviceRoutes, route)
	}
	sort.Slice(serviceRoutes, func(i, j int) bool { return serviceRoutes[i].Name < serviceRoutes[j].Name })

	text := strings.TrimRight(string(base), "\n")
	if port != defaultPort {
		text = strings.ReplaceAll(text, fmt.Sprintf(":%d", defaultPort), fmt.Sprintf(":%d", port))
	}
	if !opts.LocalListen {
		var err error
		text, err = removeSiteBlock(text, fmt.Sprintf("http://:%d {", port))
		if err != nil {
			return nil, err
		}
	}
	if hasHome && (homeRoute.Upstream != "" || homeRoute.Caddyfile != "") {
		var err error
		text, err = applyHomeRoute(text, homeRoute, port)
		if err != nil {
			return nil, err
		}
	}
	var b strings.Builder
	b.WriteString(text)
	for _, svc := range serviceRoutes {
		fmt.Fprintf(&b, "\n\nhttp://%s.we-net.localhost:%d {\n\tbind 0.0.0.0\n\n%s\n}", svc.Name, port, siteBlockBody(svc))
	}
	b.WriteString("\n")
	return []byte(b.String()), nil
}

func removeSiteBlock(text, addr string) (string, error) {
	start := strings.Index(text, addr)
	if start < 0 {
		return text, nil
	}
	openRel := strings.IndexByte(text[start:], '{')
	if openRel < 0 {
		return "", fmt.Errorf("%s 站点块无效", addr)
	}
	open := start + openRel
	depth := 0
	end := -1
	for i := open; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				end = i
			}
		}
		if end >= 0 {
			break
		}
	}
	if end < 0 {
		return "", fmt.Errorf("%s 站点块未闭合", addr)
	}
	prefix := text[:start]
	if lineStart := strings.LastIndex(prefix, "\n") + 1; strings.HasPrefix(strings.TrimSpace(prefix[lineStart:]), "#") {
		prefix = prefix[:lineStart]
	}
	prefix = strings.TrimRight(prefix, " \t\n")
	rest := strings.TrimLeft(text[end+1:], "\n")
	if prefix == "" {
		return rest, nil
	}
	if rest == "" {
		return prefix, nil
	}
	return prefix + "\n\n" + rest, nil
}

func normalizeServiceRoute(svc ServiceRoute) (ServiceRoute, error) {
	name := strings.TrimSpace(svc.Name)
	if name == "" {
		return ServiceRoute{}, errors.New("service name 不能为空")
	}
	if strings.ContainsAny(name, " \t\r\n{}") {
		return ServiceRoute{}, fmt.Errorf("service name %q 含非法字符", name)
	}
	upstream := strings.TrimSpace(svc.Upstream)
	caddyfile := normalizeCaddyfile(svc.Caddyfile)
	if upstream == "" && caddyfile == "" && name != homeServiceName {
		return ServiceRoute{}, fmt.Errorf("service %q upstream 与 caddyfile 至少填写一个", name)
	}
	if strings.ContainsAny(upstream, "\r\n") {
		return ServiceRoute{}, fmt.Errorf("service %q upstream 含换行", name)
	}
	if strings.ContainsRune(caddyfile, 0) {
		return ServiceRoute{}, fmt.Errorf("service %q caddyfile 含空字符", name)
	}
	return ServiceRoute{Name: name, Upstream: upstream, Caddyfile: caddyfile}, nil
}

func normalizeCaddyfile(raw string) string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	return strings.TrimSpace(raw)
}

func siteBlockBody(route ServiceRoute) string {
	if route.Caddyfile != "" {
		return indentBlock(route.Caddyfile, "\t")
	}
	return fmt.Sprintf("\troute {\n\t\treverse_proxy %s\n\t}", route.Upstream)
}

func indentBlock(block, indent string) string {
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			lines[i] = ""
			continue
		}
		lines[i] = indent + line
	}
	return strings.Join(lines, "\n")
}

func applyHomeRoute(text string, route ServiceRoute, port int) (string, error) {
	addr := fmt.Sprintf("http://we.localhost:%d {", port)
	start := strings.Index(text, addr)
	if start < 0 {
		return "", errors.New("Caddyfile 缺少 we.localhost 站点块")
	}
	openRel := strings.IndexByte(text[start:], '{')
	if openRel < 0 {
		return "", errors.New("we.localhost 站点块无效")
	}
	open := start + openRel
	depth := 0
	end := -1
	for i := open; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				end = i
			}
		}
		if end >= 0 {
			break
		}
	}
	if end < 0 {
		return "", errors.New("we.localhost 站点块未闭合")
	}

	block := text[start : end+1]
	const oldRoute = "\troute {\n\t\twelocal_home\n\t}"
	if !strings.Contains(block, oldRoute) {
		return "", errors.New("we.localhost 站点块缺少默认主页路由")
	}
	newRoute := "\thandle /.well-known/we-local.json {\n\t\twelocal_home\n\t}\n" + siteBlockBody(route)
	updated := strings.Replace(block, oldRoute, newRoute, 1)
	return text[:start] + updated + text[end+1:], nil
}

// ServiceRouter rebuilds the Caddyfile from the current service routes and
// hot-reloads Caddy. Failed builds/loads leave the previous config untouched.
type ServiceRouter struct {
	mu          sync.Mutex
	base        []byte
	provider    ServiceRouteProvider
	load        func([]byte) error
	port        int
	localListen bool
}

func NewServiceRouter(base []byte, provider ServiceRouteProvider, port int) *ServiceRouter {
	return newServiceRouter(base, provider, port, LoadCaddyfile)
}

func newServiceRouter(base []byte, provider ServiceRouteProvider, port int, load func([]byte) error) *ServiceRouter {
	if port < 1 || port > 65535 {
		port = defaultPort
	}
	return &ServiceRouter{base: base, provider: provider, load: load, port: port}
}

func (r *ServiceRouter) Port() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.port
}

func (r *ServiceRouter) SetPort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("端口 %d 无效", port)
	}
	r.mu.Lock()
	r.port = port
	r.mu.Unlock()
	return nil
}

func (r *ServiceRouter) LocalListen() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.localListen
}

func (r *ServiceRouter) SetLocalListen(enabled bool) {
	r.mu.Lock()
	r.localListen = enabled
	r.mu.Unlock()
}

func (r *ServiceRouter) Reload() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	routes, err := r.provider()
	if err != nil {
		return err
	}
	content, err := BuildCaddyfileWithOptions(r.base, routes, r.port, CaddyfileOptions{LocalListen: r.localListen})
	if err != nil {
		return err
	}
	return r.load(content)
}
