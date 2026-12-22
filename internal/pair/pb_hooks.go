package pair

import (
	"time"

	validation "ganigeorgiev.com/pocketbase/ozzo-validation/v4"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"remoon.net/we/internal/store"
)

// RegisterPocketBaseHooks wires the pairing flow into the friends collection
// REST API: creating a record with do_action=pair starts a pending pairing
// with a fresh in-memory invite code, pending records are enriched with their
// in-memory invite code/link, and do_action=regenerate_code refreshes the
// 6-digit code. Invites restored after a restart start without a code until
// the user regenerates one.
func (s *Service) RegisterPocketBaseHooks(app core.App) {
	if app == nil {
		return
	}
	app.OnRecordCreateRequest(store.CollectionFriends).BindFunc(s.handleFriendCreateRequest)
	app.OnRecordAfterCreateSuccess(store.CollectionFriends).BindFunc(s.handleFriendAfterCreate)
	app.OnRecordEnrich(store.CollectionFriends).BindFunc(s.handleFriendEnrich)
	app.OnRecordAfterDeleteSuccess(store.CollectionFriends).BindFunc(func(e *core.RecordEvent) error {
		s.manager.Delete(e.Record.Id)
		return e.Next()
	})
	if s.store != nil {
		s.store.OnAction(store.CollectionFriends, store.ActionRegenerateCode, func(recordID string) error {
			if _, err := s.RegenerateInviteCode(recordID); err != nil {
				return validation.Errors{
					"do_action": validation.NewError("validation_invalid_action", "该好友不是待配对状态，无法重新生成配对码"),
				}
			}
			return nil
		})
	}
}

func (s *Service) handleFriendCreateRequest(e *core.RecordRequestEvent) error {
	if e.Record.GetString("do_action") != store.ActionPair {
		return e.Next()
	}
	secret, err := randomToken(32)
	if err != nil {
		return err
	}
	e.Record.Set("do_action", "")
	e.Record.Set("pairing_code", secret)
	e.Record.Set("psk", "")
	e.Record.Set("peer_public", "")
	return e.Next()
}

func (s *Service) handleFriendAfterCreate(e *core.RecordEvent) error {
	if e.Record.GetString("pairing_code") == "" || e.Record.GetString("peer_public") != "" || e.Record.GetString("psk") != "" {
		return e.Next()
	}
	if _, err := s.manager.Ensure(e.Record.Id, e.Record.GetString("pairing_code"), e.Record.GetString("alias")); err != nil {
		return err
	}
	return e.Next()
}

func (s *Service) handleFriendEnrich(e *core.RecordEnrichEvent) error {
	f := store.Friend{
		ID:             e.Record.Id,
		Alias:          e.Record.GetString("alias"),
		DisplayName:    e.Record.GetString("display_name"),
		IdentityPublic: e.Record.GetString("identity_public"),
		PeerPublic:     e.Record.GetString("peer_public"),
		PSK:            e.Record.GetString("psk"),
		PairingCode:    e.Record.GetString("pairing_code"),
		Profile:        e.Record.GetString("profile"),
	}
	if f.PairingCode == "" || f.PeerPublic != "" || f.PSK != "" {
		return e.Next()
	}
	inv, err := s.ensureInviteForFriend(f)
	if err != nil {
		return e.Next()
	}
	e.Record.WithCustomData(true)
	e.Record.Set("invite_link", inv.Link)
	e.Record.Set("invite_code", inv.Code)
	e.Record.Set("invite_expires_at", inv.ExpiresAt.Format(time.RFC3339Nano))
	return e.Next()
}
