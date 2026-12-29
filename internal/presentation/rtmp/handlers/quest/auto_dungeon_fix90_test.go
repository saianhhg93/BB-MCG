// FIX_90 Part D handler tests: TaskSweepSure short-args guard and auto-dungeon RPC callbacks.
package quest

import (
	"context"
	"testing"
	"time"

	"mcgame-server/internal/application/autodungeon"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type adHandlerFeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *adHandlerFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *adHandlerFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *adHandlerFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, s := range r.states {
		out = append(out, s)
	}
	return out, nil
}
func (r *adHandlerFeatRepo) UpsertCharacterFeatureState(_ context.Context, s *domainfeature.CharacterFeatureState) error {
	r.states[s.FeatureKey] = s
	return nil
}
func (r *adHandlerFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *adHandlerFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *adHandlerFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *adHandlerFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type adHandlerStore struct {
	reserved map[string]bool
}

func (s *adHandlerStore) ReserveAutoDungeon(_ context.Context, _ int64, d, day string) (bool, error) {
	k := d + "|" + day
	if s.reserved[k] {
		return false, nil
	}
	s.reserved[k] = true
	return true, nil
}
func (s *adHandlerStore) ReleaseAutoDungeon(_ context.Context, _ int64, d, day string) (bool, error) {
	k := d + "|" + day
	if !s.reserved[k] {
		return false, nil
	}
	delete(s.reserved, k)
	return true, nil
}
func (s *adHandlerStore) HasClearedDungeon(context.Context, int64, string, int) (bool, error) {
	return true, nil
}

type adHandlerRuns struct{}

func (adHandlerRuns) ActiveRunForChar(int64) (*dungeonrun.Run, bool) { return nil, false }
func (adHandlerRuns) RewardedToday(context.Context, dungeonrun.DungeonSpec, []int64) ([]int64, error) {
	return nil, nil
}

func TestFix90D_TaskSweepSureShortArgsNoPanic(t *testing.T) {
	logger := zap.NewNop()
	h := NewHandler(nil, logger)
	h.SetAutoTaskSweepService(appquest.NewAutoTaskSweepService(nil, nil, nil))
	conn := infrartmp.NewConnection(1, nil, nil, logger)
	ctx := &infrartmp.RPCContext{
		Context:     context.Background(),
		ConnID:      1,
		CharacterID: "100",
		Connection:  conn,
	}

	for _, args := range [][]interface{}{
		{float64(101)},
		{float64(101), false},
	} {
		resp, err := h.TaskSweepSure(ctx, args)
		if err != nil {
			t.Fatalf("TaskSweepSure(%v) unexpected err: %v", args, err)
		}
		m, ok := resp.(map[string]interface{})
		if !ok || m["taskId"] != 0 {
			t.Fatalf("TaskSweepSure(%v) expected taskId=0, got %#v", args, resp)
		}
	}
}

func TestFix90D_AutoDungeonHandlersEndToEnd(t *testing.T) {
	logger := zap.NewNop()
	char := domainchar.NewCharacter(uuid.New(), "HandlerHero", 1, 0)
	char.ID = 100
	char.Level = 120
	char.MoneyBind = 500000
	char.Money = 200000
	char.Gold = 100
	char.SetBagSlotNum(1)

	charRepo := &lifecycleTestCharacterRepo{char: char}
	itemRepo := newLifecycleTestItemRepo()
	_ = itemRepo.Create(context.Background(), &domainitem.Item{
		CharacterID: char.ID, TemplateID: 3018, ItemType: domainitem.ItemTypeConsumable,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
	})
	_ = itemRepo.Create(context.Background(), &domainitem.Item{
		CharacterID: char.ID, TemplateID: 6104, ItemType: domainitem.ItemTypeConsumable,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1,
	})

	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetCharacterRepository(charRepo)
	featRepo := &adHandlerFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	store := &adHandlerStore{reserved: map[string]bool{}}
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, gametime.ICT)
	adSvc := autodungeon.NewService(featRepo, charRepo, store, adHandlerRuns{}, itemSvc, nil, logger)
	adSvc.SetClock(func() time.Time { return now })
	adSvc.SetRollFunc(func() float64 { return 0.99 })

	h := NewHandler(nil, logger)
	h.SetItemService(itemSvc)
	h.SetAutoDungeonService(adSvc)
	conn := infrartmp.NewConnection(1, nil, nil, logger)
	conn.SetCharacter("100")
	conn.SetSceneInfo(9, char.ID)
	ctx := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "100", Connection: conn}

	wireRaw, err := h.GetAutoTaskData(ctx, nil)
	if err != nil {
		t.Fatalf("GetAutoTaskData err: %v", err)
	}
	wire := wireRaw.(map[string]interface{})
	if wire["todayNum"] != 2 || wire["useNum"] != 0 {
		t.Fatalf("unexpected GetAutoTaskData wire: %#v", wire)
	}

	if _, err := h.AutoTaskStart(ctx, []interface{}{float64(1)}); err != nil {
		t.Fatalf("AutoTaskStart(1) err: %v", err)
	}
	if _, err := h.AutoTaskStart(ctx, []interface{}{float64(16)}); err != nil {
		t.Fatalf("AutoTaskStart(16) err: %v", err)
	}
	if charRepo.char.MoneyBind != 200000 {
		t.Fatalf("expected moneyBind 200000 after starting 1 and 16, got %d", charRepo.char.MoneyBind)
	}

	quote, err := h.AutoTaskCompleteByGold(ctx, []interface{}{float64(1), true})
	if err != nil || quote != 9 {
		t.Fatalf("preview tid 1 expected 9, got %v err=%v", quote, err)
	}
	if _, err := h.AutoTaskCompleteByGold(ctx, []interface{}{float64(4), false}); err != nil {
		t.Fatalf("CompleteByGold(4) err: %v", err)
	}
	if charRepo.char.Gold != 100 {
		t.Fatalf("invalid CompleteByGold must not deduct gold: %d", charRepo.char.Gold)
	}
	if _, err := h.AutoTaskCompleteByGold(ctx, []interface{}{float64(1), false}); err != nil {
		t.Fatalf("CompleteByGold(1) err: %v", err)
	}
	if charRepo.char.Gold != 91 {
		t.Fatalf("expected gold 91 after buyout tid 1, got %d", charRepo.char.Gold)
	}

	if _, err := h.AutoTaskGetAward(ctx, []interface{}{float64(1)}); err != nil {
		t.Fatalf("AutoTaskGetAward(1) err: %v", err)
	}
	if charRepo.char.Experience <= 0 || charRepo.char.MoneyBind <= 200000 {
		t.Fatalf("expected award exp and moneyBind: exp=%d mb=%d", charRepo.char.Experience, charRepo.char.MoneyBind)
	}

	now = now.Add(24 * time.Minute)
	if _, err := h.AutoTaskComplete(ctx, []interface{}{float64(16)}); err != nil {
		t.Fatalf("AutoTaskComplete(16) err: %v", err)
	}
	if _, err := h.AutoTaskGetAward(ctx, []interface{}{float64(16)}); err != nil {
		t.Fatalf("AutoTaskGetAward(16) err: %v", err)
	}
}
