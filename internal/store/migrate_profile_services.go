package store

import (
	"database/sql"
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	core.AppMigrations.Register(migrateProfileServicesUp, migrateProfileServicesDown, "1797710000_profile_services.go")
}

func migrateProfileServicesUp(app core.App) error {
	servicesCol, err := app.FindCollectionByNameOrId(servicesCollection)
	if err != nil {
		return err
	}
	profilesCol, err := app.FindCollectionByNameOrId(profilesCollection)
	if err != nil {
		return err
	}

	home, err := ensureHomeService(app)
	if err != nil {
		return err
	}

	if _, ok := profilesCol.Fields.GetByName("allowed_services").(*core.RelationField); !ok {
		profilesCol.Fields.Add(&core.RelationField{
			Name:          "allowed_services",
			CollectionId:  servicesCol.Id,
			MaxSelect:     profileAllowedServicesMax,
			CascadeDelete: false,
		})
		if err := app.Save(profilesCol); err != nil {
			return fmt.Errorf("更新 profiles.allowed_services 失败: %w", err)
		}
	}

	records, err := app.FindAllRecords(profilesCollection)
	if err != nil {
		return err
	}
	hasDefault := false
	for _, rec := range records {
		if !rec.GetBool("is_default") {
			continue
		}
		hasDefault = true
		if len(rec.GetStringSlice("allowed_services")) == 0 {
			rec.Set("allowed_services", []string{home.Id})
			if err := app.Save(rec); err != nil {
				return fmt.Errorf("更新默认 profile 允许访问服务失败: %w", err)
			}
		}
		break
	}
	if !hasDefault {
		if _, err := ensureDefaultProfile(app); err != nil {
			return err
		}
	}
	return nil
}

func ensureHomeService(app core.App) (*core.Record, error) {
	rec, err := app.FindFirstRecordByData(servicesCollection, "name", homeServiceName)
	if err == nil {
		return rec, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	col, err := app.FindCollectionByNameOrId(servicesCollection)
	if err != nil {
		return nil, err
	}
	rec = core.NewRecord(col)
	rec.Set("name", homeServiceName)
	rec.Set("title", "主页")
	rec.Set("description", "内置主页服务")
	rec.Set("enabled", true)
	if err := app.Save(rec); err != nil {
		return nil, fmt.Errorf("预置 @ 主页服务失败: %w", err)
	}
	return rec, nil
}

func migrateProfileServicesDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId(profilesCollection)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if col.Fields.GetByName("allowed_services") != nil {
		col.Fields.RemoveByName("allowed_services")
		if err := app.Save(col); err != nil {
			return fmt.Errorf("移除 profiles.allowed_services 失败: %w", err)
		}
	}
	return nil
}
