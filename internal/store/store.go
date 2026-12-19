package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/base32"
	"errors"
	"sort"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

type Profile struct {
	Title  string `json:"title"`
	Bio    string `json:"bio"`
	Avatar string `json:"avatar"`
}

type Settings struct {
	NodeID       string   `json:"node_id"`
	Name         string   `json:"name"`
	Profile      Profile  `json:"profile"`
	LinkURLs     []string `json:"link_urls"`
	StunURLs     []string `json:"stun_urls"`
	HomeUpstream string   `json:"home_upstream"`
}

type Service struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Upstream    string `json:"upstream"`
	Enabled     bool   `json:"enabled"`
}

// Store wires the well-net PocketBase hooks and exposes read helpers for the
// app handlers. CRUD itself goes through PocketBase's built-in REST API.
type Store struct {
	app core.App
}

func New(app core.App) *Store {
	s := &Store{app: app}
	s.registerHooks()
	return s
}

func (s *Store) App() core.App {
	return s.app
}

func (s *Store) EnsureDefaults() error {
	_, err := ensureSettingsRecord(s.app)
	return err
}

func ensureSettingsRecord(app core.App) (*core.Record, error) {
	rec, err := app.FindRecordById(settingsCollection, SettingsRecordID)
	if err == nil {
		return rec, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	col, err := app.FindCollectionByNameOrId(settingsCollection)
	if err != nil {
		return nil, err
	}
	nodeID, err := generateNodeID()
	if err != nil {
		return nil, err
	}

	rec = core.NewRecord(col)
	rec.Id = SettingsRecordID
	rec.Set("node_id", nodeID)
	rec.Set("name", "")
	rec.Set("profile", Profile{})
	rec.Set("link_urls", []string{})
	rec.Set("stun_urls", []string{})
	rec.Set("home_upstream", "")
	if err := app.Save(rec); err != nil {
		if isUniqueConstraintErr(err) {
			return app.FindRecordById(settingsCollection, SettingsRecordID)
		}
		return nil, err
	}
	return rec, nil
}

func generateNodeID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

func (s *Store) GetSettings() (Settings, error) {
	rec, err := ensureSettingsRecord(s.app)
	if err != nil {
		return Settings{}, err
	}
	return settingsFromRecord(rec), nil
}

func (s *Store) ListEnabledServices() ([]Service, error) {
	records, err := s.app.FindAllRecords(servicesCollection)
	if err != nil {
		return nil, err
	}
	services := make([]Service, 0, len(records))
	for _, rec := range records {
		if !rec.GetBool("enabled") {
			continue
		}
		services = append(services, Service{
			Name:        rec.GetString("name"),
			Title:       rec.GetString("title"),
			Description: rec.GetString("description"),
			Upstream:    rec.GetString("upstream"),
			Enabled:     true,
		})
	}
	sort.Slice(services, func(i, j int) bool { return services[i].Name < services[j].Name })
	return services, nil
}

func settingsFromRecord(rec *core.Record) Settings {
	var profile Profile
	_ = rec.UnmarshalJSONField("profile", &profile)
	return Settings{
		NodeID:       rec.GetString("node_id"),
		Name:         rec.GetString("name"),
		Profile:      profile,
		LinkURLs:     getStringList(rec, "link_urls"),
		StunURLs:     getStringList(rec, "stun_urls"),
		HomeUpstream: rec.GetString("home_upstream"),
	}
}

func getStringList(rec *core.Record, field string) []string {
	var out []string
	if err := rec.UnmarshalJSONField(field, &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "unique constraint failed")
}
