package store

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	core.AppMigrations.Register(migrateFriendPingIntervalRemoveUp, migrateFriendPingIntervalRemoveDown, "1797740000_friend_ping_interval_remove.go")
}

func migrateFriendPingIntervalRemoveUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	if col.Fields.GetByName("ping_interval") == nil {
		return nil
	}
	col.Fields.RemoveByName("ping_interval")
	if err := app.Save(col); err != nil {
		return fmt.Errorf("移除 friends.ping_interval 失败: %w", err)
	}
	return nil
}

func migrateFriendPingIntervalRemoveDown(app core.App) error {
	return nil
}
