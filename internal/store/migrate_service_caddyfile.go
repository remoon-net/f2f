package store

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	core.AppMigrations.Register(migrateServiceCaddyfileUp, migrateServiceCaddyfileDown, "1797670000_services_caddyfile.go")
}

func migrateServiceCaddyfileUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId(servicesCollection)
	if err != nil {
		return err
	}
	if _, ok := col.Fields.GetByName("caddyfile").(*core.TextField); !ok {
		col.Fields.Add(&core.TextField{Name: "caddyfile", Max: serviceCaddyfileMax})
	}
	upstream, ok := col.Fields.GetByName("upstream").(*core.TextField)
	if !ok {
		return fmt.Errorf("services.upstream 字段类型错误")
	}
	upstream.Required = false
	if err := app.Save(col); err != nil {
		return fmt.Errorf("更新 services 集合失败: %w", err)
	}
	return nil
}

func migrateServiceCaddyfileDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId(servicesCollection)
	if err != nil {
		return err
	}
	col.Fields.RemoveByName("caddyfile")
	upstream, ok := col.Fields.GetByName("upstream").(*core.TextField)
	if ok {
		upstream.Required = true
	}
	return app.Save(col)
}
