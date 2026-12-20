package caddymod

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/reverseproxy"
	_ "github.com/caddyserver/caddy/v2/modules/standard"
)

// ValidateCaddyfile checks that a Caddyfile can be adapted without loading it.
func ValidateCaddyfile(content []byte) error {
	adapter := caddyconfig.GetAdapter("caddyfile")
	if adapter == nil {
		return errors.New("caddyfile adapter 未注册")
	}
	if _, _, err := adapter.Adapt(content, nil); err != nil {
		return fmt.Errorf("解析 Caddyfile 失败: %w", err)
	}
	return nil
}

// LoadCaddyfile adapts a Caddyfile and loads it as the active Caddy config.
func LoadCaddyfile(content []byte) error {
	adapter := caddyconfig.GetAdapter("caddyfile")
	if adapter == nil {
		return errors.New("caddyfile adapter 未注册")
	}
	cfg, warnings, err := adapter.Adapt(content, nil)
	if err != nil {
		return fmt.Errorf("解析 Caddyfile 失败: %w", err)
	}
	for _, w := range warnings {
		slog.Warn("Caddyfile 警告", "file", w.File, "line", w.Line, "message", w.Message)
	}
	if err := caddy.Load(cfg, true); err != nil {
		return fmt.Errorf("加载 Caddy 配置失败: %w", err)
	}
	return nil
}

// Stop stops the embedded Caddy instance.
func Stop() error {
	return caddy.Stop()
}
