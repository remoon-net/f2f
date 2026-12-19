package store

import (
	"crypto/rand"
	"encoding/base32"
	"sort"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type Profile struct {
	Title  string `json:"title"`
	Bio    string `json:"bio"`
	Avatar string `json:"avatar"`
}

type Settings struct {
	NodeID   string   `json:"node_id"`
	Name     string   `json:"name"`
	Profile  Profile  `json:"profile"`
	StunURLs []string `json:"stun_urls"`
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
	_, err := ensureSettingsRecords(s.app)
	return err
}

const (
	settingKeyNodeID   = "node_id"
	settingKeyName     = "name"
	settingKeyProfile  = "profile"
	settingKeyStunURLs = "stun_urls"

	// homeServiceName is the special services entry that configures the
	// homepage reverse proxy target instead of the built-in wellnet_home.
	homeServiceName = "@"
)

var defaultSettingKeys = []string{
	settingKeyNodeID,
	settingKeyName,
	settingKeyProfile,
	settingKeyStunURLs,
}

func ensureSettingsRecords(app core.App) (map[string]*core.Record, error) {
	return ensureSettingsRecordsWith(app, nil)
}

func ensureSettingsRecordsWith(app core.App, overrides map[string]any) (map[string]*core.Record, error) {
	col, err := app.FindCollectionByNameOrId(settingsCollection)
	if err != nil {
		return nil, err
	}
	existing, err := loadSettingsRecords(app)
	if err != nil {
		return nil, err
	}
	for _, key := range defaultSettingKeys {
		if _, ok := existing[key]; ok {
			continue
		}
		value, ok := overrides[key]
		if !ok {
			if key == settingKeyNodeID {
				nodeID, err := generateNodeID()
				if err != nil {
					return nil, err
				}
				value = nodeID
			} else {
				value = defaultSettingValue(key)
			}
		}
		rec := core.NewRecord(col)
		rec.Set("key", key)
		rec.Set("value", value)
		if err := app.Save(rec); err != nil {
			if !isUniqueConstraintErr(err) {
				return nil, err
			}
			rec, err = app.FindFirstRecordByData(settingsCollection, "key", key)
			if err != nil {
				return nil, err
			}
		}
		existing[key] = rec
	}
	return existing, nil
}

func loadSettingsRecords(app core.App) (map[string]*core.Record, error) {
	records, err := app.FindAllRecords(settingsCollection)
	if err != nil {
		return nil, err
	}
	out := make(map[string]*core.Record, len(records))
	for _, rec := range records {
		out[rec.GetString("key")] = rec
	}
	return out, nil
}

func defaultSettingValue(key string) any {
	switch key {
	case settingKeyName:
		return ""
	case settingKeyProfile:
		return Profile{}
	default:
		return []string{}
	}
}

func generateNodeID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

func (s *Store) GetSettings() (Settings, error) {
	records, err := ensureSettingsRecords(s.app)
	if err != nil {
		return Settings{}, err
	}
	settings := Settings{
		NodeID:   settingRecordString(records[settingKeyNodeID]),
		Name:     settingRecordString(records[settingKeyName]),
		StunURLs: settingRecordStrings(records[settingKeyStunURLs]),
	}
	if rec := records[settingKeyProfile]; rec != nil {
		_ = rec.UnmarshalJSONField("value", &settings.Profile)
	}
	return settings, nil
}

func settingRecordString(rec *core.Record) string {
	if rec == nil {
		return ""
	}
	var s string
	_ = rec.UnmarshalJSONField("value", &s)
	return s
}

func settingRecordStrings(rec *core.Record) []string {
	if rec == nil {
		return []string{}
	}
	var out []string
	if err := rec.UnmarshalJSONField("value", &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

type Linker struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Disabled bool   `json:"disabled"`
	Status   string `json:"status"`
	Linker   string `json:"linker"`
	Whip     string `json:"whip"`
}

func (s *Store) ListLinkers() ([]Linker, error) {
	records, err := s.app.FindAllRecords(linkersCollection)
	if err != nil {
		return nil, err
	}
	linkers := make([]Linker, 0, len(records))
	for _, rec := range records {
		linkers = append(linkers, Linker{
			ID:       rec.Id,
			Name:     rec.GetString("name"),
			Disabled: rec.GetBool("disabled"),
			Status:   rec.GetString("status"),
			Linker:   rec.GetString("linker"),
			Whip:     rec.GetString("whip"),
		})
	}
	sort.Slice(linkers, func(i, j int) bool { return linkers[i].Linker < linkers[j].Linker })
	return linkers, nil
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

func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "unique constraint failed")
}
