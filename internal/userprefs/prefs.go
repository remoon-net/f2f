// Package userprefs keeps user-level app settings in MyGo's preferences
// store (preferences.json under PathUserData), outside PocketBase.
package userprefs

import (
	"errors"

	"github.com/egoist/mygo/plugins/preferences"
)

const (
	DefaultPort = 7799

	keyPort      = "port"
	keyAutoStart = "autoStart"
)

func ValidatePort(port int) error {
	if port < 1 || port > 65535 {
		return errors.New("端口必须在 1-65535 之间")
	}
	return nil
}

// Port returns the configured local service port, or DefaultPort when it
// is unset or invalid.
func Port() int {
	var port int
	if preferences.Get(keyPort, &port) && ValidatePort(port) == nil {
		return port
	}
	return DefaultPort
}

func SetPort(port int) error {
	if err := ValidatePort(port); err != nil {
		return err
	}
	return preferences.Set(keyPort, port)
}

// AutoStart reports whether the local service starts with the app. It
// defaults to true when unset.
func AutoStart() bool {
	auto := true
	preferences.Get(keyAutoStart, &auto)
	return auto
}

func SetAutoStart(auto bool) error {
	return preferences.Set(keyAutoStart, auto)
}
