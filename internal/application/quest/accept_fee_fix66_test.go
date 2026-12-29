package quest

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type feeTestQuestRepo struct {
	domainquest.Repository
	mu        sync.Mutex
	active    []*domainquest.QuestProgress
	completed []*domainquest.QuestProgress
	saved     []*domainquest.QuestProgress
	saveErr   error
}

func (r *feeTestQuestRepo) FindByCharacterAndQuest(_ context.Context, charID int64, questID int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, q := range r.active {
		if q.CharacterID == charID && q.QuestID == questID {
			return q, nil
		}
	}
	return nil, nil
}
func (r *feeTestQuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.QuestProgress, len(r.active))
	copy(out, r.active)
	return out, nil
}
func (r *feeTestQuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.QuestProgress, len(r.completed))
	copy(out, r.completed)
	return out, nil
}
func (r *feeTestQuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]int, 0, len(r.completed))
	for _, q := range r.completed {
		out = append(out, q.QuestID)
	}
	return out, nil
}
func (r *feeTestQuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.saveErr != nil {
		return r.saveErr
	}
	r.saved = append(r.saved, qp)
	r.active = append(r.active, qp)
	return nil
}
func (r *feeTestQuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, q := range r.active {
		if q.ID == qp.ID || (q.CharacterID == qp.CharacterID && q.QuestID == qp.QuestID) {
			r.active[i] = qp
			return nil
		}
	}
	r.active = append(r.active, qp)
	return nil
}
func (r *feeTestQuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := r.active[:0]
	for _, q := range r.active {
		if q.ID != id {
			out = append(out, q)
		}
	}
	r.active = out
	return nil
}

func TestFIX66B1_AcceptFeesAndT1T3Rules(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	rows := []models.QuestTemplate{
		{ID: 1464, Name: "Mở Kho Báu", Type: 6, Rt: 2, Rn: 200000, Gender: 2},
		{ID: 2465, Name: "Thăng Cấp 3-1", Type: 1, Rt: 10, Rn: 5000, Gender: 2},
		{ID: 5193, Name: "Đổi Huy Chương", Type: 6, Rt: 10, Rn: 1000, Gender: 2},
		{ID: 2771, Name: "Đổi Kim Phiếu", Type: 6, Rt: 13, Rn: 6, Gender: 2},
		{ID: 3979, Name: "Vé Trấn Ma Tháp", Type: 6, Gender: 2},
		{ID: 4702, Name: "Vé Ảo Ma Tháp", Type: 6, Gender: 2},
		{ID: 50332, Name: "Vé Thế Giới Số", Type: 6, Gender: 2},
		{ID: 9001, Name: "Fee Bind", Type: 6, Rt: 1, Rn: 1000, Gender: 2},
		{ID: 9003, Name: "Fee GoldBind", Type: 6, Rt: 3, Rn: 10, Gender: 2},
		{ID: 9004, Name: "Fee Gold", Type: 6, Rt: 4, Rn: 5, Gender: 2},
	}
	raws := make([]json.RawMessage, 0, len(rows))
	for _, row := range rows {
		b, _ := json.Marshal(row)
		raws = append(raws, b)
	}
	if err := gd.GetCache().LoadTable(models.TableQuest, raws); err != nil {
		t.Fatalf("load quests: %v", err)
	}

	c := domainchar.NewCharacter(uuid.New(), "FeeHero", 1, 0)
	c.ID, c.Level, c.Money, c.MoneyBind, c.Gold, c.GoldBind = 1, 120, 150000, 5000, 20, 20
	qRepo := &feeTestQuestRepo{}
	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})
	ctx := context.Background()

	if _, err := svc.AcceptQuest(ctx, c.ID, 1464, nil); RuleErrorMessage(err) != "Không đủ bạc, cần 200000." {
		t.Fatalf("expected insufficient silver error, got %v", err)
	}
	c.Money = 250000
	if _, err := svc.AcceptQuest(ctx, c.ID, 1464, nil); err != nil || c.Money != 50000 {
		t.Fatalf("rt=2 fee failed: err=%v money=%d", err, c.Money)
	}
	if _, err := svc.AcceptQuest(ctx, c.ID, 9001, nil); err != nil || c.MoneyBind != 4000 {
		t.Fatalf("rt=1 fee failed: err=%v moneyBind=%d", err, c.MoneyBind)
	}
	if _, err := svc.AcceptQuest(ctx, c.ID, 9003, nil); err != nil || c.GoldBind != 10 {
		t.Fatalf("rt=3 fee failed: err=%v goldBind=%d", err, c.GoldBind)
	}
	if _, err := svc.AcceptQuest(ctx, c.ID, 9004, nil); err != nil || c.Gold != 15 {
		t.Fatalf("rt=4 fee failed: err=%v gold=%d", err, c.Gold)
	}
	c.ExpBattle = 4999
	if _, err := svc.AcceptQuest(ctx, c.ID, 2465, nil); RuleErrorMessage(err) != "Không đủ Chiến tích, cần 5000." {
		t.Fatalf("rt=10 quest 2465 short by 1 must fail, got %v", err)
	}
	c.ExpBattle = 6000
	if _, err := svc.AcceptQuest(ctx, c.ID, 2465, nil); err != nil || c.ExpBattle != 1000 {
		t.Fatalf("rt=10 quest 2465 fee failed: err=%v expBattle=%d", err, c.ExpBattle)
	}
	if _, err := svc.AcceptQuest(ctx, c.ID, 5193, nil); err != nil || c.ExpBattle != 0 {
		t.Fatalf("rt=10 quest 5193 fee failed: err=%v expBattle=%d", err, c.ExpBattle)
	}
	if _, err := svc.AcceptQuest(ctx, c.ID, 2771, nil); RuleErrorMessage(err) != MsgFeatureNotOpen {
		t.Fatalf("quest 2771 must return MsgFeatureNotOpen without DailyActSpender, got %v", err)
	}
	vitSpender := &fix77VitalitySpender{byDay: map[string]int{"2026-12-26": 10}}
	svc.SetDailyActSpender(vitSpender)
	if _, err := svc.AcceptQuest(ctx, c.ID, 2771, nil); err != nil || vitSpender.byDay["2026-12-26"] != 4 {
		t.Fatalf("quest 2771 with DailyActSpender failed: err=%v rem=%d", err, vitSpender.byDay["2026-12-26"])
	}
	if _, err := svc.AcceptQuest(ctx, c.ID, 50332, nil); err != nil {
		t.Fatalf("quest 50332 opens Thế Giới Số since FIX_93, got %v", err)
	}
	for _, closedID := range []int{3979} {
		if _, err := svc.AcceptQuest(ctx, c.ID, closedID, nil); RuleErrorMessage(err) != MsgAreaNotOpen {
			t.Fatalf("quest %d must return MsgAreaNotOpen, got %v", closedID, err)
		}
	}

	qRepo.saveErr = errors.New("db down")
	c.Money = 250000
	qRepo.active = nil
	if _, err := svc.AcceptQuest(ctx, c.ID, 1464, nil); err == nil || c.Money != 250000 {
		t.Fatalf("Save failure must refund fee: err=%v money=%d", err, c.Money)
	}

	qRepo.saveErr = nil
	c.Money = 400000
	var wg sync.WaitGroup
	var resMu sync.Mutex
	okCount := 0
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.AcceptQuest(ctx, c.ID, 1464, nil); err == nil {
				resMu.Lock()
				okCount++
				resMu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okCount != 1 || c.Money != 200000 {
		t.Fatalf("concurrent AcceptQuest must charge once: okCount=%d money=%d", okCount, c.Money)
	}
}

func TestFIX66B2_CallBoardFilteredSnapshot(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	q1, _ := json.Marshal(models.QuestTemplate{ID: 8001, Name: "CB1", Type: 9, Gender: 2})
	q2, _ := json.Marshal(models.QuestTemplate{ID: 8002, Name: "CB2", Type: 9, Gender: 2})
	if err := gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q1, q2}); err != nil {
		t.Fatalf("load quests: %v", err)
	}
	qRepo := &feeTestQuestRepo{
		active: []*domainquest.QuestProgress{{CharacterID: 1, QuestID: 8001, Status: domainquest.QuestStatusActive}},
	}
	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SaveCallBoardSession(1, []int{8001, 8002})

	list, err := svc.LoadCallBoard(context.Background(), 1)
	if err != nil || len(list) != 1 || list[0].ID != 8002 {
		t.Fatalf("LoadCallBoard filtered snapshot wrong: list=%#v err=%v", list, err)
	}
	idAt1, err := svc.GetCallBoardQuestID(1, 1)
	if err != nil || idAt1 != 8002 {
		t.Fatalf("snapshot slot 1 must resolve to 8002, got %d err=%v", idAt1, err)
	}
}
