package store

import (
	"fmt"
	"sort"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const (
	defaultProfileName        = "默认"
	profileAllowedServicesMax = 200
)

type PolicyProfile struct {
	ID              string
	Name            string
	DirectPolicy    string
	AllowedServices []string
	IsDefault       bool
}

func (s *Store) ListProfiles() ([]PolicyProfile, error) {
	records, err := s.app.FindAllRecords(profilesCollection)
	if err != nil {
		return nil, err
	}
	serviceRecords, err := s.app.FindAllRecords(servicesCollection)
	if err != nil {
		return nil, err
	}
	serviceNames := make(map[string]string, len(serviceRecords))
	for _, rec := range serviceRecords {
		serviceNames[rec.Id] = rec.GetString("name")
	}
	profiles := make([]PolicyProfile, 0, len(records))
	for _, rec := range records {
		allowed := make([]string, 0)
		for _, id := range rec.GetStringSlice("allowed_services") {
			if name, ok := serviceNames[id]; ok {
				allowed = append(allowed, name)
			}
		}
		sort.Strings(allowed)
		profiles = append(profiles, PolicyProfile{
			ID:              rec.Id,
			Name:            rec.GetString("name"),
			DirectPolicy:    rec.GetString("direct_policy"),
			AllowedServices: allowed,
			IsDefault:       rec.GetBool("is_default"),
		})
	}
	sort.Slice(profiles, func(i, j int) bool { return profiles[i].Name < profiles[j].Name })
	return profiles, nil
}

func directPolicyProfileName(policy string) string {
	switch policy {
	case DirectPolicyRelayOnly:
		return "仅 WS 中继"
	case DirectPolicyDirectOnly:
		return "仅 WebRTC 直连"
	default:
		return defaultProfileName
	}
}

func ensureProfilesCollection(app core.App) (*core.Collection, error) {
	if col, err := app.FindCollectionByNameOrId(profilesCollection); err == nil {
		changed := false
		if col.Fields.GetByName("name") == nil {
			col.Fields.Add(&core.TextField{Name: "name", Required: true, Min: 1, Max: 100})
			changed = true
		}
		if col.Fields.GetByName("direct_policy") == nil {
			col.Fields.Add(&core.SelectField{Name: "direct_policy", Values: friendDirectPolicyValues})
			changed = true
		}
		if col.Fields.GetByName("is_default") == nil {
			col.Fields.Add(&core.BoolField{Name: "is_default"})
			changed = true
		}
		if changed {
			if err := app.Save(col); err != nil {
				return nil, fmt.Errorf("更新 profiles 集合失败: %w", err)
			}
		}
		return col, nil
	}

	profiles := core.NewBaseCollection(profilesCollection)
	profiles.Fields.Add(
		&core.TextField{Name: "name", Required: true, Min: 1, Max: 100},
		&core.SelectField{Name: "direct_policy", Values: friendDirectPolicyValues},
		&core.BoolField{Name: "is_default"},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	profiles.AddIndex("idx_profiles_name", true, "name", "")
	if err := app.Save(profiles); err != nil {
		return nil, fmt.Errorf("创建 profiles 集合失败: %w", err)
	}
	return profiles, nil
}

func ensureDefaultProfile(app core.App) (*core.Record, error) {
	records, err := app.FindAllRecords(profilesCollection)
	if err != nil {
		return nil, err
	}
	for _, rec := range records {
		if rec.GetBool("is_default") {
			return rec, nil
		}
	}
	col, err := app.FindCollectionByNameOrId(profilesCollection)
	if err != nil {
		return nil, err
	}
	rec := core.NewRecord(col)
	rec.Set("name", uniqueProfileName(records, defaultProfileName))
	rec.Set("direct_policy", DirectPolicyAuto)
	rec.Set("is_default", true)
	if col.Fields.GetByName("allowed_services") != nil {
		if home, err := app.FindFirstRecordByData(servicesCollection, "name", homeServiceName); err == nil {
			rec.Set("allowed_services", []string{home.Id})
		}
	}
	if err := app.Save(rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func uniqueProfileName(existing []*core.Record, base string) string {
	used := make(map[string]struct{}, len(existing))
	for _, rec := range existing {
		used[rec.GetString("name")] = struct{}{}
	}
	if _, ok := used[base]; !ok {
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s %d", base, i)
		if _, ok := used[candidate]; !ok {
			return candidate
		}
	}
}
