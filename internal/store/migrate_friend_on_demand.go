package store

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	core.AppMigrations.Register(migrateFriendOnDemandUp, migrateFriendOnDemandDown, "1797750000_friend_on_demand.go")
}

func migrateFriendOnDemandUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	added := false
	if _, ok := col.Fields.GetByName("on_demand").(*core.BoolField); !ok {
		col.Fields.Add(&core.BoolField{Name: "on_demand"})
		if err := app.Save(col); err != nil {
			return fmt.Errorf("更新 friends.on_demand 失败: %w", err)
		}
		added = true
	}
	if !added {
		return nil
	}
	records, err := app.FindAllRecords(friendsCollection)
	if err != nil {
		return err
	}
	for _, rec := range records {
		rec.Set("on_demand", true)
		if err := app.Save(rec); err != nil {
			return fmt.Errorf("初始化好友 %s 的 on_demand 失败: %w", rec.GetString("alias"), err)
		}
	}
	return nil
}

func migrateFriendOnDemandDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	if col.Fields.GetByName("on_demand") != nil {
		col.Fields.RemoveByName("on_demand")
		if err := app.Save(col); err != nil {
			return fmt.Errorf("移除 friends.on_demand 失败: %w", err)
		}
	}
	return nil
}
