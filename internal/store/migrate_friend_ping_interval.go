package store

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	core.AppMigrations.Register(migrateFriendPingIntervalUp, migrateFriendPingIntervalDown, "1797720000_friend_ping_interval.go")
}

func migrateFriendPingIntervalUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	if _, ok := col.Fields.GetByName("ping_interval").(*core.NumberField); !ok {
		min := 0.0
		max := 86400.0
		col.Fields.Add(&core.NumberField{
			Name:    "ping_interval",
			Min:     &min,
			Max:     &max,
			OnlyInt: true,
		})
		if err := app.Save(col); err != nil {
			return fmt.Errorf("更新 friends.ping_interval 失败: %w", err)
		}
	}
	return nil
}

func migrateFriendPingIntervalDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	if col.Fields.GetByName("ping_interval") != nil {
		col.Fields.RemoveByName("ping_interval")
		if err := app.Save(col); err != nil {
			return fmt.Errorf("移除 friends.ping_interval 失败: %w", err)
		}
	}
	return nil
}
