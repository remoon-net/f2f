package store

import (
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const (
	DirectPolicyAuto       = "auto"
	DirectPolicyRelayOnly  = "relay_only"
	DirectPolicyDirectOnly = "direct_only"
)

var friendDirectPolicyValues = []string{DirectPolicyAuto, DirectPolicyRelayOnly, DirectPolicyDirectOnly}

func init() {
	core.AppMigrations.Register(migrateFriendDirectPolicyUp, migrateFriendDirectPolicyDown, "1797680000_friends_direct_policy.go")
}

func migrateFriendDirectPolicyUp(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	if _, ok := col.Fields.GetByName("direct_policy").(*core.SelectField); !ok {
		col.Fields.Add(&core.SelectField{Name: "direct_policy", Values: friendDirectPolicyValues})
	}
	if err := app.Save(col); err != nil {
		return fmt.Errorf("更新 friends.direct_policy 失败: %w", err)
	}
	return nil
}

func migrateFriendDirectPolicyDown(app core.App) error {
	col, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	col.Fields.RemoveByName("direct_policy")
	return app.Save(col)
}
