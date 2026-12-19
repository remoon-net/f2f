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
	Name     string
	Upstream string
}

type ServiceRouteProvider func() ([]ServiceRoute, error)

// BuildCaddyfile returns the base Caddyfile with the dynamic service routes
// generated from services on the given local port. The base Caddyfile stays
// the fixed routing source; only service site blocks, the "@" homepage proxy
// and the local port are substituted.
func BuildCaddyfile(base []byte, services []ServiceRoute, port int) ([]byte, error) {
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("端口 %d 无效", port)
	}
	homeUpstream := ""
	serviceRoutes := make([]ServiceRoute, 0, len(services))
	seen := make(map[string]struct{}, len(services))
	for _, svc := range services {
		name := strings.TrimSpace(svc.Name)
		upstream := strings.TrimSpace(svc.Upstream)
		if name == "" {
			return nil, errors.New("service name 不能为空")
		}
		if upstream == "" {
			return nil, fmt.Errorf("service %q upstream 不能为空", name)
		}
		if strings.ContainsAny(name, " \t\r\n{}") {
			return nil, fmt.Errorf("service name %q 含非法字符", name)
		}
		if strings.ContainsAny(upstream, "\r\n") {
			return nil, fmt.Errorf("service %q upstream 含换行", name)
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		if name == homeServiceName {
			homeUpstream = upstream
			continue
		}
		serviceRoutes = append(serviceRoutes, svc)
	}
	sort.Slice(serviceRoutes, func(i, j int) bool { return serviceRoutes[i].Name < serviceRoutes[j].Name })

	text := strings.TrimRight(string(base), "\n")
	if port != defaultPort {
		text = strings.ReplaceAll(text, fmt.Sprintf(":%d", defaultPort), fmt.Sprintf(":%d", port))
	}
	if homeUpstream != "" {
		var err error
		text, err = applyHomeUpstream(text, homeUpstream, port)
		if err != nil {
			return nil, err
		}
	}
	var b strings.Builder
	b.WriteString(text)
	for _, svc := range serviceRoutes {
		name := strings.TrimSpace(svc.Name)
		upstream := strings.TrimSpace(svc.Upstream)
		fmt.Fprintf(&b, "\n\nhttp://%s.well-net.localhost:%d {\n\tbind 127.0.0.1\n\n\troute {\n\t\treverse_proxy %s\n\t}\n}", name, port, upstream)
	}
	b.WriteString("\n")
	return []byte(b.String()), nil
}

func applyHomeUpstream(text, upstream string, port int) (string, error) {
	addr := fmt.Sprintf("http://well.localhost:%d {", port)
	start := strings.Index(text, addr)
	if start < 0 {
		return "", errors.New("Caddyfile 缺少 well.localhost 站点块")
	}
	openRel := strings.IndexByte(text[start:], '{')
	if openRel < 0 {
		return "", errors.New("well.localhost 站点块无效")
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
		return "", errors.New("well.localhost 站点块未闭合")
	}

	block := text[start : end+1]
	const oldRoute = "\troute {\n\t\twellnet_home\n\t}"
	if !strings.Contains(block, oldRoute) {
		return "", errors.New("well.localhost 站点块缺少默认主页路由")
	}
	newRoute := fmt.Sprintf("\t@wellknown path /.well-known/well-net.json\n\troute @wellknown {\n\t\twellnet_home\n\t}\n\troute {\n\t\treverse_proxy %s\n\t}", upstream)
	updated := strings.Replace(block, oldRoute, newRoute, 1)
	return text[:start] + updated + text[end+1:], nil
}

// ServiceRouter rebuilds the Caddyfile from the current service routes and
// hot-reloads Caddy. Failed builds/loads leave the previous config untouched.
type ServiceRouter struct {
	mu       sync.Mutex
	base     []byte
	provider ServiceRouteProvider
	load     func([]byte) error
	port     int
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

func (r *ServiceRouter) Reload() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	routes, err := r.provider()
	if err != nil {
		return err
	}
	content, err := BuildCaddyfile(r.base, routes, r.port)
	if err != nil {
		return err
	}
	return r.load(content)
}
