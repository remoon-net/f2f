package store

import (
	"encoding/json"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func validateSettingRecord(rec *core.Record) error {
	if !rec.IsNew() && rec.GetString("key") != rec.Original().GetString("key") {
		return validation.Errors{"key": validation.NewError("validation_key_readonly", "key 不可修改")}
	}

	raw := rec.GetString("value")
	var err error
	switch rec.GetString("key") {
	case settingKeyName:
		err = validateStringSetting(raw, 100)
	case settingKeyProfile:
		err = validateProfileSetting(raw)
	case settingKeyStunURLs:
		err = validateStringArraySetting(raw)
	case settingKeyLocalListen:
		err = validateBoolSetting(raw)
	}
	if err != nil {
		return validation.Errors{"value": err}
	}
	return nil
}

func validateBoolSetting(raw string) error {
	switch strings.TrimSpace(raw) {
	case "true", "false":
		return nil
	default:
		return validation.NewError("validation_invalid_boolean", "value 必须为布尔值")
	}
}

func validateStringSetting(raw string, max int) error {
	s, err := decodeSettingString(raw)
	if err != nil {
		return err
	}
	if utf8.RuneCountInString(s) > max {
		return validation.NewError("validation_max_text_constraint", "长度不能超过 "+strconv.Itoa(max))
	}
	return nil
}

func validateProfileSetting(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return validation.NewError("validation_invalid_format", "profile 必须为字符串字段对象")
	}
	var profile map[string]string
	if err := json.Unmarshal([]byte(trimmed), &profile); err != nil {
		return validation.NewError("validation_invalid_format", "profile 必须为字符串字段对象")
	}
	for _, limit := range []struct {
		field string
		max   int
	}{
		{"title", 200},
		{"bio", 2000},
		{"avatar", 2000},
	} {
		if v, ok := profile[limit.field]; ok && utf8.RuneCountInString(v) > limit.max {
			return validation.NewError("validation_max_text_constraint", "profile."+limit.field+" 长度不能超过 "+strconv.Itoa(limit.max))
		}
	}
	return nil
}

func validateStringArraySetting(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return validation.NewError("validation_invalid_format", "value 必须为字符串数组")
	}
	var items []string
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return validation.NewError("validation_invalid_format", "value 必须为字符串数组")
	}
	return nil
}

func decodeSettingString(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) < 2 || trimmed[0] != '"' {
		return "", validation.NewError("validation_invalid_string", "value 必须为字符串")
	}
	var s string
	if err := json.Unmarshal([]byte(trimmed), &s); err != nil {
		return "", validation.NewError("validation_invalid_string", "value 必须为字符串")
	}
	return s, nil
}

func validateLinkerRecord(rec *core.Record) error {
	raw := rec.GetString("linker")
	if raw == "" {
		return nil
	}
	invalid := validation.NewError("validation_invalid_linker_url", "linker 必须为 ws://、wss://、http://、https:// 或 ssh:// 链接")
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return validation.Errors{"linker": invalid}
	}
	switch u.Scheme {
	case "ws", "wss", "http", "https":
		return nil
	case "ssh":
		if err := validateSSHLinkerURL(u); err != nil {
			return validation.Errors{"linker": err}
		}
		return nil
	default:
		return validation.Errors{"linker": invalid}
	}
}

func validateSSHLinkerURL(u *url.URL) error {
	invalid := validation.NewError("validation_invalid_linker_url", "ssh linker 格式必须为 ssh://user:pass@sshd.host:22/80/127.0.0.1")
	if u.User == nil || u.User.Username() == "" {
		return invalid
	}
	if pass, ok := u.User.Password(); !ok || pass == "" {
		return invalid
	}
	if u.Hostname() == "" {
		return invalid
	}
	if port := u.Port(); port != "" {
		if err := validatePort(port); err != nil {
			return invalid
		}
	}
	segments := []string{}
	if trimmed := strings.Trim(u.Path, "/"); trimmed != "" {
		segments = strings.Split(trimmed, "/")
	}
	if len(segments) > 2 {
		return invalid
	}
	if len(segments) >= 1 && segments[0] != "" {
		if err := validatePort(segments[0]); err != nil {
			return invalid
		}
	}
	if len(segments) == 2 {
		if segments[1] == "" || strings.ContainsFunc(segments[1], func(r rune) bool {
			return unicode.IsSpace(r) || unicode.IsControl(r)
		}) {
			return invalid
		}
	}
	return nil
}

func validatePort(raw string) error {
	p, err := strconv.Atoi(raw)
	if err != nil || p < 1 || p > 65535 {
		return validation.NewError("validation_invalid_port", "端口必须在 1-65535 之间")
	}
	return nil
}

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

func validateCaddyfileSnippet(raw string) error {
	if strings.ContainsRune(raw, 0) {
		return validation.NewError("validation_invalid_caddyfile", "caddyfile 不能包含空字符")
	}
	if utf8.RuneCountInString(raw) > serviceCaddyfileMax {
		return validation.NewError("validation_max_text_constraint", "caddyfile 长度不能超过 "+strconv.Itoa(serviceCaddyfileMax))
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
