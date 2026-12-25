// FIX_62(N1) & FIX_63(N7): verifies mail.Handler.SetItemService and TakeMail emit clean artifact DTOs.
package mail

import (
	"context"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	appmail "mcgame-server/internal/application/mail"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type mailCaptureWriter struct {
	mu   sync.Mutex
	sent map[string][][]interface{}
}

func (w *mailCaptureWriter) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.sent == nil {
		w.sent = map[string][][]interface{}{}
	}
	w.sent[method] = append(w.sent[method], args)
	return nil
}
func (w *mailCaptureWriter) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *mailCaptureWriter) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *mailCaptureWriter) WriteError(context.Context, int64, error) error        { return nil }
func (w *mailCaptureWriter) Kind() string                                          { return "rtmp" }
func (w *mailCaptureWriter) Close() error                                          { return nil }

type memMailRepo struct {
	mails map[int64]*domainmail.Mail
}

func (r *memMailRepo) ListByRecipient(_ context.Context, recipientID int64) ([]*domainmail.Mail, error) {
	var out []*domainmail.Mail
	for _, m := range r.mails {
		if m.RecipientID == recipientID {
			out = append(out, m)
		}
	}
	return out, nil
}
func (r *memMailRepo) GetByID(_ context.Context, mailID, recipientID int64) (*domainmail.Mail, error) {
	m := r.mails[mailID]
	if m == nil || m.RecipientID != recipientID {
		return nil, nil
	}
	return m, nil
}
func (r *memMailRepo) CountByRecipient(_ context.Context, recipientID int64) (int, error) {
	count := 0
	for _, m := range r.mails {
		if m.RecipientID == recipientID {
			count++
		}
	}
	return count, nil
}
func (r *memMailRepo) Create(_ context.Context, m *domainmail.Mail) (int64, error) {
	r.mails[m.ID] = m
	return m.ID, nil
}
func (r *memMailRepo) MarkRead(_ context.Context, mailID, recipientID int64) (time.Time, error) {
	return time.Now(), nil
}
func (r *memMailRepo) ClaimWithLock(_ context.Context, mailID, recipientID int64, fn func(locked *domainmail.Mail) error) (*domainmail.Mail, error) {
	m := r.mails[mailID]
	if m == nil || m.RecipientID != recipientID || m.AttachmentsClaimed {
		return nil, nil
	}
	if fn != nil {
		if err := fn(m); err != nil {
			return nil, err
		}
	}
	m.AttachmentsClaimed = true
	return m, nil
}
func (r *memMailRepo) Delete(_ context.Context, mailID, recipientID int64) (bool, error) {
	m := r.mails[mailID]
	if m == nil || m.RecipientID != recipientID {
		return false, nil
	}
	delete(r.mails, mailID)
	return true, nil
}

func TestFIX62N1_MailHandlerSetItemService(t *testing.T) {
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.SetGameDataManager(memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {`{"id":2300,"kind":8,"type":800,"position":15,"reqLevel":50,"name":"Thần Khí"}`},
	}))
	h := NewHandler(nil, zap.NewNop())
	h.SetItemService(itemSvc)

	artifact := &domainitem.Item{
		ID: 296, CharacterID: 1, TemplateID: 2300, ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeBag, StackCount: 1, ColorCode: 5, StarLevel: 13, IsBound: true,
		Properties: map[string]interface{}{"preNameType": 4, "colorCode": 4, "color": 3, "t1": 4802},
	}
	dto := h.itemService.BuildClientItemDTO(artifact)
	if _, hasPrefix := dto["preNameType"]; hasPrefix {
		t.Fatalf("mail DTO unexpectedly has preNameType=%v", dto["preNameType"])
	}
	if dto["holeNum"] != 0 || dto["color"] != 4 || dto["colorCode"] != 5 {
		t.Fatalf("mail DTO = %#v, want holeNum=0 color=4 colorCode=5", dto)
	}
}

func TestFIX63N7_TakeMailArtifactDTOCallbacks(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {`{"id":2300,"kind":8,"type":800,"position":15,"reqLevel":50,"name":"Thần Khí"}`},
	})
	char := &domainchar.Character{ID: 1, Name: "Hero", ClassID: 1, Level: 80, BagSlotNum: 50}
	chars := memrepo.NewCharacters(char)
	items := memrepo.NewItems()
	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetCharacterRepository(chars)
	itemSvc.SetGameDataManager(gd)

	const mailID int64 = 77
	mailRepo := &memMailRepo{
		mails: map[int64]*domainmail.Mail{
			mailID: {
				ID:             mailID,
				RecipientID:    1,
				Title:          "Artifact",
				HasAttachments: true,
				CreatedAt:      time.Now(),
				Attachments: []domainmail.Attachment{
					{
						ID: 1, MailID: mailID, SlotIndex: 0, TemplateID: 2300, StackCount: 1, IsBound: true,
						Properties: map[string]interface{}{"preNameType": 4, "colorCode": 5, "starLevel": 13, "t1": 4802},
					},
				},
			},
		},
	}

	mailSvc := appmail.NewService(mailRepo, chars, itemSvc, gd, zap.NewNop())
	h := NewHandler(mailSvc, zap.NewNop())
	h.SetGameDataManager(gd)
	h.SetItemService(itemSvc)

	writer := &mailCaptureWriter{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(writer)
	conn.SetCharacter("1")
	conn.SetSceneInfo(1, 1)
	rpcCtx := &rtmp.RPCContext{Context: context.Background(), Connection: conn, CharacterID: "1"}

	res, err := h.TakeMail(rpcCtx, []interface{}{float64(mailID)})
	if err != nil {
		t.Fatalf("TakeMail error = %v", err)
	}
	if res != float64(mailID) {
		t.Fatalf("TakeMail result = %v, want %v", res, float64(mailID))
	}

	for _, cb := range []string{"onCreateEquiptInst", "onAddCharactorSlot"} {
		calls := writer.sent[cb]
		if len(calls) != 1 || len(calls[0]) != 1 {
			t.Fatalf("%s: expected 1 call, got %v", cb, calls)
		}
		dto := calls[0][0].(map[string]interface{})
		if _, hasPrefix := dto["preNameType"]; hasPrefix {
			t.Fatalf("%s unexpectedly has preNameType=%v", cb, dto["preNameType"])
		}
		if dto["holeNum"] != 0 || dto["color"] != 4 || dto["colorCode"] != 5 || dto["t1"] != 4802 {
			t.Fatalf("%s DTO = %#v, want holeNum=0 color=4 colorCode=5 t1=4802", cb, dto)
		}
	}
}
