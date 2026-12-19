package store

import (
	"encoding/json"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pocketbase/pocketbase/core"
)

func validateUpstream(raw string) error {
	if strings.ContainsFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return validation.NewError("validation_invalid_upstream", "upstream 不能包含空白或控制字符")
	}

	if strings.HasPrefix(raw, "unix//") {
		if len(raw) <= len("unix//") {
			return validation.NewError("validation_invalid_upstream", "unix 上游缺少路径")
		}
		return nil
	}

	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
			return validation.NewError("validation_invalid_upstream", "无效的 http 上游地址")
		}
		return validateHostPort(u.Host)
	}

	if strings.Contains(raw, "://") {
		return validation.NewError("validation_invalid_upstream", "仅支持 host:port、http(s)://host:port 或 unix//path")
	}
	return validateHostPort(raw)
}

func validateHostPort(hostport string) error {
	host, port, err := net.SplitHostPort(hostport)
	if err != nil || host == "" {
		return validation.NewError("validation_invalid_upstream", "必须包含 host:port")
	}
	if strings.ContainsAny(host, `/\`) {
		return validation.NewError("validation_invalid_upstream", "无效的主机名")
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return validation.NewError("validation_invalid_upstream", "端口必须在 1-65535 之间")
	}
	return nil
}

func validateStringArrayField(rec *core.Record, field string) error {
	raw := strings.TrimSpace(rec.GetString(field))
	if raw == "" || raw == "null" {
		return nil
	}
	var items []string
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return validation.Errors{
			field: validation.NewError("validation_invalid_format", "必须为字符串数组"),
		}
	}
	return nil
}

func validateProfileField(rec *core.Record) error {
	raw := strings.TrimSpace(rec.GetString("profile"))
	if raw == "" || raw == "null" {
		return nil
	}
	var profile map[string]string
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		return validation.Errors{
			"profile": validation.NewError("validation_invalid_format", "profile 必须为字符串字段对象"),
		}
	}
	return nil
}
