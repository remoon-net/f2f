package store

import (
	"fmt"
	"slices"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	core.AppMigrations.Register(
		migrateFriendRegenerateCodeUp,
		migrateFriendRegenerateCodeDown,
		"1797720000_friends_regenerate_code_action.go",
	)
}

func migrateFriendRegenerateCodeUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	field, ok := col.Fields.GetByName("do_action").(*core.SelectField)
	if !ok {
		return fmt.Errorf("friends.do_action 字段类型错误")
	}
	if !slices.Contains(field.Values, actionRegenerateCode) {
		field.Values = append(field.Values, actionRegenerateCode)
	}
	if err := app.Save(col); err != nil {
		return fmt.Errorf("更新 friends.do_action 失败: %w", err)
	}
	return nil
}

func migrateFriendRegenerateCodeDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	field, ok := col.Fields.GetByName("do_action").(*core.SelectField)
	if !ok {
		return nil
	}
	values := make([]string, 0, len(field.Values))
	for _, value := range field.Values {
		if value != actionRegenerateCode {
			values = append(values, value)
		}
	}
	field.Values = values
	if err := app.Save(col); err != nil {
		return fmt.Errorf("回滚 friends.do_action 失败: %w", err)
	}
	return nil
}
