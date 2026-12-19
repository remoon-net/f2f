package mobileui

import (
	"fmt"
	"regexp"
	"strings"

	"remoon.net/well-net/internal/store"
	"remoon.net/well-net/internal/userprefs"
)

// EntryKind tells which section an entry belongs to.
type EntryKind string

const (
	KindAdmin   EntryKind = "admin"
	KindHome    EntryKind = "home"
	KindFriend  EntryKind = "friend"
	KindService EntryKind = "service"
)

// Entry is one tappable link on the mobile home screen.
type Entry struct {
	Key      string
	Kind     EntryKind
	Title    string
	Subtitle string
	URL      string
}

// pairingAliasPattern matches placeholder aliases created while a pairing
// invite is pending; they are hidden from the entry list until paired.
var pairingAliasPattern = regexp.MustCompile(`^pair-[0-9a-f]{16}$`)

// IsPendingPairingFriend reports whether f is an unfinished pairing
// placeholder (no PSK yet and a generated alias).
func IsPendingPairingFriend(f store.Friend) bool {
	return f.PSK == "" && pairingAliasPattern.MatchString(f.Alias)
}

// VisibleFriends returns the enabled friends worth showing: pairing
// placeholders are skipped.
func VisibleFriends(friends []store.Friend) []store.Friend {
	out := make([]store.Friend, 0, len(friends))
	for _, f := range friends {
		if !f.Enabled || IsPendingPairingFriend(f) {
			continue
		}
		out = append(out, f)
	}
	return out
}

// VisibleServices returns the enabled services except the special "@"
// homepage proxy.
func VisibleServices(services []store.Service) []store.Service {
	out := make([]store.Service, 0, len(services))
	for _, svc := range services {
		if !svc.Enabled || svc.Name == "@" {
			continue
		}
		out = append(out, svc)
	}
	return out
}

// BuildEntries turns store records into the mobile entry list: local
// management links first, then enabled friends' homepages and enabled
// services. port is the local service port; invalid values fall back to
// the default port.
func BuildEntries(friends []store.Friend, services []store.Service, port int) []Entry {
	if userprefs.ValidatePort(port) != nil {
		port = userprefs.DefaultPort
	}
	entries := []Entry{
		{Key: "admin", Kind: KindAdmin, Title: "管理页", Subtitle: "well-net.localhost", URL: fmt.Sprintf("http://well-net.localhost:%d", port)},
		{Key: "home", Kind: KindHome, Title: "我的主页", Subtitle: "well.localhost", URL: fmt.Sprintf("http://well.localhost:%d", port)},
	}
	for _, f := range VisibleFriends(friends) {
		title := strings.TrimSpace(f.DisplayName)
		if title == "" {
			title = f.Alias
		}
		entries = append(entries, Entry{
			Key:      "friend:" + f.Alias,
			Kind:     KindFriend,
			Title:    title,
			Subtitle: fmt.Sprintf("%s.well.localhost", f.Alias),
			URL:      fmt.Sprintf("http://%s.well.localhost:%d", f.Alias, port),
		})
	}
	for _, svc := range VisibleServices(services) {
		title := strings.TrimSpace(svc.Title)
		if title == "" {
			title = svc.Name
		}
		entries = append(entries, Entry{
			Key:      "service:" + svc.Name,
			Kind:     KindService,
			Title:    title,
			Subtitle: fmt.Sprintf("%s.well-net.localhost", svc.Name),
			URL:      fmt.Sprintf("http://%s.well-net.localhost:%d", svc.Name, port),
		})
	}
	return entries
}

// FilterKind returns the entries of one kind, keeping order.
func FilterKind(entries []Entry, kind EntryKind) []Entry {
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}
