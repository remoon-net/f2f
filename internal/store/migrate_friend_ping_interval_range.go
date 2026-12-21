package store

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	core.AppMigrations.Register(migrateFriendPingIntervalRangeUp, migrateFriendPingIntervalRangeDown, "1797730000_friend_ping_interval_range.go")
}

func migrateFriendPingIntervalRangeUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	field, ok := col.Fields.GetByName("ping_interval").(*core.NumberField)
	if !ok {
		return fmt.Errorf("friends.ping_interval 字段类型错误")
	}
	max := 120.0
	field.Max = &max
	if err := app.Save(col); err != nil {
		return fmt.Errorf("更新 friends.ping_interval 范围失败: %w", err)
	}
	return nil
}

func migrateFriendPingIntervalRangeDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	field, ok := col.Fields.GetByName("ping_interval").(*core.NumberField)
	if !ok {
		return nil
	}
	max := 86400.0
	field.Max = &max
	return app.Save(col)
}
