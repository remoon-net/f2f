package store

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	core.AppMigrations.Register(migratePeerPublicOptionalUp, migratePeerPublicOptionalDown, "1797660000_friends_peer_public_optional.go")
}

func migratePeerPublicOptionalUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	field, ok := col.Fields.GetByName("peer_public").(*core.TextField)
	if !ok {
		return fmt.Errorf("friends.peer_public 字段类型错误")
	}
	field.Required = false
	if err := app.Save(col); err != nil {
		return fmt.Errorf("更新 friends.peer_public 失败: %w", err)
	}
	return nil
}

func migratePeerPublicOptionalDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	field, ok := col.Fields.GetByName("peer_public").(*core.TextField)
	if !ok {
		return nil
	}
	field.Required = true
	return app.Save(col)
}
