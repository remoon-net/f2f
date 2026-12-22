package store

import (
	"database/sql"
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const (
	settingsCollection = "settings"
	friendsCollection  = "friends"
	servicesCollection = "services"
	linkersCollection  = "linkers"
	profilesCollection = "profiles"

	CollectionSettings = settingsCollection
	CollectionFriends  = friendsCollection
	CollectionServices = servicesCollection
	CollectionLinkers  = linkersCollection
	CollectionProfiles = profilesCollection

	labelPattern       = `^[a-z0-9-]{1,32}$`
	serviceNamePattern = `^(@|[a-z0-9-]{1,32})$`
	hex32Pattern       = `^[0-9a-f]{64}$`

	serviceCaddyfileMax = 8192
)

func init() {
	core.AppMigrations.Register(migrateUp, migrateDown, "1797650000_create_well_net_collections.go")
}

func migrateUp(app core.App) error {
	if err := createSettingsKVCollection(app); err != nil {
		return err
	}

	friends := core.NewBaseCollection(friendsCollection)
	friends.Fields.Add(
		&core.TextField{Name: "alias", Required: true, Min: 1, Max: 32, Pattern: labelPattern},
		&core.TextField{Name: "display_name", Max: 100},
		&core.TextField{Name: "identity_private", Required: true, Min: 64, Max: 64, Pattern: hex32Pattern, Hidden: true},
		&core.TextField{Name: "identity_public", Required: true, Min: 64, Max: 64, Pattern: hex32Pattern},
		&core.TextField{Name: "peer_public", Required: true, Min: 64, Max: 64, Pattern: hex32Pattern},
		&core.TextField{Name: "psk", Max: 64, Pattern: hex32Pattern, Hidden: true},
		&core.TextField{Name: "pairing_code", Max: 128},
		&core.BoolField{Name: "has_psk"},
		&core.JSONField{Name: "whip_urls"},
		&core.BoolField{Name: "enabled"},
		&core.SelectField{Name: "do_action", Values: []string{actionReconnect, actionDisconnect, actionRegenerateCode}},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	friends.AddIndex("idx_friends_alias", true, "alias", "")
	if err := app.Save(friends); err != nil {
		return fmt.Errorf("创建 friends 集合失败: %w", err)
	}

	services := core.NewBaseCollection(servicesCollection)
	services.Fields.Add(
		&core.TextField{Name: "name", Required: true, Min: 1, Max: 32, Pattern: serviceNamePattern},
		&core.TextField{Name: "title", Max: 100},
		&core.TextField{Name: "description", Max: 2000},
		&core.TextField{Name: "upstream", Max: 500},
		&core.TextField{Name: "caddyfile", Max: serviceCaddyfileMax},
		&core.BoolField{Name: "enabled"},
		&core.SelectField{Name: "do_action", Values: []string{actionReload}},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	services.AddIndex("idx_services_name", true, "name", "")
	if err := app.Save(services); err != nil {
		return fmt.Errorf("创建 services 集合失败: %w", err)
	}

	linkers := core.NewBaseCollection(linkersCollection)
	linkers.Fields.Add(
		&core.TextField{Name: "name", Max: 100, Presentable: true},
		&core.BoolField{Name: "disabled"},
		&core.TextField{Name: "status", Max: 64},
		&core.URLField{Name: "linker", Required: true},
		&core.URLField{Name: "whip"},
		&core.SelectField{Name: "do_action", Values: []string{actionReconnect, actionDisconnect}},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	if err := app.Save(linkers); err != nil {
		return fmt.Errorf("创建 linkers 集合失败: %w", err)
	}

	if _, err := ensureSettingsRecords(app); err != nil {
		return fmt.Errorf("初始化 settings 失败: %w", err)
	}
	return nil
}

func createSettingsKVCollection(app core.App) error {
	settings := core.NewBaseCollection(settingsCollection)
	settings.Fields.Add(
		&core.TextField{Name: "key", Required: true, Max: 64},
		&core.JSONField{Name: "value"},
		&core.AutodateField{Name: "created", OnCreate: true},
		&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
	)
	settings.AddIndex("idx_settings_key", true, "key", "")
	if err := app.Save(settings); err != nil {
		return fmt.Errorf("创建 settings 集合失败: %w", err)
	}
	return nil
}

func migrateDown(app core.App) error {
	for _, name := range []string{servicesCollection, friendsCollection, settingsCollection, linkersCollection, profilesCollection} {
		col, err := app.FindCollectionByNameOrId(name)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			return err
		}
		if err := app.Delete(col); err != nil {
			return err
		}
	}
	return nil
}
