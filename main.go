package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"

	"remoon.net/well-f2f/relay"
	"remoon.net/well-f2f/sdk"
	"remoon.net/well-net/internal/caddymod"
	"remoon.net/well-net/web"
)

const (
	adminHostPort = "well-net.localhost:7799"
	adminURL      = "http://" + adminHostPort
)

//go:embed Caddyfile
var caddyfile []byte

//go:embed assets/tray.png
var trayIcon []byte

var tray *mygo.Tray

func main() {
	if err := run(); err != nil {
		log.Printf("well-net: %v", err)
		os.Exit(1)
	}
}

func run() error {
	_, pbHandler, err := startPocketBase()
	if err != nil {
		return err
	}

	webHandler, err := newWebHandler()
	if err != nil {
		return err
	}

	node, err := sdk.NewNode(skeletonNodeConfig{})
	if err != nil {
		return fmt.Errorf("启动隧道节点失败: %w", err)
	}
	defer node.Close()

	caddymod.SetRuntime(&caddymod.Runtime{
		PB:     pbHandler,
		Web:    webHandler,
		Tunnel: newTunnelHandler(node),
		Info: caddymod.HomeInfo{
			Node:    "skeleton",
			Name:    "well-net",
			Profile: caddymod.Profile{Title: "well-net", Bio: "well-f2f 桌面前端"},
		},
	})

	if err := caddymod.LoadCaddyfile(caddyfile); err != nil {
		return err
	}
	defer func() {
		if err := caddymod.Stop(); err != nil {
			log.Printf("停止 Caddy 失败: %v", err)
		}
	}()

	setupTray()
	if err := mygo.App.Run(); err != nil {
		return fmt.Errorf("运行桌面事件循环失败: %w", err)
	}
	return nil
}

func startPocketBase() (*pocketbase.PocketBase, http.Handler, error) {
	pb := pocketbase.NewWithConfig(pocketbase.Config{HideStartBanner: true})

	handlerCh := make(chan http.Handler, 1)
	pb.OnServe().BindFunc(func(e *core.ServeEvent) error {
		e.Server.Addr = adminHostPort
		e.Listener = newMemListener()
		if err := e.Next(); err != nil {
			return err
		}
		handlerCh <- e.Server.Handler
		return nil
	})

	if len(os.Args) == 1 {
		pb.RootCmd.SetArgs([]string{"serve"})
	}

	done := make(chan error, 1)
	go func() {
		done <- pb.Start()
	}()

	select {
	case handler := <-handlerCh:
		return pb, handler, nil
	case err := <-done:
		if err == nil {
			err = errors.New("服务提前退出")
		}
		return nil, nil, fmt.Errorf("PocketBase 启动失败: %w", err)
	case <-time.After(60 * time.Second):
		return nil, nil, errors.New("等待 PocketBase 启动超时")
	}
}

func newWebHandler() (http.Handler, error) {
	buildFS, err := fs.Sub(web.Files, "build")
	if err != nil {
		return nil, fmt.Errorf("读取前端嵌入资源失败: %w", err)
	}
	return http.FileServer(http.FS(buildFS)), nil
}

type skeletonNodeConfig struct{}

func (skeletonNodeConfig) Direct() relay.DirectConfig { return relay.DirectConfig{} }
func (skeletonNodeConfig) Peers() []sdk.PeerConfig    { return nil }
func (skeletonNodeConfig) Device() (*sdk.DeviceConfig, bool) {
	return nil, false
}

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
		if strings.HasSuffix(host, ".well.localhost") && strings.Count(host, ".") == 2 {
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

func setupTray() {
	mygo.App.SetName("well-net")
	mygo.App.WhenReady(func() {
		t, err := mygo.NewTray(mygo.TrayOptions{
			Icon:           trayIcon,
			IconIsTemplate: true,
			ToolTip:        "well-net",
		})
		if err != nil {
			log.Printf("托盘初始化失败: %v", err)
			return
		}
		tray = t
		t.OnClick(func() {
			go func() {
				if err := mygo.Shell.OpenExternal(adminURL); err != nil {
					log.Printf("打开管理页失败: %v", err)
				}
			}()
		})
	})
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
