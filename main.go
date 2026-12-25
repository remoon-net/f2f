package main

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"strings"
	"sync"
	"syscall"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/router"
	"github.com/egoist/mygo"

	"remoon.net/we-local/relay"
	"remoon.net/we-local/sdk"
	"remoon.net/we/internal/caddymod"
	"remoon.net/we/internal/friendinfo"
	"remoon.net/we/internal/node"
	"remoon.net/we/internal/pair"
	"remoon.net/we/internal/store"
	"remoon.net/we/internal/userprefs"
	"remoon.net/we/web"
)

const (
	initialSuperuserEmail    = "admin@we-net.localhost"
	initialSuperuserPassword = "admin@we-net.localhost"
	adminTokenTTL            = 24 * time.Hour
)

func adminHostPort(port int) string {
	return fmt.Sprintf("we-net.localhost:%d", port)
}

func appVersion() string {
	if version := mygo.App.Version(); version != "" {
		return version
	}
	return "0.0.0"
}

func adminURL(port int) string {
	return "http://" + adminHostPort(port)
}

func adminURLWithToken(port int, token string) string {
	if token == "" {
		return adminURL(port)
	}
	return adminURL(port) + "/#token=" + url.QueryEscape(token)
}

func adminLaunchURL(app core.App, port int) string {
	token, err := adminToken(app)
	if err != nil {
		log.Printf("生成管理页登录令牌失败: %v", err)
		return adminURL(port)
	}
	return adminURLWithToken(port, token)
}

func adminToken(app core.App) (string, error) {
	rec, err := findInitialSuperuser(app)
	if err != nil {
		return "", err
	}
	return rec.NewStaticAuthToken(adminTokenTTL)
}

//go:embed Caddyfile
var caddyfile []byte

func main() {
	if err := run(); err != nil {
		log.Printf("we-local: %v", err)
		os.Exit(1)
	}
}

// parseHeadlessArgs strips the --headless flag, leaving the arguments to hand
// to PocketBase's CLI.
func parseHeadlessArgs(args []string) (bool, []string) {
	headless := false
	rest := make([]string, 0, len(args))
	for _, arg := range args {
		switch arg {
		case "--headless", "-headless":
			headless = true
		default:
			rest = append(rest, arg)
		}
	}
	return headless, rest
}

func waitForShutdown(ctx context.Context) {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
}

const linkStatusPollInterval = 2 * time.Second

func pollLinkerStatus(ctx context.Context, coord *node.Coordinator) {
	ticker := time.NewTicker(linkStatusPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := coord.RefreshLinkerStatus(); err != nil {
				log.Printf("刷新 Linker 状态失败: %v", err)
			}
		}
	}
}

func run() error {
	mygo.App.SetName("we-local")
	headless, pbArgs := parseHeadlessArgs(os.Args[1:])
	port := userprefs.Port()

	dataDir, err := pocketBaseDataDir()
	if err != nil {
		return fmt.Errorf("准备数据目录失败: %w", err)
	}
	pb := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  dataDir,
		HideStartBanner: true,
		DBConnect:       newDBConnect(),
	})
	st := store.New(pb)

	sdkNode, err := sdk.NewNode(emptyNodeConfig{})
	if err != nil {
		return fmt.Errorf("启动隧道节点失败: %w", err)
	}
	defer sdkNode.Close()

	coord := node.NewWithPort(sdkNode, st, port)
	pairSvc := pair.NewService(st, sdkNode, coord)
	pairSvc.RegisterPocketBaseHooks(pb)
	friendInfoSvc := friendinfo.NewService(st, sdkNode, userprefs.Port)

	pbHandler, err := startPocketBase(pb, pairSvc, friendInfoSvc, port, pbArgs)
	if err != nil {
		return err
	}
	if err := st.EnsureDefaults(); err != nil {
		return fmt.Errorf("初始化数据存储失败: %w", err)
	}

	webHandler, err := newWebHandler()
	if err != nil {
		return err
	}

	st.OnEvent(coord.HandleEvent)
	if err := coord.Sync(); err != nil {
		return fmt.Errorf("同步隧道节点配置失败: %w", err)
	}
	if err := pairSvc.Register(); err != nil {
		return fmt.Errorf("注册配对服务失败: %w", err)
	}
	statusCtx, stopStatusPoll := context.WithCancel(context.Background())
	defer stopStatusPoll()
	go pollLinkerStatus(statusCtx, coord)

	homeInfo := newHomeInfoProvider(st)
	coord.SetDiscoveryHandler(homeInfo.ServeDiscovery)
	caddymod.SetRuntime(&caddymod.Runtime{
		PB:     pbHandler,
		Web:    webHandler,
		Tunnel: newTunnelHandler(sdkNode),
		Whip: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			relay.ServeWhip(r.Context(), w, r, sdkNode.HandleCarrier)
		}),
		Info: func() (caddymod.HomeInfo, error) {
			return homeInfo.Info("")
		},
	})

	initialSettings, err := st.GetSettings()
	if err != nil {
		return fmt.Errorf("读取设置失败: %w", err)
	}
	routes := caddymod.NewServiceRouter(caddyfile, newServiceRouteProvider(st), port)
	routes.SetLocalListen(initialSettings.LocalListen)
	st.SetServiceConfigValidator(newServiceConfigValidator(caddyfile, routes.Port))
	st.OnEvent(func(ev store.Event) error {
		if ev.Collection == store.CollectionServices || ev.Collection == store.CollectionProfiles {
			homeInfo.ClearDiscoveryCache()
		}
		if ev.Collection == store.CollectionSettings {
			settings, err := st.GetSettings()
			if err != nil {
				return err
			}
			if routes.LocalListen() == settings.LocalListen {
				return nil
			}
			routes.SetLocalListen(settings.LocalListen)
			return routes.Reload()
		}
		if ev.Collection != store.CollectionServices {
			return nil
		}
		return routes.Reload()
	})
	service := &localService{routes: routes, coord: coord}
	defer func() {
		if err := caddymod.Stop(); err != nil {
			log.Printf("停止 Caddy 失败: %v", err)
		}
	}()
	if headless {
		if err := service.Start(); err != nil {
			return fmt.Errorf("启动本机服务失败（端口 %d 可能被占用）: %w", port, err)
		}
		log.Printf("无界面模式运行，管理页: %s", adminURL(port))
		waitForShutdown(context.Background())
		return nil
	}
	if userprefs.AutoStart() {
		if err := service.Start(); err != nil {
			log.Printf("启动本机服务失败（端口 %d 可能被占用）: %v", port, err)
		}
	} else {
		log.Printf("随应用启动已关闭，本机服务未自动启动")
	}

	settings := &appSettings{port: port, apply: service.SetPort}

	setupPlatformUI(st, settings, service)
	if err := mygo.App.Run(); err != nil {
		return fmt.Errorf("运行应用事件循环失败: %w", err)
	}
	return nil
}

func newServiceRouteProvider(st *store.Store) caddymod.ServiceRouteProvider {
	return func() ([]caddymod.ServiceRoute, error) {
		services, err := st.ListEnabledServices()
		if err != nil {
			return nil, err
		}
		return serviceRoutes(services), nil
	}
}

func serviceRoutes(services []store.Service) []caddymod.ServiceRoute {
	routes := make([]caddymod.ServiceRoute, 0, len(services))
	for _, svc := range services {
		routes = append(routes, caddymod.ServiceRoute{
			Name:      svc.Name,
			Upstream:  svc.Upstream,
			Caddyfile: svc.Caddyfile,
		})
	}
	return routes
}

func newServiceConfigValidator(base []byte, port func() int) store.ServiceConfigValidator {
	return func(services []store.Service) error {
		content, err := caddymod.BuildCaddyfile(base, serviceRoutes(services), port())
		if err != nil {
			return err
		}
		return caddymod.ValidateCaddyfile(content)
	}
}

type homeInfoStore interface {
	GetSettings() (store.Settings, error)
	ListEnabledServices() ([]store.Service, error)
	ListProfiles() ([]store.PolicyProfile, error)
}

// homeInfoProvider reads settings live and caches the filtered service list
// per profile for friend discovery requests.
type homeInfoProvider struct {
	store             homeInfoStore
	mu                sync.Mutex
	servicesByProfile map[string][]caddymod.ServiceInfo
}

func newHomeInfoProvider(st homeInfoStore) *homeInfoProvider {
	return &homeInfoProvider{store: st}
}

func (p *homeInfoProvider) ClearDiscoveryCache() {
	p.mu.Lock()
	p.servicesByProfile = nil
	p.mu.Unlock()
}

type discoveryDocument struct {
	V        int                    `json:"v"`
	Services []caddymod.ServiceInfo `json:"services"`
}

func (p *homeInfoProvider) ServeDiscovery(profileID string, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusMethodNotAllowed)
		_, _ = fmt.Fprint(w, `{"error":{"code":"method_not_allowed","message":"仅支持 GET"}}`)
		return
	}
	services, err := p.discoveryServices(profileID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = fmt.Fprint(w, `{"error":{"code":"store_unavailable","message":"读取主页数据失败"}}`)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	_ = json.NewEncoder(w).Encode(discoveryDocument{V: 1, Services: services})
}

func (p *homeInfoProvider) Info(profileID string) (caddymod.HomeInfo, error) {
	settings, err := p.store.GetSettings()
	if err != nil {
		return caddymod.HomeInfo{}, err
	}
	services, err := p.discoveryServices(profileID)
	if err != nil {
		return caddymod.HomeInfo{}, err
	}
	return caddymod.HomeInfo{
		Name: settings.Name,
		Profile: caddymod.Profile{
			Title:  settings.Profile.Title,
			Bio:    settings.Profile.Bio,
			Avatar: settings.Profile.Avatar,
		},
		Services: services,
	}, nil
}

func (p *homeInfoProvider) discoveryServices(profileID string) ([]caddymod.ServiceInfo, error) {
	p.mu.Lock()
	if cached, ok := p.servicesByProfile[profileID]; ok {
		p.mu.Unlock()
		return append([]caddymod.ServiceInfo{}, cached...), nil
	}
	p.mu.Unlock()

	enabled, err := p.store.ListEnabledServices()
	if err != nil {
		return nil, err
	}
	infos := make([]caddymod.ServiceInfo, 0, len(enabled))
	for _, svc := range enabled {
		infos = append(infos, caddymod.ServiceInfo{
			Name:        svc.Name,
			Title:       svc.Title,
			Description: svc.Description,
		})
	}
	if profileID != "" {
		profiles, err := p.store.ListProfiles()
		if err != nil {
			return nil, err
		}
		var allowedOrder []string
		for _, profile := range profiles {
			if profile.ID == profileID {
				allowedOrder = profile.AllowedServices
				break
			}
		}
		byName := make(map[string]caddymod.ServiceInfo, len(infos))
		for _, info := range infos {
			byName[info.Name] = info
		}
		seen := make(map[string]struct{}, len(allowedOrder))
		filtered := make([]caddymod.ServiceInfo, 0, len(allowedOrder))
		for _, name := range allowedOrder {
			if _, dup := seen[name]; dup {
				continue
			}
			seen[name] = struct{}{}
			if info, ok := byName[name]; ok {
				filtered = append(filtered, info)
			}
		}
		infos = filtered
	}

	cached := append([]caddymod.ServiceInfo{}, infos...)
	p.mu.Lock()
	if p.servicesByProfile == nil {
		p.servicesByProfile = make(map[string][]caddymod.ServiceInfo)
	}
	p.servicesByProfile[profileID] = cached
	p.mu.Unlock()
	return infos, nil
}

// localService controls the embedded Caddy front layer. Stopping it frees
// the listening port while leaving the app and its native UI running.
type localService struct {
	mu       sync.Mutex
	routes   *caddymod.ServiceRouter
	coord    *node.Coordinator
	running  bool
	userOff  bool
	onChange func()
}

func (s *localService) SetOnChange(fn func()) {
	s.mu.Lock()
	s.onChange = fn
	s.mu.Unlock()
}

func (s *localService) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *localService) Start() error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	err := s.routes.Reload()
	if err == nil {
		s.running = true
		s.userOff = false
	}
	fn := s.onChange
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if fn != nil {
		fn()
	}
	return nil
}

func (s *localService) Stop() error {
	s.mu.Lock()
	if !s.running {
		s.userOff = true
		s.mu.Unlock()
		return nil
	}
	err := caddymod.Stop()
	if err == nil {
		s.running = false
		s.userOff = true
	}
	fn := s.onChange
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if fn != nil {
		fn()
	}
	return nil
}

// SetPort switches the local service to port. When the service is running,
// or failed to start at boot, it loads the new port immediately and rolls
// back on failure. When the user stopped it from the tray, only the port
// used by the next Start changes.
func (s *localService) SetPort(port int) error {
	s.mu.Lock()
	oldPort := s.routes.Port()
	wasRunning := s.running
	err := s.setPortLocked(port, oldPort)
	changed := s.running != wasRunning
	fn := s.onChange
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if changed && fn != nil {
		fn()
	}
	return nil
}

func (s *localService) setPortLocked(port, oldPort int) error {
	if err := s.routes.SetPort(port); err != nil {
		return err
	}
	if s.running || !s.userOff {
		if err := s.routes.Reload(); err != nil {
			_ = s.routes.SetPort(oldPort)
			return err
		}
		s.running = true
		if err := s.coord.SetLocalPort(port); err != nil {
			_ = s.routes.SetPort(oldPort)
			if relErr := s.routes.Reload(); relErr != nil {
				log.Printf("恢复 Caddy 端口失败: %v", relErr)
			}
			_ = s.coord.SetLocalPort(oldPort)
			return err
		}
		return nil
	}
	if err := s.coord.SetLocalPort(port); err != nil {
		_ = s.routes.SetPort(oldPort)
		return err
	}
	return nil
}

// appSettings holds the active local port and applies changes to the
// running Caddy and tunnel forwarder before persisting them to user
// preferences.
type appSettings struct {
	mu    sync.Mutex
	port  int
	apply func(port int) error
}

func (s *appSettings) Port() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.port
}

func (s *appSettings) SetPort(port int) error {
	if err := userprefs.ValidatePort(port); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.apply(port); err != nil {
		return fmt.Errorf("应用端口失败: %w", err)
	}
	if err := userprefs.SetPort(port); err != nil {
		if applyErr := s.apply(s.port); applyErr != nil {
			log.Printf("恢复端口失败: %v", applyErr)
		}
		return fmt.Errorf("保存端口失败: %w", err)
	}
	s.port = port
	return nil
}

func startPocketBase(pb *pocketbase.PocketBase, pairSvc *pair.Service, friendSvc *friendinfo.Service, port int, args []string) (http.Handler, error) {
	handlerCh := make(chan http.Handler, 1)
	pb.OnServe().BindFunc(func(e *core.ServeEvent) error {
		e.Server.Addr = adminHostPort(port)
		e.Listener = newMemListener()
		e.InstallerFunc = installInitialSuperuser
		registerPairRoutes(e.Router, pairSvc)
		registerFriendRoutes(e.Router, friendSvc)
		registerVersionRoute(e.Router)
		registerKeypairRoute(e.Router)
		if err := e.Next(); err != nil {
			return err
		}
		if err := waitInitialSuperuser(e.App, 10*time.Second); err != nil {
			return err
		}
		handlerCh <- e.Server.Handler
		return nil
	})

	if len(args) == 0 {
		args = []string{"serve"}
	}
	pb.RootCmd.SetArgs(args)

	done := make(chan error, 1)
	go func() {
		done <- pb.Start()
	}()

	select {
	case handler := <-handlerCh:
		return handler, nil
	case err := <-done:
		if err == nil {
			err = errors.New("服务提前退出")
		}
		return nil, fmt.Errorf("PocketBase 启动失败: %w", err)
	case <-time.After(60 * time.Second):
		return nil, errors.New("等待 PocketBase 启动超时")
	}
}

func registerPairRoutes(r *router.Router[*core.RequestEvent], svc *pair.Service) {
	if svc == nil {
		return
	}
	r.POST("/api/welocal/pair/join", func(e *core.RequestEvent) error {
		svc.ServeJoin(e.Response, e.Request)
		return nil
	})
}

func registerFriendRoutes(r *router.Router[*core.RequestEvent], svc *friendinfo.Service) {
	if svc == nil {
		return
	}
	r.GET("/api/welocal/friends/status", func(e *core.RequestEvent) error {
		svc.ServeStatuses(e.Response, e.Request)
		return nil
	})
	r.GET("/api/welocal/friends/{id}/services", func(e *core.RequestEvent) error {
		svc.ServeServices(e.Response, e.Request)
		return nil
	})
}

func registerVersionRoute(r *router.Router[*core.RequestEvent]) {
	r.GET("/api/welocal/version", func(e *core.RequestEvent) error {
		return e.JSON(http.StatusOK, map[string]string{"version": appVersion()})
	})
}

func registerKeypairRoute(r *router.Router[*core.RequestEvent]) {
	r.POST("/api/welocal/keypair", func(e *core.RequestEvent) error {
		priv, pub, err := store.GenerateIdentityKeyPair()
		if err != nil {
			return e.InternalServerError("生成密钥对失败", err)
		}
		return e.JSON(http.StatusOK, map[string]string{
			"identity_private": priv,
			"identity_public":  pub,
		})
	})
}

// installInitialSuperuser is PocketBase's InstallerFunc. It runs only when no
// real superuser exists yet and creates the we-local admin account.
func installInitialSuperuser(app core.App, _ *core.Record, _ string) error {
	col, err := app.FindCachedCollectionByNameOrId(core.CollectionNameSuperusers)
	if err != nil {
		return err
	}
	if _, err := app.FindAuthRecordByEmail(col, initialSuperuserEmail); err == nil {
		return nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	rec := core.NewRecord(col)
	rec.SetEmail(initialSuperuserEmail)
	rec.SetPassword(initialSuperuserPassword)
	if err := app.Save(rec); err != nil {
		if _, findErr := app.FindAuthRecordByEmail(col, initialSuperuserEmail); findErr == nil {
			return nil
		}
		return err
	}
	return nil
}

func waitInitialSuperuser(app core.App, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		rec, err := findInitialSuperuser(app)
		if err == nil && rec != nil {
			return nil
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("查询初始 superuser 失败: %w", err)
		}
		if time.Now().After(deadline) {
			return errors.New("等待初始 superuser 创建超时")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func findInitialSuperuser(app core.App) (*core.Record, error) {
	rec, err := app.FindAuthRecordByEmail(core.CollectionNameSuperusers, initialSuperuserEmail)
	if err == nil {
		return rec, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	records, err := app.FindAllRecords(core.CollectionNameSuperusers)
	if err != nil {
		return nil, err
	}
	for _, r := range records {
		if r.Email() != core.DefaultInstallerEmail {
			return r, nil
		}
	}
	return nil, sql.ErrNoRows
}

func newWebHandler() (http.Handler, error) {
	buildFS, err := fs.Sub(web.Files, "build")
	if err != nil {
		return nil, fmt.Errorf("读取前端嵌入资源失败: %w", err)
	}
	return newStaticWebHandler(buildFS), nil
}

// newStaticWebHandler serves the SvelteKit static build and falls back to
// 200.html for dynamic page paths (e.g. /friends/<alias>/services/).
func newStaticWebHandler(buildFS fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(buildFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.Method != http.MethodGet && r.Method != http.MethodHead) || staticFileExists(buildFS, r.URL.Path) {
			fileServer.ServeHTTP(w, r)
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/") && path.Ext(r.URL.Path) != "" {
			http.NotFound(w, r)
			return
		}
		fallback, err := fs.ReadFile(buildFS, "200.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(fallback)
	})
}

func staticFileExists(buildFS fs.FS, urlPath string) bool {
	cleaned := path.Clean("/" + urlPath)
	if cleaned == "/" {
		cleaned = "/index.html"
	} else if strings.HasSuffix(urlPath, "/") {
		cleaned = path.Join(cleaned, "index.html")
	}
	info, err := fs.Stat(buildFS, strings.TrimPrefix(cleaned, "/"))
	return err == nil && !info.IsDir()
}

type emptyNodeConfig struct{}

func (emptyNodeConfig) Domain() string                    { return "we.localhost" }
func (emptyNodeConfig) Profiles() map[string]sdk.Profile  { return nil }
func (emptyNodeConfig) DefaultProfile() string            { return "" }
func (emptyNodeConfig) Peers() []sdk.PeerConfig           { return nil }
func (emptyNodeConfig) Device() (*sdk.DeviceConfig, bool) { return nil, false }

type tunnelDoer interface {
	Do(*http.Request) (*http.Response, error)
}

func newTunnelHandler(node tunnelDoer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		outURL := *r.URL
		outReq := r.Clone(r.Context())
		outReq.URL = &outURL
		outReq.RequestURI = ""

		host, port := splitHostport(r.Host)
		if host == "" {
			writeJSONError(w, http.StatusNotFound, "invalid_host", "无效的 Host")
			return
		}
		if strings.HasSuffix(host, ".we.localhost") && strings.Count(host, ".") == 2 {
			host = "home." + host
		}
		if port != "" {
			outReq.URL.Host = net.JoinHostPort(host, port)
		} else {
			outReq.URL.Host = host
		}
		outReq.URL.Scheme = "http"
		outReq.Host = outReq.URL.Host

		resp, err := node.Do(outReq)
		if err != nil {
			if errors.Is(err, sdk.ErrPeerNotConnected) {
				writeJSONError(w, http.StatusBadGateway, "friend_offline", "好友未连接")
				return
			}
			writeJSONError(w, http.StatusBadGateway, "tunnel_unavailable", err.Error())
			return
		}
		defer resp.Body.Close()

		for k, values := range resp.Header {
			if isHopByHopHeader(k) {
				continue
			}
			for _, v := range values {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	})
}

func splitHostport(raw string) (string, string) {
	host, port, err := net.SplitHostPort(raw)
	if err != nil {
		host = raw
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	return host, port
}

func isHopByHopHeader(key string) bool {
	switch http.CanonicalHeaderKey(key) {
	case "Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization",
		"Te", "Trailer", "Transfer-Encoding", "Upgrade":
		return true
	}
	return false
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `{"error":{"code":%q,"message":%q}}`, code, message)
}

// memListener is a zero-port net.Listener used to satisfy PocketBase's
// apis.Serve lifecycle while Caddy calls the captured HTTP handler in-process.
type memListener struct {
	closed chan struct{}
	once   sync.Once
}

func newMemListener() *memListener {
	return &memListener{closed: make(chan struct{})}
}

func (l *memListener) Accept() (net.Conn, error) {
	<-l.closed
	return nil, net.ErrClosed
}

func (l *memListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func (l *memListener) Addr() net.Addr { return memAddr{} }

type memAddr struct{}

func (memAddr) Network() string { return "mem" }
func (memAddr) String() string  { return "mem" }
