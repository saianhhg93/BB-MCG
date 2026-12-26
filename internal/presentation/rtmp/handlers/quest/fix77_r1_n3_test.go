// FIX_77_R1 tests: N3 loop quest completion advances both achievement types (1 & 16) while
// incrementing DailyAct task 19 only once; N6 TakeCBQuest sends RuleErrorMessage via onSystemMidMsg.
package quest

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	appachievement "mcgame-server/internal/application/achievement"
	appactivity "mcgame-server/internal/application/activity"
	appevents "mcgame-server/internal/application/events"
	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainachievement "mcgame-server/internal/domain/achievement"
	domainchar "mcgame-server/internal/domain/character"
	domaindailyact "mcgame-server/internal/domain/dailyact"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type r1AchRepo struct {
	mu   sync.Mutex
	rows map[int64]*domainachievement.Progress
}

func (r *r1AchRepo) GetProgressByCharacter(_ context.Context, _ int64) ([]*domainachievement.Progress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainachievement.Progress, 0, len(r.rows))
	for _, p := range r.rows {
		cp := *p
		out = append(out, &cp)
	}
	return out, nil
}

func (r *r1AchRepo) UpsertProgress(_ context.Context, p *domainachievement.Progress) (*domainachievement.Progress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rows == nil {
		r.rows = map[int64]*domainachievement.Progress{}
	}
	cp := *p
	r.rows[cp.AchievementID] = &cp
	return &cp, nil
}

func (r *r1AchRepo) MarkCompleted(_ context.Context, _, aid int64, at time.Time) (*domainachievement.Progress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.rows[aid]
	if p != nil {
		p.IsCompleted = true
		p.CompletedAt = &at
	}
	return p, nil
}

func (r *r1AchRepo) MarkClaimed(_ context.Context, _, aid int64, at time.Time) (*domainachievement.Progress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.rows[aid]
	if p != nil {
		p.IsClaimed = true
		p.ClaimedAt = &at
	}
	return p, nil
}

func (r *r1AchRepo) ListClaimedCounts(_ context.Context, _ int64) (map[int64]int, error) {
	return map[int64]int{}, nil
}

type r1DailyActRepo struct {
	mu  sync.Mutex
	rec *domaindailyact.DailyActRecord
}

func (r *r1DailyActRepo) ensure(charID int64, day time.Time) *domaindailyact.DailyActRecord {
	if r.rec == nil {
		r.rec = &domaindailyact.DailyActRecord{
			CharacterID: charID,
			Day:         day,
			TaskCounts:  map[string]int{},
		}
	}
	return r.rec
}

func (r *r1DailyActRepo) Get(_ context.Context, charID int64, day time.Time) (*domaindailyact.DailyActRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := r.ensure(charID, day)
	cp := *rec
	cp.TaskCounts = map[string]int{}
	for k, v := range rec.TaskCounts {
		cp.TaskCounts[k] = v
	}
	return &cp, nil
}

func (r *r1DailyActRepo) TouchLogin(context.Context, int64, time.Time, time.Time) (bool, time.Time, error) {
	return false, time.Time{}, nil
}

func (r *r1DailyActRepo) AddOnlineSeconds(context.Context, int64, time.Time, int) (int, error) {
	return 0, nil
}

func (r *r1DailyActRepo) IncrementTask(_ context.Context, charID int64, day time.Time, taskID string, countDelta, actDelta int) (int, int, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := r.ensure(charID, day)
	rec.TaskCounts[taskID] += countDelta
	rec.VitalityPoints += actDelta
	return rec.TaskCounts[taskID], rec.VitalityPoints, false, nil
}

func (r *r1DailyActRepo) ClaimAward(context.Context, int64, time.Time, int16) (bool, int, error) {
	return false, 0, nil
}

func (r *r1DailyActRepo) RevertAward(context.Context, int64, time.Time, int16) (bool, error) {
	return false, nil
}

func (r *r1DailyActRepo) SpendActivity(context.Context, int64, time.Time, int) (bool, int, error) {
	return false, 0, nil
}

func (r *r1DailyActRepo) RefundActivity(context.Context, int64, time.Time, int) (int, error) {
	return 0, nil
}

type r1LoopRepo struct {
	mu     sync.Mutex
	states map[int]*domainquest.LoopState
}

func (r *r1LoopRepo) GetAll(_ context.Context, _ int64) ([]*domainquest.LoopState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.LoopState, 0, len(r.states))
	for _, st := range r.states {
		cp := *st
		out = append(out, &cp)
	}
	return out, nil
}

func (r *r1LoopRepo) Upsert(_ context.Context, st *domainquest.LoopState) (*domainquest.LoopState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.states == nil {
		r.states = map[int]*domainquest.LoopState{}
	}
	cp := *st
	r.states[cp.LoopID] = &cp
	return &cp, nil
}

func (r *r1LoopRepo) Deactivate(_ context.Context, _ int64, lid int) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	st := r.states[lid]
	if st == nil {
		return false, nil
	}
	st.Active = false
	st.ActiveQuestID = 0
	return true, nil
}

type r1QuestRepo struct {
	domainquest.Repository
	mu     sync.Mutex
	nextID int64
	rows   []*domainquest.QuestProgress
}

func (r *r1QuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, qp := range r.rows {
		if qp.QuestID == qid {
			return qp, nil
		}
	}
	return nil, nil
}

func (r *r1QuestRepo) FindActiveByCharacter(_ context.Context, _ int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainquest.QuestProgress
	for _, qp := range r.rows {
		if qp.Status == domainquest.QuestStatusActive {
			out = append(out, qp)
		}
	}
	return out, nil
}

func (r *r1QuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

func (r *r1QuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}

func (r *r1QuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	qp.ID = r.nextID
	r.rows = append(r.rows, qp)
	return nil
}

func (r *r1QuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, cur := range r.rows {
		if cur.ID == qp.ID {
			r.rows[i] = qp
			return nil
		}
	}
	return nil
}

func (r *r1QuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, cur := range r.rows {
		if cur.ID == id {
			r.rows = append(r.rows[:i], r.rows[i+1:]...)
			return nil
		}
	}
	return nil
}

type r1CharRepo struct {
	domainchar.Repository
	c *domainchar.Character
}

func (r *r1CharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}

type r1EmptyItemRepo struct {
	domainitem.Repository
}

func (r *r1EmptyItemRepo) FindByCharacterAndSlotType(context.Context, int64, domainitem.SlotType) ([]*domainitem.Item, error) {
	return nil, nil
}

func (r *r1EmptyItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}

func (r *r1EmptyItemRepo) CountBySlotType(context.Context, int64, domainitem.SlotType) (int, error) {
	return 0, nil
}

func (r *r1CharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}

func TestFIX77R1_N3_FinishLoopQuestAdvancesAchievementsAndSingleDailyAct(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	l4, _ := json.Marshal(models.QuestLoopTemplate{ID: 4, Name: "Trị An", Num: 10, Refresh: 600, MinLevel: 1, MaxLevel: 160})
	q4001, _ := json.Marshal(models.QuestTemplate{ID: 4001, Name: "Trị An 1", Type: 7, SubType: "7-4", MinLevel: 1, MaxLevel: 160, Gender: 2})
	a1, _ := json.Marshal(models.AchievementTemplate{ID: 1001, Enable: 1})
	a2, _ := json.Marshal(models.AchievementTemplate{ID: 1002, Enable: 1})
	ar1, _ := json.Marshal(models.AchievementRequireTemplate{ID: 1, Aid: 1001, Type: 1, Num: 10})
	ar2, _ := json.Marshal(models.AchievementRequireTemplate{ID: 2, Aid: 1002, Type: 16, Num: 10})
	d19, _ := json.Marshal(models.DiaryTemplate{ID: 19, Max: 10, Act: 5})
	_ = gd.GetCache().LoadTable(models.TableQuestLoop, []json.RawMessage{l4})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q4001})
	_ = gd.GetCache().LoadTable(models.TableAchievement, []json.RawMessage{a1, a2})
	_ = gd.GetCache().LoadTable(models.TableAchievementRequire, []json.RawMessage{ar1, ar2})
	_ = gd.GetCache().LoadTable(models.TableDiary, []json.RawMessage{d19})

	bus := appevents.NewBus(zap.NewNop())
	achRepo := &r1AchRepo{}
	achSvc := appachievement.NewService(achRepo, zap.NewNop())
	achSvc.SetGameDataManager(gd)
	achSvc.SetEventBus(bus)

	daRepo := &r1DailyActRepo{}
	daSvc := appactivity.NewDailyActService(daRepo, nil, nil, gd, zap.NewNop())
	bus.Register(daSvc)

	c := domainchar.NewCharacter(uuid.New(), "LoopAch", 1, 0)
	c.ID, c.Level, c.BagSlots = 1, 100, 60
	charRepo := &r1CharRepo{c: c}
	itemSvc := appitem.NewService(&r1EmptyItemRepo{}, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	qRepo := &r1QuestRepo{}
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gd)
	qs.SetCharacterRepository(charRepo)
	qs.SetLoopRepository(&r1LoopRepo{})

	h := NewHandler(qs, zap.NewNop())
	h.SetGameDataManager(gd)
	h.SetItemService(itemSvc)
	h.SetEventBus(bus)

	tr := &notifyTestTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	rpcCtx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	if _, _, err := qs.TakeLoop(rpcCtx.Context, c.ID, 4); err != nil {
		t.Fatal(err)
	}
	res, err := h.FinishQuest(rpcCtx, []interface{}{float64(4001)})
	if err != nil {
		t.Fatalf("FinishQuest error: %v", err)
	}
	if m, ok := res.(map[string]interface{}); !ok || m["flag"] != true {
		t.Fatalf("FinishQuest failed: %#v", res)
	}

	if p1 := achRepo.rows[1001]; p1 == nil || p1.Progress != 1 {
		t.Fatalf("achievement type 1 progress = %#v, want 1", p1)
	}
	if p2 := achRepo.rows[1002]; p2 == nil || p2.Progress != 1 {
		t.Fatalf("achievement type 16 progress = %#v, want 1", p2)
	}
	if daRepo.rec == nil || daRepo.rec.TaskCounts["19"] != 1 {
		t.Fatalf("daily act task 19 count = %#v, want 1", daRepo.rec)
	}
}

func TestFIX77R1_N6_TakeCBQuestSendsRuleErrorMessage(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	var raw []json.RawMessage
	for i := 1; i <= 5; i++ {
		b, _ := json.Marshal(models.QuestTemplate{ID: int64(9500 + i), Name: "CB", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2})
		raw = append(raw, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuest, raw)

	c := domainchar.NewCharacter(uuid.New(), "CBLimit", 1, 0)
	c.ID, c.Level = 1, 50
	qRepo := &r1QuestRepo{}
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gd)
	qs.SetCharacterRepository(&r1CharRepo{c: c})
	qs.SaveCallBoardSession(c.ID, []int{9501, 9502, 9503, 9504, 9505})

	h := NewHandler(qs, zap.NewNop())
	h.SetGameDataManager(gd)
	tr := &notifyTestTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	rpcCtx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	for i := 0; i < 4; i++ {
		res, err := h.TakeCBQuest(rpcCtx, []interface{}{float64(i)})
		if err != nil || res.(map[string]interface{})["f"] != true {
			t.Fatalf("TakeCBQuest(%d) failed: %#v err=%v", i, res, err)
		}
	}
	res5, err := h.TakeCBQuest(rpcCtx, []interface{}{float64(4)})
	if err != nil || res5.(map[string]interface{})["f"] != false {
		t.Fatalf("5th TakeCBQuest must fail: %#v err=%v", res5, err)
	}
	found := false
	for _, call := range tr.calls {
		if call.method == "onSystemMidMsg" && len(call.args) > 0 && call.args[0] == appquest.MsgCallBoardLimitReached {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected onSystemMidMsg %q, got calls=%#v", appquest.MsgCallBoardLimitReached, tr.calls)
	}
}
