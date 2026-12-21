package store

import (
	"database/sql"
	"errors"
	"fmt"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

func init() {
	core.AppMigrations.Register(migrateProfilesUp, migrateProfilesDown, "1797690000_profiles.go")
}

func migrateProfilesUp(app core.App) error {
	profiles, err := ensureProfilesCollection(app)
	if err != nil {
		return err
	}
	defaultProfile, err := ensureDefaultProfile(app)
	if err != nil {
		return err
	}

	friends, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	if _, ok := friends.Fields.GetByName("profile").(*core.RelationField); !ok {
		friends.Fields.Add(&core.RelationField{
			Name:          "profile",
			CollectionId:  profiles.Id,
			MaxSelect:     1,
			CascadeDelete: false,
		})
		if err := app.Save(friends); err != nil {
			return fmt.Errorf("更新 friends.profile 失败: %w", err)
		}
	}

	friendRecords, err := app.FindAllRecords(friendsCollection)
	if err != nil {
		return err
	}
	profilesByPolicy := map[string]string{DirectPolicyAuto: defaultProfile.Id}
	for _, rec := range friendRecords {
		policy := rec.GetString("direct_policy")
		if policy == "" || policy == DirectPolicyAuto {
			continue
		}
		profileID, ok := profilesByPolicy[policy]
		if !ok {
			profileRec, err := createMigratedProfile(app, policy)
			if err != nil {
				return err
			}
			profileID = profileRec.Id
			profilesByPolicy[policy] = profileID
		}
		rec.Set("profile", profileID)
		if err := app.Save(rec); err != nil {
			return fmt.Errorf("迁移好友 %s 的 direct_policy 失败: %w", rec.GetString("alias"), err)
		}
	}

	if friends.Fields.GetByName("direct_policy") != nil {
		friends.Fields.RemoveByName("direct_policy")
		if err := app.Save(friends); err != nil {
			return fmt.Errorf("移除 friends.direct_policy 失败: %w", err)
		}
	}
	return nil
}

func createMigratedProfile(app core.App, policy string) (*core.Record, error) {
	col, err := app.FindCollectionByNameOrId(profilesCollection)
	if err != nil {
		return nil, err
	}
	existing, err := app.FindAllRecords(profilesCollection)
	if err != nil {
		return nil, err
	}
	rec := core.NewRecord(col)
	rec.Set("name", uniqueProfileName(existing, directPolicyProfileName(policy)))
	rec.Set("direct_policy", policy)
	rec.Set("is_default", false)
	if err := app.Save(rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func migrateProfilesDown(app core.App) error {
	friends, err := app.FindCollectionByNameOrId(friendsCollection)
	if err != nil {
		return err
	}
	if _, ok := friends.Fields.GetByName("direct_policy").(*core.SelectField); !ok {
		friends.Fields.Add(&core.SelectField{Name: "direct_policy", Values: friendDirectPolicyValues})
		if err := app.Save(friends); err != nil {
			return fmt.Errorf("恢复 friends.direct_policy 失败: %w", err)
		}
	}

	profilePolicies := map[string]string{}
	profileRecords, err := app.FindAllRecords(profilesCollection)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	for _, rec := range profileRecords {
		profilePolicies[rec.Id] = rec.GetString("direct_policy")
	}

	friendRecords, err := app.FindAllRecords(friendsCollection)
	if err != nil {
		return err
	}
	for _, rec := range friendRecords {
		policy := profilePolicies[rec.GetString("profile")]
		if policy == "" {
			policy = DirectPolicyAuto
		}
		rec.Set("direct_policy", policy)
		if err := app.Save(rec); err != nil {
			return err
		}
	}

	if friends.Fields.GetByName("profile") != nil {
		friends.Fields.RemoveByName("profile")
		if err := app.Save(friends); err != nil {
			return err
		}
	}
	col, err := app.FindCollectionByNameOrId(profilesCollection)
	if err == nil {
		if err := app.Delete(col); err != nil {
			return err
		}
	}
	return nil
}
