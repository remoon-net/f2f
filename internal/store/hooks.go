package store

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const (
	actionReload         = "reload"
	actionReconnect      = "reconnect"
	actionDisconnect     = "disconnect"
	actionRegenerateCode = "regenerate_code"

	ActionReload         = actionReload
	ActionReconnect      = actionReconnect
	ActionDisconnect     = actionDisconnect
	ActionRegenerateCode = actionRegenerateCode
	ActionPair           = "pair"
)

var allowedActions = map[string][]string{
	friendsCollection:  {actionReconnect, actionDisconnect, actionRegenerateCode},
	servicesCollection: {actionReload},
	linkersCollection:  {actionReconnect, actionDisconnect},
}

func (s *Store) registerHooks() {
	app := s.app

	app.OnRecordCreateRequest(friendsCollection).BindFunc(s.handleFriendCreateRequest)
	app.OnRecordCreateRequest(servicesCollection).BindFunc(s.handleServiceCreateRequest)

	for _, collection := range []string{friendsCollection, servicesCollection, linkersCollection} {
		app.OnRecordUpdateRequest(collection).BindFunc(s.handleUpdateRequest)
	}

	app.OnRecordValidate(settingsCollection).BindFunc(s.validateSettingsRecord)
	app.OnRecordValidate(friendsCollection).BindFunc(s.validateFriendRecord)
	app.OnRecordValidate(servicesCollection).BindFunc(s.validateServiceRecord)
	app.OnRecordValidate(profilesCollection).BindFunc(s.validateProfileRecord)
	app.OnRecordValidate(linkersCollection).BindFunc(func(e *core.RecordEvent) error {
		if err := validateLinkerRecord(e.Record); err != nil {
			return err
		}
		return e.Next()
	})

	app.OnRecordCreate(friendsCollection).BindFunc(s.syncFriendBeforeSave)
	app.OnRecordUpdate(friendsCollection).BindFunc(s.syncFriendBeforeSave)
	app.OnRecordCreate(profilesCollection).BindFunc(s.syncProfileBeforeSave)
	app.OnRecordUpdate(profilesCollection).BindFunc(s.syncProfileBeforeSave)
	app.OnRecordDeleteRequest(profilesCollection).BindFunc(s.handleProfileDeleteRequest)

	for _, collection := range []string{settingsCollection, friendsCollection, servicesCollection, linkersCollection, profilesCollection} {
		app.OnRecordAfterCreateSuccess(collection).BindFunc(s.handleRecordChanged)
		app.OnRecordAfterUpdateSuccess(collection).BindFunc(s.handleRecordChanged)
		app.OnRecordAfterDeleteSuccess(collection).BindFunc(s.handleRecordChanged)
	}
}

func (s *Store) handleFriendCreateRequest(e *core.RecordRequestEvent) error {
	priv := e.Record.GetString("identity_private")
	pub := e.Record.GetString("identity_public")
	if priv != "" || pub != "" {
		if !identityKeyPairValid(priv, pub) {
			return validation.Errors{
				"identity_private": validation.NewError("validation_invalid_identity_keypair", "identity_private 与 identity_public 不匹配"),
			}
		}
	} else {
		var err error
		priv, pub, err = generateIdentityKeyPair()
		if err != nil {
			return err
		}
		e.Record.Set("identity_private", priv)
		e.Record.Set("identity_public", pub)
	}
	info, err := e.RequestInfo()
	if err != nil {
		return err
	}
	if _, ok := info.Body["enabled"]; !ok {
		e.Record.Set("enabled", true)
	}
	if _, ok := info.Body["on_demand"]; !ok {
		e.Record.Set("on_demand", true)
	}
	return e.Next()
}

func (s *Store) handleServiceCreateRequest(e *core.RecordRequestEvent) error {
	if err := applyDefaultEnabled(e); err != nil {
		return err
	}
	return e.Next()
}

func applyDefaultEnabled(e *core.RecordRequestEvent) error {
	info, err := e.RequestInfo()
	if err != nil {
		return err
	}
	if _, ok := info.Body["enabled"]; !ok {
		e.Record.Set("enabled", true)
	}
	return nil
}

func (s *Store) handleUpdateRequest(e *core.RecordRequestEvent) error {
	action := e.Record.GetString("do_action")
	if action == "" {
		return e.Next()
	}
	if !slices.Contains(allowedActions[e.Collection.Name], action) {
		// leave the invalid value in place so the select field validation rejects it
		return e.Next()
	}

	e.Record.Set("do_action", "")
	collection := e.Collection.Name
	recordID := e.Record.Id
	if collection == friendsCollection && action == actionDisconnect {
		e.Record.Set("enabled", false)
	}
	if err := s.runAction(collection, action, recordID); err != nil {
		return err
	}
	if err := e.Next(); err != nil {
		return err
	}
	if action == actionRegenerateCode {
		return nil
	}
	return s.emit(Event{Collection: collection, RecordID: recordID, Action: action})
}

func (s *Store) handleRecordChanged(e *core.RecordEvent) error {
	if err := e.Next(); err != nil {
		return err
	}
	return s.emit(Event{Collection: e.Record.Collection().Name, RecordID: e.Record.Id})
}

func (s *Store) syncFriendBeforeSave(e *core.RecordEvent) error {
	if e.Record.IsNew() && (e.Record.GetString("identity_private") == "" || e.Record.GetString("identity_public") == "") {
		priv, pub, err := generateIdentityKeyPair()
		if err != nil {
			return err
		}
		e.Record.Set("identity_private", priv)
		e.Record.Set("identity_public", pub)
	}
	e.Record.Set("has_psk", e.Record.GetString("psk") != "")
	return e.Next()
}

func (s *Store) syncProfileBeforeSave(e *core.RecordEvent) error {
	if e.Record.GetString("direct_policy") == "" {
		e.Record.Set("direct_policy", DirectPolicyAuto)
	}
	return e.Next()
}

func (s *Store) validateProfileRecord(e *core.RecordEvent) error {
	rec := e.Record
	isDefault := rec.GetBool("is_default")
	if isDefault {
		if !rec.IsNew() && !rec.Original().GetBool("is_default") {
			return validation.Errors{
				"is_default": validation.NewError("validation_default_readonly", "不能将其他 profile 设为默认"),
			}
		}
		existing, err := e.App.FindAllRecords(profilesCollection)
		if err != nil {
			return err
		}
		for _, other := range existing {
			if other.Id != rec.Id && other.GetBool("is_default") {
				return validation.Errors{
					"is_default": validation.NewError("validation_default_exists", "默认 profile 已存在"),
				}
			}
		}
	} else if !rec.IsNew() && rec.Original().GetBool("is_default") {
		return validation.Errors{
			"is_default": validation.NewError("validation_default_readonly", "默认 profile 不可取消默认"),
		}
	}
	return e.Next()
}

func (s *Store) handleProfileDeleteRequest(e *core.RecordRequestEvent) error {
	rec := e.Record
	if rec.GetBool("is_default") {
		return e.BadRequestError("默认 profile 不可删除", nil)
	}
	friends, err := e.App.FindAllRecords(friendsCollection)
	if err != nil {
		return err
	}
	count := 0
	for _, friend := range friends {
		if friend.GetString("profile") == rec.Id {
			count++
		}
	}
	if count > 0 {
		return e.BadRequestError(fmt.Sprintf("profile 仍被 %d 位好友引用，无法删除", count), nil)
	}
	return e.Next()
}

func (s *Store) validateSettingsRecord(e *core.RecordEvent) error {
	if err := validateSettingRecord(e.Record); err != nil {
		return err
	}
	return e.Next()
}

func (s *Store) validateFriendRecord(e *core.RecordEvent) error {
	if e.Record.GetString("psk") == "" && e.Record.GetString("pairing_code") == "" {
		return validation.Errors{
			"psk": validation.NewError("validation_required_secret", "psk 与 pairing_code 至少填写一个"),
		}
	}
	if err := validateStringArrayField(e.Record, "whip_urls"); err != nil {
		return err
	}
	return e.Next()
}

func (s *Store) validateServiceRecord(e *core.RecordEvent) error {
	upstream := strings.TrimSpace(e.Record.GetString("upstream"))
	caddyfile := strings.TrimSpace(e.Record.GetString("caddyfile"))
	if upstream == "" && caddyfile == "" && e.Record.GetString("name") != homeServiceName {
		return validation.Errors{
			"upstream": validation.NewError("validation_required_upstream_or_caddyfile", "upstream 与 caddyfile 至少填写一个"),
		}
	}
	if upstream != "" {
		if err := validateUpstream(upstream); err != nil {
			return validation.Errors{"upstream": err}
		}
	}
	if caddyfile != "" {
		if err := validateCaddyfileSnippet(caddyfile); err != nil {
			return validation.Errors{"caddyfile": err}
		}
	}
	if err := s.validateServiceConfig(e.Record); err != nil {
		field := "caddyfile"
		if caddyfile == "" {
			field = "upstream"
		}
		return validation.Errors{
			field: validation.NewError("validation_invalid_caddyfile", err.Error()),
		}
	}
	return e.Next()
}

func (s *Store) validateServiceConfig(rec *core.Record) error {
	s.serviceValidatorMu.RLock()
	validator := s.serviceValidator
	s.serviceValidatorMu.RUnlock()
	if validator == nil {
		return nil
	}
	services, err := s.listServicesForValidation(rec)
	if err != nil {
		return fmt.Errorf("读取服务列表失败: %w", err)
	}
	return validator(services)
}

func generateIdentityKeyPair() (privateHex, publicHex string, err error) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return hex.EncodeToString(key.Bytes()), hex.EncodeToString(key.PublicKey().Bytes()), nil
}

func identityKeyPairValid(privateHex, publicHex string) bool {
	privateBytes, err := hex.DecodeString(privateHex)
	if err != nil {
		return false
	}
	publicBytes, err := hex.DecodeString(publicHex)
	if err != nil {
		return false
	}
	key, err := ecdh.X25519().NewPrivateKey(privateBytes)
	if err != nil {
		return false
	}
	return bytes.Equal(key.PublicKey().Bytes(), publicBytes)
}
