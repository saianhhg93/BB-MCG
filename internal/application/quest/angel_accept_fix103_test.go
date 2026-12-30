// FIX_103 Part B RED tests for Angel quest offer gate, daily limit, rollback, abandon and repeatability.
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	appangel "mcgame-server/internal/application/angel"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type angelTestDaily struct {
	mu   sync.Mutex
	used map[string]int
}

func newAngelTestDaily() *angelTestDaily {
	return &angelTestDaily{used: make(map[string]int)}
}

func (d *angelTestDaily) key(charID int64, itemID int, day time.Time) string {
	return fmt.Sprintf("%d:%d:%s", charID, itemID, day.Format("2006-01-02"))
}

func (d *angelTestDaily) ConsumeDailyUse(_ context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, itemID, day)
	if d.used[k] >= limit {
		return false, nil
	}
	d.used[k]++
	return true, nil
}

func (d *angelTestDaily) RefundDailyUse(_ context.Context, charID int64, itemID int, day time.Time, amount int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, itemID, day)
	d.used[k] -= amount
	if d.used[k] < 0 {
		d.used[k] = 0
	}
	return nil
}

func (d *angelTestDaily) GetDailyUse(_ context.Context, charID int64, itemID int, day time.Time) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.used[d.key(charID, itemID, day)], nil
}

type angelMemQuestRepo struct {
	mu        sync.Mutex
	nextID    int64
	rows      map[int64]*domainquest.QuestProgress
	completed map[int]time.Time
	failSave  bool
}

func newAngelMemQuestRepo() *angelMemQuestRepo {
	return &angelMemQuestRepo{
		nextID:    1,
		rows:      make(map[int64]*domainquest.QuestProgress),
		completed: make(map[int]time.Time),
	}
}

func (r *angelMemQuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failSave {
		return errors.New("db save failed")
	}
	qp.ID = r.nextID
	r.nextID++
	cp := *qp
	if qp.Objectives != nil {
		cp.Objectives = append([]domainquest.Objective(nil), qp.Objectives...)
	}
	r.rows[qp.ID] = &cp
	return nil
}

func (r *angelMemQuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failSave {
		return errors.New("db update failed")
	}
	cp := *qp
	if qp.Objectives != nil {
		cp.Objectives = append([]domainquest.Objective(nil), qp.Objectives...)
	}
	r.rows[qp.ID] = &cp
	return nil
}

func (r *angelMemQuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.rows, id)
	return nil
}

func (r *angelMemQuestRepo) FindByID(_ context.Context, id int64) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.rows[id]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	cp := *v
	return &cp, nil
}

func (r *angelMemQuestRepo) FindByCharacterAndQuest(_ context.Context, charID int64, questID int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range r.rows {
		if v.CharacterID == charID && v.QuestID == questID {
			cp := *v
			if v.Objectives != nil {
				cp.Objectives = append([]domainquest.Objective(nil), v.Objectives...)
			}
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *angelMemQuestRepo) FindActiveByCharacter(_ context.Context, charID int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.QuestProgress, 0)
	for _, v := range r.rows {
		if v.CharacterID == charID && v.Status == domainquest.QuestStatusActive {
			cp := *v
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *angelMemQuestRepo) FindAllByCharacter(_ context.Context, charID int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.QuestProgress, 0)
	for _, v := range r.rows {
		if v.CharacterID == charID {
			cp := *v
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *angelMemQuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

func (r *angelMemQuestRepo) RecordHistory(_ context.Context, h *domainquest.QuestHistory) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if h != nil {
		r.completed[h.QuestID] = h.CompletedAt
	}
	return nil
}

func (r *angelMemQuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ids := make([]int, 0, len(r.completed))
	for id := range r.completed {
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *angelMemQuestRepo) GetCompletedQuestIDsWithDate(context.Context, int64) (map[int]time.Time, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[int]time.Time, len(r.completed))
	for k, v := range r.completed {
		out[k] = v
	}
	return out, nil
}

func loadAngelQuestsGD(t *testing.T) *gamedata.Manager {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	var rawQ []json.RawMessage
	for _, q := range []models.QuestTemplate{
		{ID: 9000, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-3", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 304, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all"},
		{ID: 9005, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-3", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 304, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all"},
		{ID: 9013, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-1", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 280, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all"},
	} {
		b, _ := json.Marshal(q)
		rawQ = append(rawQ, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuest, rawQ)
	return gd
}

func setupAngelPartB(t *testing.T) (*Service, *appangel.Service, *angelMemQuestRepo, *angelTestDaily, *domainchar.Character, *time.Time) {
	t.Helper()
	gd := loadAngelQuestsGD(t)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	char := domainchar.NewCharacter(uuid.New(), "AngelHero", 1, 0)
	char.ID = 50
	char.Level = 30
	charRepo := &questTestCharacterRepo{char: char}
	qRepo := newAngelMemQuestRepo()
	daily := newAngelTestDaily()

	angelSvc := appangel.NewService(appangel.Deps{
		Data: gd, Quests: qRepo, Daily: daily, NowFn: func() time.Time { return now }, Roll: func(int) int { return 0 }, Logger: zap.NewNop(),
	})
	angelSvc.SetEncounterRate(100)

	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(charRepo)
	svc.SetNowFunc(func() time.Time { return now })
	svc.SetAngelQuestGate(angelSvc)
	return svc, angelSvc, qRepo, daily, char, &now
}

func TestFIX103B_OfferGateRejectsNoOfferMismatchAndExpired(t *testing.T) {
	svc, angelSvc, qRepo, daily, char, now := setupAngelPartB(t)
	ctx := context.Background()

	svcNoGate := NewService(qRepo, zap.NewNop())
	svcNoGate.SetGameDataManager(svc.gameDataManager)
	svcNoGate.SetCharacterRepository(svc.charRepo)
	if _, _, _, err := svcNoGate.AcceptQuestWithFeeInfo(ctx, char.ID, 9000, nil); err == nil {
		t.Fatal("type-12 quest must be rejected when angelGate is nil")
	}

	if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9000, nil); err == nil {
		t.Fatal("type-12 quest must be rejected when there is no offer")
	}

	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9000, nil); err == nil {
		t.Fatal("type-12 quest must be rejected when questID does not match current offer")
	}
	if _, ok := angelSvc.PeekOffer(char.ID); !ok {
		t.Fatal("mismatched accept attempt must preserve valid offer")
	}

	*now = now.Add(appangel.OfferTTL + time.Second)
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9013, nil); err == nil {
		t.Fatal("expired angel offer (>10m) must be rejected")
	}
	if used, _ := daily.GetDailyUse(ctx, char.ID, appangel.DailyCounterKey, gametime.StartOfDay(*now)); used != 0 {
		t.Fatalf("rejected accepts must consume 0 daily turns, got %d", used)
	}
}

func TestFIX103B_ConcurrentAcceptDailyLimitRollbackAndAbandon(t *testing.T) {
	svc, angelSvc, qRepo, daily, char, now := setupAngelPartB(t)
	ctx := context.Background()

	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	var wg sync.WaitGroup
	var mu sync.Mutex
	okCount := 0
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9013, nil); err == nil {
				mu.Lock()
				okCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okCount != 1 {
		t.Fatalf("concurrent accept must succeed exactly once, got %d", okCount)
	}
	if used, _ := daily.GetDailyUse(ctx, char.ID, appangel.DailyCounterKey, gametime.StartOfDay(*now)); used != 1 {
		t.Fatalf("expected 1 daily turn consumed, got %d", used)
	}

	if err := svc.AbandonQuest(ctx, char.ID, 9013); err != nil {
		t.Fatalf("AbandonQuest(9013): %v", err)
	}
	if used, _ := daily.GetDailyUse(ctx, char.ID, appangel.DailyCounterKey, gametime.StartOfDay(*now)); used != 1 {
		t.Fatalf("abandoning angel quest must NOT refund daily turn, got %d", used)
	}

	qRepo.failSave = true
	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9013, nil); err == nil {
		t.Fatal("expected save failure")
	}
	if used, _ := daily.GetDailyUse(ctx, char.ID, appangel.DailyCounterKey, gametime.StartOfDay(*now)); used != 1 {
		t.Fatalf("save failure must refund daily turn back to 1, got %d", used)
	}
	if _, ok := angelSvc.PeekOffer(char.ID); !ok {
		t.Fatal("save failure must keep offer valid for retry")
	}
	qRepo.failSave = false

	for turn := 2; turn <= 3; turn++ {
		angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
		if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9013, nil); err != nil {
			t.Fatalf("turn %d accept failed: %v", turn, err)
		}
		if err := svc.AbandonQuest(ctx, char.ID, 9013); err != nil {
			t.Fatalf("turn %d abandon failed: %v", turn, err)
		}
	}

	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	if _, ok := angelSvc.PeekOffer(char.ID); ok {
		t.Fatal("4th roll on same day must not create offer when daily limit is reached")
	}
	*now = now.Add(24 * time.Hour)
	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	if _, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9013, nil); err != nil {
		t.Fatalf("next day accept must succeed: %v", err)
	}
}

func TestFIX103B_RepeatableType12QuestStartsFromZero(t *testing.T) {
	svc, angelSvc, qRepo, _, char, _ := setupAngelPartB(t)
	ctx := context.Background()

	qRepo.completed[9013] = time.Now()
	completed, err := svc.GetCompletedQuestIDs(ctx, char.ID)
	if err != nil {
		t.Fatalf("GetCompletedQuestIDs: %v", err)
	}
	for _, id := range completed {
		if id == 9013 {
			t.Fatal("type-12 quest 9013 must be excluded from GetCompletedQuestIDs")
		}
	}

	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	if offer, ok := angelSvc.PeekOffer(char.ID); !ok || offer.QuestID != 9013 {
		t.Fatalf("expected offer 9013, got %+v (%v)", offer, ok)
	}
	qp, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9013, []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 78, Required: 10, Current: 0}})
	if err != nil {
		t.Fatalf("accept failed: %v", err)
	}
	qp.Objectives[0].Current = 10
	_ = qRepo.Update(ctx, qp)
	if _, _, err := svc.CompleteQuest(ctx, char.ID, 9013); err != nil {
		t.Fatalf("CompleteQuest(9013): %v", err)
	}
	if _, err := qRepo.FindByCharacterAndQuest(ctx, char.ID, 9013); !errors.Is(err, pkgerrors.ErrNotFound) {
		t.Fatalf("completed type-12 quest row must be deleted for repeatability, got err=%v", err)
	}

	angelSvc.OnWildBattleVictory(ctx, []int64{char.ID}, []int{char.Level})
	qp2, _, _, err := svc.AcceptQuestWithFeeInfo(ctx, char.ID, 9013, []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 78, Required: 10, Current: 0}})
	if err != nil {
		t.Fatalf("re-accepting completed type-12 quest failed: %v", err)
	}
	if qp2.Objectives[0].Current != 0 {
		t.Fatalf("re-accepted type-12 quest must start at progress 0, got %d", qp2.Objectives[0].Current)
	}
}
