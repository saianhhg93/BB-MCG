// FIX_89 Part B tests: Mat Dao scrolls 128 (60m) and 2137 (240m), solo/group guards, clicked slot, rollback, and Quest 4638 + NPC 300.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appevents "mcgame-server/internal/application/events"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fakeTunnelScrollRunner struct {
	hasRun    bool
	failErr   error
	called    int
	lastChar  int64
	lastDur   time.Duration
}

func (f *fakeTunnelScrollRunner) HasActiveRun(_ int64) bool {
	return f.hasRun
}

func (f *fakeTunnelScrollRunner) EnterMatDaoByScroll(_ *rtmp.RPCContext, charID int64, duration time.Duration) error {
	f.called++
	f.lastChar = charID
	f.lastDur = duration
	if f.failErr != nil {
		return f.failErr
	}
	f.hasRun = true
	return nil
}

type staticTunnelGroupRepo struct {
	group *domaingroup.Group
}

func (r *staticTunnelGroupRepo) Create(_ context.Context, g *domaingroup.Group) (*domaingroup.Group, error) {
	r.group = g
	return g, nil
}
func (r *staticTunnelGroupRepo) FindByID(context.Context, int64) (*domaingroup.Group, error) {
	return r.group, nil
}
func (r *staticTunnelGroupRepo) FindByMember(context.Context, int64) (*domaingroup.Group, error) {
	return r.group, nil
}
func (r *staticTunnelGroupRepo) Update(context.Context, *domaingroup.Group) error { return nil }
func (r *staticTunnelGroupRepo) Delete(context.Context, int64) error              { return nil }
func (r *staticTunnelGroupRepo) ListByMap(context.Context, int) ([]*domaingroup.Group, error) {
	return nil, nil
}

type scrollTestItemUsedListener struct {
	itemIDs []int64
}

func (l *scrollTestItemUsedListener) OnItemUsed(_ context.Context, _ int64, itemID int64, _ int) error {
	l.itemIDs = append(l.itemIDs, itemID)
	return nil
}

func newTunnelScrollHarness(t *testing.T, level int, g *domaingroup.Group) (*Handler, *appitem.Service, *memrepo.Items, *fakeTunnelScrollRunner, *scrollTestItemUsedListener, *rtmp.RPCContext, *[]string) {
	t.Helper()
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)
	rawItems := []models.ItemTemplateTemplate{
		{ID: 128, Name: "Sách Dịch Chuyển Mật Đạo", Type: 500, UseType: 1, StackMax: 99999},
		{ID: 2137, Name: "Sách Dịch Chuyển Mật Đạo 4 Giờ", Type: 500, UseType: 1, StackMax: 99999},
	}
	b, _ := json.Marshal(rawItems)
	var rows []json.RawMessage
	_ = json.Unmarshal(b, &rows)
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, rows); err != nil {
		t.Fatalf("load items: %v", err)
	}

	char := domainchar.NewCharacter(uuid.New(), "ScrollHero", 1, 0)
	char.ID = 77
	char.Level = level
	char.BagSlots = 60
	charRepo := memrepo.NewCharacters(char)

	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)
	charSvc := appchar.NewService(charRepo, logger)

	h := NewHandler(itemSvc, nil, charSvc, nil, gd, logger)
	runner := &fakeTunnelScrollRunner{}
	h.SetTunnelScrollRunner(runner)
	groupRepo := &staticTunnelGroupRepo{group: g}
	h.SetGroupService(appgroup.NewService(groupRepo))

	listener := &scrollTestItemUsedListener{}
	bus := appevents.NewBus(logger)
	bus.Register(listener)
	h.SetEventBus(bus)

	var msgs []string
	h.sendCallbackFn = func(_ *rtmp.Connection, method string, args ...interface{}) error {
		if (method == "onSystemMidMsgOrNote" || method == "onSystemMidMsg" || method == "onSystemSay") && len(args) > 0 {
			if s, ok := args[0].(string); ok {
				msgs = append(msgs, s)
			}
		}
		return nil
	}

	conn := rtmp.NewConnection(77, nil, nil, logger)
	conn.SetCharacter("77")
	conn.SetSceneInfo(15, 77)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 77, CharacterID: "77", Connection: conn}
	return h, itemSvc, itemRepo, runner, listener, ctx, &msgs
}

func addScrollStack(t *testing.T, repo *memrepo.Items, templateID, slotIdx, count int) *domainitem.Item {
	t.Helper()
	it := &domainitem.Item{
		CharacterID: 77,
		TemplateID:  templateID,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   slotIdx,
		StackCount:  count,
	}
	if err := repo.Create(context.Background(), it); err != nil {
		t.Fatalf("create scroll: %v", err)
	}
	return it
}

func TestMatDaoScroll_DurationsClickedSlotAndEventBus(t *testing.T) {
	h, _, repo, runner, listener, ctx, _ := newTunnelScrollHarness(t, 30, nil)
	s1 := addScrollStack(t, repo, 128, 0, 2)
	s2 := addScrollStack(t, repo, 128, 1, 3)

	resp, err := h.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(s2.ID)})
	if err != nil {
		t.Fatalf("UseItem(128): %v", err)
	}
	if m, _ := resp.(map[string]interface{}); m["success"] != true {
		t.Fatalf("expected success=true, got %v", resp)
	}
	if runner.called != 1 || runner.lastDur != 60*time.Minute {
		t.Fatalf("runner got called=%d dur=%v, want 1 / 60m", runner.called, runner.lastDur)
	}
	got1, _ := repo.FindByID(context.Background(), s1.ID)
	got2, _ := repo.FindByID(context.Background(), s2.ID)
	if got1.StackCount != 2 || got2.StackCount != 2 {
		t.Fatalf("wrong slot deducted: s1=%d s2=%d, want 2 / 2", got1.StackCount, got2.StackCount)
	}
	if len(listener.itemIDs) != 1 || listener.itemIDs[0] != 128 {
		t.Fatalf("expected EmitItemUsed(128), got %v", listener.itemIDs)
	}

	h4, _, repo4, runner4, listener4, ctx4, _ := newTunnelScrollHarness(t, 30, nil)
	s4 := addScrollStack(t, repo4, 2137, 0, 1)
	resp4, err := h4.UseItem(ctx4, []interface{}{float64(1), float64(-1), float64(s4.ID)})
	if err != nil {
		t.Fatalf("UseItem(2137): %v", err)
	}
	if m, _ := resp4.(map[string]interface{}); m["success"] != true {
		t.Fatalf("expected success=true for 2137, got %v", resp4)
	}
	if runner4.called != 1 || runner4.lastDur != 240*time.Minute {
		t.Fatalf("runner4 got called=%d dur=%v, want 1 / 240m", runner4.called, runner4.lastDur)
	}
	if _, err := repo4.FindByID(context.Background(), s4.ID); err == nil {
		t.Fatal("expected single scroll 2137 to be deleted after use")
	}
	if len(listener4.itemIDs) != 1 || listener4.itemIDs[0] != 2137 {
		t.Fatalf("expected EmitItemUsed(2137), got %v", listener4.itemIDs)
	}
}

func TestMatDaoScroll_RefusedInGroupActiveAndAFK(t *testing.T) {
	for _, afk := range []bool{false, true} {
		g := &domaingroup.Group{
			ID:       1,
			LeaderID: 88,
			Members: []domaingroup.Member{
				{CharID: 88, IsLeader: true},
				{CharID: 77, AFK: afk},
			},
		}
		h, _, repo, runner, _, ctx, msgs := newTunnelScrollHarness(t, 50, g)
		s := addScrollStack(t, repo, 128, 0, 2)
		resp, err := h.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(s.ID)})
		if err != nil {
			t.Fatalf("afk=%v UseItem err: %v", afk, err)
		}
		if m, _ := resp.(map[string]interface{}); m["success"] != false {
			t.Fatalf("afk=%v expected refusal, got %v", afk, resp)
		}
		if runner.called != 0 {
			t.Fatalf("afk=%v runner should not be called", afk)
		}
		got, _ := repo.FindByID(context.Background(), s.ID)
		if got.StackCount != 2 {
			t.Fatalf("afk=%v scroll consumed: %d", afk, got.StackCount)
		}
		if len(g.Members) != 2 {
			t.Fatalf("afk=%v player must remain in group", afk)
		}
		want := "Không thể dùng Sách Dịch Chuyển Mật Đạo khi đang ở trong nhóm."
		found := false
		for _, msg := range *msgs {
			if msg == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("afk=%v expected message %q, got %v", afk, want, *msgs)
		}
	}
}

func TestMatDaoScroll_RefusedInRunInBattleLowLevelAndRollback(t *testing.T) {
	t.Run("already in run", func(t *testing.T) {
		h, _, repo, runner, _, ctx, _ := newTunnelScrollHarness(t, 50, nil)
		runner.hasRun = true
		s := addScrollStack(t, repo, 128, 0, 1)
		h.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(s.ID)})
		got, _ := repo.FindByID(context.Background(), s.ID)
		if got == nil || got.StackCount != 1 || runner.called != 0 {
			t.Fatalf("in-run scroll should stay untouched: got=%v called=%d", got, runner.called)
		}
	})

	t.Run("level below 10", func(t *testing.T) {
		h, _, repo, runner, _, ctx, _ := newTunnelScrollHarness(t, 9, nil)
		s := addScrollStack(t, repo, 128, 0, 1)
		h.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(s.ID)})
		got, _ := repo.FindByID(context.Background(), s.ID)
		if got == nil || got.StackCount != 1 || runner.called != 0 {
			t.Fatalf("low-level scroll should stay untouched: got=%v called=%d", got, runner.called)
		}
	})

	t.Run("in battle", func(t *testing.T) {
		h, _, repo, runner, _, ctx, _ := newTunnelScrollHarness(t, 50, nil)
		ctx.Connection.SetBattleID("b1")
		s := addScrollStack(t, repo, 128, 0, 1)
		h.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(s.ID)})
		got, _ := repo.FindByID(context.Background(), s.ID)
		if got == nil || got.StackCount != 1 || runner.called != 0 {
			t.Fatalf("in-battle scroll should stay untouched: got=%v called=%d", got, runner.called)
		}
	})

	t.Run("CreateRun error refunds scroll", func(t *testing.T) {
		h, _, repo, runner, _, ctx, _ := newTunnelScrollHarness(t, 50, nil)
		runner.failErr = errors.New("forced create failure")
		s := addScrollStack(t, repo, 128, 0, 1)
		resp, err := h.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(s.ID)})
		if err != nil {
			t.Fatalf("UseItem err: %v", err)
		}
		if m, _ := resp.(map[string]interface{}); m["success"] != false {
			t.Fatalf("expected failure response, got %v", resp)
		}
		items, _ := repo.FindByCharacterAndSlotType(context.Background(), 77, domainitem.SlotTypeBag)
		if len(items) != 1 || items[0].TemplateID != 128 || items[0].StackCount != 1 || items[0].SlotIndex != 0 {
			t.Fatalf("scroll must be restored on failure, got %+v", items)
		}
	})
}
