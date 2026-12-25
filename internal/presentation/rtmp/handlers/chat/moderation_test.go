// Unit tests for chat moderation (checkPlayerIsBaned, banChatByPlayer, releaseChat, and Say mute enforcement).
package chat

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	domainauth "mcgame-server/internal/domain/auth"
	domainchar "mcgame-server/internal/domain/character"
	domainsocial "mcgame-server/internal/domain/social"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type modAccountRepo struct {
	accs map[uuid.UUID]*domainauth.Account
}

func (r *modAccountRepo) FindByID(_ context.Context, id uuid.UUID) (*domainauth.Account, error) {
	return r.accs[id], nil
}
func (r *modAccountRepo) FindByUsername(context.Context, string) (*domainauth.Account, error) {
	return nil, nil
}
func (r *modAccountRepo) Create(context.Context, *domainauth.Account) error      { return nil }
func (r *modAccountRepo) Update(context.Context, *domainauth.Account) error      { return nil }
func (r *modAccountRepo) ExistsByUsername(context.Context, string) (bool, error) { return false, nil }
func (r *modAccountRepo) UpdateLastLogin(context.Context, uuid.UUID) error       { return nil }

type modStore struct {
	mutes map[int64]*domainsocial.ChatMute
}

func (s *modStore) UpsertChatMute(_ context.Context, m *domainsocial.ChatMute) error {
	s.mutes[m.CharacterID] = m
	return nil
}
func (s *modStore) GetActiveChatMute(_ context.Context, cid int64) (*domainsocial.ChatMute, error) {
	m := s.mutes[cid]
	if m == nil || time.Now().After(m.ExpiresAt) {
		return nil, nil
	}
	return m, nil
}
func (s *modStore) DeleteChatMute(_ context.Context, cid int64) error {
	delete(s.mutes, cid)
	return nil
}
func (s *modStore) InsertGMReport(context.Context, int64, string, json.RawMessage) (int64, error) {
	return 1, nil
}

type modCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *modCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *modCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *modCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *modCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *modCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *modCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}
func (r *modCharRepo) Delete(context.Context, int64) error                { return nil }
func (r *modCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *modCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *modCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *modCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func TestChatModerationAndRelease(t *testing.T) {
	accID1, accID2 := uuid.New(), uuid.New()
	acc1, _ := domainauth.NewAccount("mod", "pass", "a@b.com")
	acc1.ID = accID1
	acc2, _ := domainauth.NewAccount("victim", "pass", "c@d.com")
	acc2.ID = accID2

	cMod := domainchar.NewCharacter(accID1, "Mod", 1, 0)
	cMod.ID, cMod.Gold = 1, 500
	cVic := domainchar.NewCharacter(accID2, "Vic", 1, 0)
	cVic.ID, cVic.Gold = 2, 500

	charSvc := appchar.NewService(&modCharRepo{chars: map[int64]*domainchar.Character{1: cMod, 2: cVic}}, zaptest.NewLogger(t))
	store := &modStore{mutes: make(map[int64]*domainsocial.ChatMute)}
	h := NewHandler(charSvc, nil, nil, nil, nil, zaptest.NewLogger(t))
	h.SetAccountRepository(&modAccountRepo{accs: map[uuid.UUID]*domainauth.Account{accID1: acc1, accID2: acc2}})
	h.SetModerationStore(store)

	connMod := infrartmp.NewConnection(1, &chatStubNetConn{}, nil, zaptest.NewLogger(t))
	ctxMod := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", ConnID: 1, Connection: connMod}
	connVic := infrartmp.NewConnection(2, &chatStubNetConn{}, nil, zaptest.NewLogger(t))
	ctxVic := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "2", ConnID: 2, Connection: connVic}

	banned, _ := h.CheckPlayerIsBaned(ctxMod, []interface{}{float64(2), "Vic"})
	if banned != false {
		t.Fatalf("expected unbanned initially, got %v", banned)
	}

	_, _ = h.BanChatByPlayer(ctxMod, []interface{}{float64(2), "Vic", domainauth.InitialSecondaryPasswordMD5, float64(12)})
	if cMod.Gold != 400 {
		t.Fatalf("expected 100 gold deducted for 12h ban, gold=%d", cMod.Gold)
	}
	bannedNow, _ := h.CheckPlayerIsBaned(ctxMod, []interface{}{float64(2), "Vic"})
	if bannedNow != true {
		t.Fatalf("expected banned=true after BanChatByPlayer")
	}
	if !h.checkMuteBeforeSay(ctxVic, 2) {
		t.Fatalf("expected checkMuteBeforeSay=true while muted")
	}

	_, _ = h.ReleaseChat(ctxVic, []interface{}{"123456", float64(1)})
	if cVic.Gold != 400 {
		t.Fatalf("expected 100 gold deducted on raw PIN releaseChat, gold=%d", cVic.Gold)
	}
	if h.checkMuteBeforeSay(ctxVic, 2) {
		t.Fatalf("expected unmuted after ReleaseChat")
	}
}

type stubAnnounceProvider struct {
	msgs     []map[string]interface{}
	headline string
}

func (s *stubAnnounceProvider) RepeatSysMsgs() []map[string]interface{} { return s.msgs }
func (s *stubAnnounceProvider) Headline() string                        { return s.headline }

func TestRepeatSysMsgAndHeadlineProvider(t *testing.T) {
	h := NewHandler(nil, nil, nil, nil, nil, zaptest.NewLogger(t))
	h.SetAnnouncementProvider(&stubAnnounceProvider{
		msgs: []map[string]interface{}{
			{"msg": "", "interval": 300},
			{"msg": "Live notice", "interval": 300},
		},
		headline: "Top Headline",
	})
	var gotMethod string
	var gotArgs []interface{}
	h.sendCallbackFn = func(_ *infrartmp.Connection, method string, args ...interface{}) error {
		gotMethod = method
		gotArgs = args
		return nil
	}
	conn := infrartmp.NewConnection(3, &chatStubNetConn{}, nil, zaptest.NewLogger(t))
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "3", ConnID: 3, Connection: conn}

	if _, err := h.GetRepeatSysMsg(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if gotMethod != "onRepNotice" || len(gotArgs) != 1 {
		t.Fatalf("expected onRepNotice callback with payload, got %q %v", gotMethod, gotArgs)
	}
	payload, ok := gotArgs[0].([]map[string]interface{})
	if !ok || len(payload) != 1 {
		t.Fatalf("expected 1 filtered onRepNotice entry, got %#v", gotArgs[0])
	}
	if payload[0]["info"] != "Live notice" || payload[0]["t"] != 300 {
		t.Fatalf("expected normalized {info:'Live notice', t:300}, got %#v", payload[0])
	}
	hl, err := h.GetHeadline(ctx, nil)
	if err != nil || hl != "Top Headline" {
		t.Fatalf("expected Top Headline, got %v err=%v", hl, err)
	}
}
