// Unit tests for mail RTMP RPC handlers and wire payload serialization.
package mail

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	appmail "mcgame-server/internal/application/mail"
	domainchar "mcgame-server/internal/domain/character"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type stubMailRepo struct {
	mails map[int64]*domainmail.Mail
}

func (r *stubMailRepo) ListByRecipient(_ context.Context, recipientID int64) ([]*domainmail.Mail, error) {
	var out []*domainmail.Mail
	for _, m := range r.mails {
		if m.RecipientID == recipientID {
			out = append(out, m)
		}
	}
	return out, nil
}
func (r *stubMailRepo) GetByID(_ context.Context, mailID, recipientID int64) (*domainmail.Mail, error) {
	if m, ok := r.mails[mailID]; ok && m.RecipientID == recipientID {
		return m, nil
	}
	return nil, nil
}
func (r *stubMailRepo) CountByRecipient(_ context.Context, recipientID int64) (int, error) {
	list, _ := r.ListByRecipient(context.Background(), recipientID)
	return len(list), nil
}
func (r *stubMailRepo) Create(_ context.Context, m *domainmail.Mail) (int64, error) { return 1, nil }
func (r *stubMailRepo) MarkRead(_ context.Context, mailID, recipientID int64) (time.Time, error) {
	now := time.Now()
	if m, ok := r.mails[mailID]; ok && m.RecipientID == recipientID {
		m.ReadAt = &now
		m.IsRead = true
		return now, nil
	}
	return time.Time{}, errors.New("not found")
}
func (r *stubMailRepo) ClaimWithLock(_ context.Context, mailID, recipientID int64, fn func(*domainmail.Mail) error) (*domainmail.Mail, error) {
	return nil, nil
}
func (r *stubMailRepo) Delete(_ context.Context, mailID, recipientID int64) (bool, error) {
	if m, ok := r.mails[mailID]; ok && m.RecipientID == recipientID {
		delete(r.mails, mailID)
		return true, nil
	}
	return false, nil
}

type stubMailCharRepo struct{}

func (r *stubMailCharRepo) FindByID(_ context.Context, _ int64) (*domainchar.Character, error) {
	return nil, nil
}
func (r *stubMailCharRepo) FindByAccountID(_ context.Context, _ uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *stubMailCharRepo) FindByMapID(_ context.Context, _ int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *stubMailCharRepo) FindByName(_ context.Context, _ string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *stubMailCharRepo) Create(_ context.Context, _ *domainchar.Character) error { return nil }
func (r *stubMailCharRepo) Update(_ context.Context, _ *domainchar.Character) error { return nil }
func (r *stubMailCharRepo) Delete(_ context.Context, _ int64) error                 { return nil }
func (r *stubMailCharRepo) ExistsByName(_ context.Context, _ string) (bool, error)  { return false, nil }
func (r *stubMailCharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}
func (r *stubMailCharRepo) UpdateStats(_ context.Context, _ int64, _, _, _ int) error { return nil }
func (r *stubMailCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type stubMailGDRepo struct {
	tables map[string][]json.RawMessage
}

func (r *stubMailGDRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, errors.New("na")
}
func (r *stubMailGDRepo) GetAllByTable(_ context.Context, t string) ([]json.RawMessage, error) {
	return r.tables[t], nil
}
func (r *stubMailGDRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error {
	return nil
}
func (r *stubMailGDRepo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error {
	return nil
}
func (r *stubMailGDRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error { return nil }
func (r *stubMailGDRepo) DeleteAllByTable(_ context.Context, _ string) error          { return nil }
func (r *stubMailGDRepo) CountByTable(_ context.Context, _ string) (int, error)       { return 0, nil }
func (r *stubMailGDRepo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableEquiptTemplate}, nil
}

func TestMailHandlerRPCs(t *testing.T) {
	now := time.Now()
	repo := &stubMailRepo{
		mails: map[int64]*domainmail.Mail{
			10: {
				ID:          10,
				RecipientID: 1,
				SenderID:    0,
				SenderName:  "Sys",
				Title:       "Sword",
				CreatedAt:   now,
				Attachments: []domainmail.Attachment{{TemplateID: 20001, StackCount: 1}},
			},
			11: {
				ID:          11,
				RecipientID: 1,
				SenderID:    2,
				SenderName:  "Alice",
				Title:       "Potion",
				CreatedAt:   now,
				Attachments: []domainmail.Attachment{{TemplateID: 30001, StackCount: 3}},
			},
		},
	}

	gd := gamedata.NewManager(&stubMailGDRepo{
		tables: map[string][]json.RawMessage{
			models.TableEquiptTemplate: {json.RawMessage(`{"id":20001,"name":"Hero Sword"}`)},
		},
	}, zap.NewNop())
	if err := gd.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}

	svc := appmail.NewService(repo, &stubMailCharRepo{}, nil, gd, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	h.SetGameDataManager(gd)

	disp := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(disp)
	conn := rtmp.NewConnection(1, nil, disp, zap.NewNop())
	for _, method := range []string{"showMailP", "addMail", "getMail", "checkMailReceiver", "closeMail", "delMail", "delMails", "setReadDate", "takeMail"} {
		if _, err := disp.Dispatch(conn, method, nil); errors.Is(err, pkgerrors.ErrMethodNotFound) {
			t.Fatalf("missing registered handler %s", method)
		}
	}

	rpcCtx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1"}
	res, err := h.ShowMailP(rpcCtx, nil)
	if err != nil {
		t.Fatalf("ShowMailP: %v", err)
	}
	resMap := res.(map[string]interface{})
	if _, hasTime := resMap["currentTime"]; !hasTime {
		t.Fatalf("expected currentTime in showMailP")
	}
	mailList := resMap["mailList"].(map[string]interface{})
	dtoEquip := mailList["10"].(map[string]interface{})
	if dtoEquip["itemType"] != 18 || dtoEquip["readDate"] != float64(-1) {
		t.Fatalf("unexpected equip mail DTO: %+v", dtoEquip)
	}
	dtoItem := mailList["11"].(map[string]interface{})
	if dtoItem["itemType"] != 28 {
		t.Fatalf("unexpected item mail DTO itemType: %v", dtoItem["itemType"])
	}

	readRes, err := h.SetReadDate(rpcCtx, []interface{}{float64(10)})
	if err != nil {
		t.Fatalf("SetReadDate: %v", err)
	}
	readMap := readRes.(map[string]interface{})
	if readMap["id"] != float64(10) || readMap["newDate"] == nil {
		t.Fatalf("unexpected setReadDate response: %+v", readMap)
	}

	delID, _ := h.DelMail(rpcCtx, []interface{}{float64(10)})
	if delID != float64(10) {
		t.Fatalf("delMail returned %v, want 10", delID)
	}
	delSlice, _ := h.DelMails(rpcCtx, []interface{}{[]interface{}{float64(11)}})
	ids := delSlice.([]interface{})
	if len(ids) != 1 || ids[0] != float64(11) {
		t.Fatalf("delMails returned %+v, want [11]", ids)
	}
}
