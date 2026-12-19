package store

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/hex"
	"slices"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/pocketbase/pocketbase/core"
)

const (
	actionReload     = "reload"
	actionReconnect  = "reconnect"
	actionDisconnect = "disconnect"
)

var allowedActions = map[string][]string{
	settingsCollection: {actionReload},
	friendsCollection:  {actionReconnect, actionDisconnect},
	servicesCollection: {actionReload},
}

func (s *Store) registerHooks() {
	app := s.app

	app.OnRecordCreateRequest(friendsCollection).BindFunc(s.handleFriendCreateRequest)
	app.OnRecordCreateRequest(servicesCollection).BindFunc(s.handleServiceCreateRequest)

	for _, collection := range []string{settingsCollection, friendsCollection, servicesCollection} {
		app.OnRecordUpdateRequest(collection).BindFunc(s.handleUpdateRequest)
	}

	app.OnRecordValidate(settingsCollection).BindFunc(s.validateSettingsRecord)
	app.OnRecordValidate(friendsCollection).BindFunc(s.validateFriendRecord)
	app.OnRecordValidate(servicesCollection).BindFunc(s.validateServiceRecord)

	app.OnRecordCreate(friendsCollection).BindFunc(s.syncFriendBeforeSave)
	app.OnRecordUpdate(friendsCollection).BindFunc(s.syncFriendBeforeSave)

	// PocketBase unhides hidden fields for superuser responses; loopback
	// requests run as superuser, so enforce the friend secret redaction here.
	app.OnRecordEnrich(friendsCollection).BindFunc(func(e *core.RecordEnrichEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		e.Record.Hide("identity_private", "psk")
		return nil
	})
}

func (s *Store) handleFriendCreateRequest(e *core.RecordRequestEvent) error {
	priv, pub, err := generateIdentityKeyPair()
	if err != nil {
		return err
	}
	e.Record.Set("identity_private", priv)
	e.Record.Set("identity_public", pub)
	if err := applyDefaultEnabled(e); err != nil {
		return err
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
	if err := s.executeAction(e.Collection.Name, action, e.Record); err != nil {
		return err
	}
	return e.Next()
}

// executeAction is the stage-1 hook framework; concrete reload/reconnect/
// disconnect handlers are wired in stage 2.
func (s *Store) executeAction(_, _ string, _ *core.Record) error {
	return nil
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

func (s *Store) validateSettingsRecord(e *core.RecordEvent) error {
	if err := validateProfileField(e.Record); err != nil {
		return err
	}
	if err := validateStringArrayField(e.Record, "link_urls"); err != nil {
		return err
	}
	if err := validateStringArrayField(e.Record, "stun_urls"); err != nil {
		return err
	}
	if home := e.Record.GetString("home_upstream"); home != "" {
		if err := validateUpstream(home); err != nil {
			return validation.Errors{"home_upstream": err}
		}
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
	if upstream := e.Record.GetString("upstream"); upstream != "" {
		if err := validateUpstream(upstream); err != nil {
			return validation.Errors{"upstream": err}
		}
	}
	return e.Next()
}

func generateIdentityKeyPair() (privateHex, publicHex string, err error) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	return hex.EncodeToString(key.Bytes()), hex.EncodeToString(key.PublicKey().Bytes()), nil
}
