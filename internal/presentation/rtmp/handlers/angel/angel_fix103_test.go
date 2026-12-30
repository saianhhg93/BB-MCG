// FIX_103 Part A RED tests for Eva menu timing, stale menu protection, decline behavior and accept callbacks.
package angel

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	appangel "mcgame-server/internal/application/angel"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type spyCB struct {
	method string
	args   []interface{}
}

type spyTransport struct {
	mu  sync.Mutex
	cbs []spyCB
}

func (t *spyTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cbs = append(t.cbs, spyCB{method: method, args: args})
	return nil
}

func (t *spyTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *spyTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *spyTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *spyTransport) Close() error                                          { return nil }
func (t *spyTransport) Kind() string                                          { return "rtmp" }

func (t *spyTransport) snapshot() []spyCB {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]spyCB, len(t.cbs))
	copy(out, t.cbs)
	return out
}

type memAngelCharRepo struct {
	char *domainchar.Character
}

func (r *memAngelCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *r.char
	return &cp, nil
}
func (r *memAngelCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *memAngelCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *memAngelCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *memAngelCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *memAngelCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.char = &cp
	return nil
}
func (r *memAngelCharRepo) Delete(context.Context, int64) error { return nil }
func (r *memAngelCharRepo) ExistsByName(context.Context, string) (bool, error) {
	return false, nil
}
func (r *memAngelCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *memAngelCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *memAngelCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type memAngelQuestRepo struct {
	mu     sync.Mutex
	nextID int64
	active map[int]*domainquest.QuestProgress
}

func newMemAngelQuestRepo() *memAngelQuestRepo {
	return &memAngelQuestRepo{nextID: 1, active: make(map[int]*domainquest.QuestProgress)}
}

func (r *memAngelQuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	qp.ID = r.nextID
	r.nextID++
	cp := *qp
	r.active[qp.QuestID] = &cp
	return nil
}
func (r *memAngelQuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *qp
	r.active[qp.QuestID] = &cp
	return nil
}
func (r *memAngelQuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, v := range r.active {
		if v.ID == id {
			delete(r.active, k)
		}
	}
	return nil
}
func (r *memAngelQuestRepo) FindByID(_ context.Context, id int64) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, v := range r.active {
		if v.ID == id {
			cp := *v
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}
func (r *memAngelQuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, questID int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.active[questID]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	cp := *v
	return &cp, nil
}
func (r *memAngelQuestRepo) FindActiveByCharacter(_ context.Context, charID int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.QuestProgress, 0)
	for _, v := range r.active {
		if v.CharacterID == charID && v.Status == domainquest.QuestStatusActive {
			cp := *v
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *memAngelQuestRepo) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *memAngelQuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *memAngelQuestRepo) RecordHistory(context.Context, *domainquest.QuestHistory) error {
	return nil
}
func (r *memAngelQuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}

type memAngelDaily struct {
	mu   sync.Mutex
	used map[string]int
}

func (d *memAngelDaily) key(charID int64, itemID int, day time.Time) string {
	return fmt.Sprintf("%d:%d:%s", charID, itemID, day.Format("2006-01-02"))
}
func (d *memAngelDaily) ConsumeDailyUse(_ context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, itemID, day)
	if d.used[k] >= limit {
		return false, nil
	}
	d.used[k]++
	return true, nil
}
func (d *memAngelDaily) RefundDailyUse(_ context.Context, charID int64, itemID int, day time.Time, amount int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, itemID, day)
	d.used[k] -= amount
	return nil
}

type spyAcceptedPusher struct {
	calls   int
	questID int
}

func (p *spyAcceptedPusher) PushQuestAcceptedCallbacks(_ *rtmp.RPCContext, _ int64, questID, _ int, _ *domainquest.QuestProgress, _ *domainchar.Character, _ appquest.AcceptFeeInfo) {
	p.calls++
	p.questID = questID
}

func TestFIX103A_MenuOnlyAfterBattleClearsAndDeclineKeepsTurn(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	b, _ := json.Marshal(models.QuestTemplate{
		ID: 9012, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-1",
		MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 272,
		AwardExpRe: -1, MoneyType: 2, Gender: 2, ReqClass: "all",
		StartText: "Ta là Thiên Sứ Eva!",
	})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{b})

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	char := domainchar.NewCharacter(uuid.New(), "Hero", 1, 0)
	char.ID = 77
	char.Level = 30
	charRepo := &memAngelCharRepo{char: char}
	qRepo := newMemAngelQuestRepo()
	daily := &memAngelDaily{used: map[string]int{}}

	angelSvc := appangel.NewService(appangel.Deps{
		Data: gd, Quests: qRepo, Daily: daily, NowFn: func() time.Time { return now }, Roll: func(int) int { return 0 }, Logger: zap.NewNop(),
	})
	angelSvc.SetEncounterRate(100)

	questSvc := appquest.NewService(qRepo, zap.NewNop())
	questSvc.SetGameDataManager(gd)
	questSvc.SetCharacterRepository(charRepo)
	questSvc.SetAngelQuestGate(angelSvc)

	srv := rtmp.NewServer(config.RTMPConfig{}, zap.NewNop(), rtmp.NewRPCDispatcher(zap.NewNop()))
	conn := rtmp.NewConnection(77, nil, nil, zap.NewNop())
	tr := &spyTransport{}
	conn.SetTransport(tr)
	conn.SetCharacter("77")
	conn.SetSceneInfo(40, 77)
	conn.SetBattleID("b1")
	srv.RegisterConnection(conn)

	pusher := &spyAcceptedPusher{}
	h := NewHandler(Deps{
		Angel: angelSvc, Quests: questSvc, Callbacks: pusher, Data: gd, Server: srv, Logger: zap.NewNop(),
	})

	angelSvc.OnWildBattleVictory(context.Background(), []int64{77}, []int{30})
	h.AfterBattle(context.Background(), 77)
	if len(tr.snapshot()) != 0 {
		t.Fatal("must not send Eva menu while player is still in battle")
	}

	conn.ClearBattle()
	h.AfterBattle(context.Background(), 77)
	cbs := tr.snapshot()
	if len(cbs) != 1 || cbs[0].method != "onList" {
		t.Fatalf("expected 1 onList callback after battle clears, got %+v", cbs)
	}
	if cbs[0].args[0] != appangel.EvaNPCID || cbs[0].args[1] != appangel.EvaNPCName || cbs[0].args[2] != "Ta là Thiên Sứ Eva!" {
		t.Fatalf("unexpected onList header: %+v", cbs[0].args[:3])
	}

	h.AfterBattle(context.Background(), 77)
	if len(tr.snapshot()) != 1 {
		t.Fatal("duplicate AfterBattle must not double-send onList")
	}

	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "77", Connection: conn}
	if !h.Script(ctx, 77, "angel_decline") {
		t.Fatal("angel_decline must be handled")
	}
	if daily.used[daily.key(77, appangel.DailyCounterKey, gametime.StartOfDay(now))] != 0 {
		t.Fatal("declining Eva must not consume daily turn")
	}

	if !h.Script(ctx, 77, "angel_accept_9000") {
		t.Fatal("stale angel_accept_9000 must be handled")
	}
	if pusher.calls != 0 {
		t.Fatal("stale angel_accept_9000 must not accept when offer is 9012")
	}
	if !h.Script(ctx, 77, "angel_accept_9012") {
		t.Fatal("angel_accept_9012 must be handled")
	}
	if pusher.calls != 1 || pusher.questID != 9012 {
		t.Fatalf("expected PushQuestAcceptedCallbacks(9012), got calls=%d qid=%d", pusher.calls, pusher.questID)
	}
}
