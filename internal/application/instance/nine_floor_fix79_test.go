// Part C (Kiếp Nạn Vô Ưu) tests covering loss, f=0 direct claim, shared 1/day limit, K3 rewards, bag-full rollback, and D9 v=2 migration.
package instance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type stageInstItemRepo struct {
	nextID  int64
	items   map[int64]*domainitem.Item
	maxSlot int
}

func newStageInstItemRepo(maxSlot int) *stageInstItemRepo {
	return &stageInstItemRepo{nextID: 1, items: make(map[int64]*domainitem.Item), maxSlot: maxSlot}
}

func (r *stageInstItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	if it.ID == 0 {
		it.ID = r.nextID
		r.nextID++
	}
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *stageInstItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	if it := r.items[id]; it != nil {
		return it.Clone(), nil
	}
	return nil, pkgerrors.ErrItemNotFound
}
func (r *stageInstItemRepo) FindByCharacterID(_ context.Context, cid int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *stageInstItemRepo) FindByCharacterAndSlotType(_ context.Context, cid int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *stageInstItemRepo) FindBySlot(_ context.Context, cid int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st && it.SlotIndex == idx {
			return it.Clone(), nil
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}
func (r *stageInstItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *stageInstItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *stageInstItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *stageInstItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *stageInstItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *stageInstItemRepo) UpdateStack(_ context.Context, id int64, count int) error {
	if it := r.items[id]; it != nil {
		it.StackCount = count
	}
	return nil
}
func (r *stageInstItemRepo) FindFirstEmptySlot(_ context.Context, cid int64, st domainitem.SlotType, maxSlots int) (int, error) {
	used := make(map[int]bool)
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			used[it.SlotIndex] = true
		}
	}
	limit := r.maxSlot
	if maxSlots > 0 && maxSlots < limit {
		limit = maxSlots
	}
	for i := 0; i < limit; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, pkgerrors.ErrInventoryFull
}
func (r *stageInstItemRepo) CountBySlotType(_ context.Context, cid int64, st domainitem.SlotType) (int, error) {
	n := 0
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			n++
		}
	}
	return n, nil
}
func (r *stageInstItemRepo) qtyOf(tid int) int {
	n := 0
	for _, it := range r.items {
		if it.TemplateID == tid {
			n += it.StackCount
		}
	}
	return n
}

func makeStageItemSvc(repo *stageInstItemRepo) *appitem.Service {
	gm := gamedata.NewManager(nil, zap.NewNop())
	var rows []json.RawMessage
	for _, id := range []int{3627, 3677, 2335, 3740, 4758, 4591, 4592, 4673, 4674, 4724, 4725, 4726, 4727, 4728, 4729, 4730, 4731, 4732, 4733, 4734, 4735, 4736, 4737, 4738, 4739, 4740, 4741, 4742, 4743, 4744} {
		raw, _ := json.Marshal(models.ItemTemplateTemplate{ID: int64(id), Name: fmt.Sprintf("Item%d", id), StackMax: 99999})
		rows = append(rows, raw)
	}
	_ = gm.GetCache().LoadTable(models.TableItemTemplate, rows)
	svc := appitem.NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gm)
	return svc
}

type failingFeatureRepo struct {
	instFeatureRepo
	saveErr  error
	failLeft int
}

func (r *failingFeatureRepo) UpsertCharacterFeatureState(ctx context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.failLeft > 0 {
		r.failLeft--
		return errors.New("transient save err")
	}
	if r.saveErr != nil {
		return r.saveErr
	}
	return r.instFeatureRepo.UpsertCharacterFeatureState(ctx, st)
}

func TestFIX79C_NineFloorRealCombatAndRewards(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "NineHero", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 50, 140, 100, 0
	feat := &failingFeatureRepo{instFeatureRepo: instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}}
	itemRepo := newStageInstItemRepo(20)
	itemSvc := makeStageItemSvc(itemRepo)
	svc := NewService(feat, &instCharRepo{c: c}, nil, zap.NewNop())
	svc.SetItemService(itemSvc)
	ict := time.FixedZone("ICT", 7*3600)
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, ict)
	svc.nowFn = func() time.Time { return now }

	if !NineFloorOpen() {
		t.Fatal("NineFloorOpen must be true in FIX_79 C")
	}

	panel := svc.InitNineFloorPanel(ctx, c.ID)
	df := panel["df"].(map[string]interface{})
	if df["3"] != 1 {
		t.Fatalf("df[3] must be 1, got %v", df["3"])
	}

	_, msg, err := svc.ValidateNineFloorChallenge(ctx, []*domainchar.Character{c}, 9, 0, 1, func(int64) bool { return false })
	if err != nil || msg != "" {
		t.Fatalf("valid floor 1 challenge failed: msg=%q err=%v", msg, err)
	}
	svc.OnNineFloorBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "n1", StageKey: stagerun.StageNineFloor, StageFloor: 1, PlayerIDs: []int64{c.ID}, Won: false, EndedAt: now})
	if got := svc.InitNineFloorPanel(ctx, c.ID)["f"]; got != 0 {
		t.Fatalf("loss must not advance f, got %v", got)
	}

	if _, _, _, ok := svc.ClaimNineFloorAward(ctx, c.ID, 10, 1); ok || c.Gold != 100 {
		t.Fatalf("f=0 direct claim must be rejected without deducting gold: ok=%v gold=%d", ok, c.Gold)
	}

	if _, _, msg, ok := svc.ClaimNineFloorAward(ctx, c.ID, 9, 2); ok || msg != "Hôm nay bạn chưa vượt tầng nào" {
		t.Fatalf("normal claim with empty digits must say chưa vượt tầng nào: ok=%v msg=%q", ok, msg)
	}

	svc.OnNineFloorBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "n2", StageKey: stagerun.StageNineFloor, StageFloor: 1, PlayerIDs: []int64{c.ID}, Won: true, EndedAt: now})
	svc.OnNineFloorBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "n3", StageKey: stagerun.StageNineFloor, StageFloor: 2, PlayerIDs: []int64{c.ID}, Won: true, EndedAt: now})
	svc.OnNineFloorBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "n4", StageKey: stagerun.StageNineFloor, StageFloor: 3, PlayerIDs: []int64{c.ID}, Won: true, EndedAt: now})
	if _, err := svc.FlushNineFloorPending(ctx, c.ID); err != nil {
		t.Fatalf("flush pending: %v", err)
	}
	if itemRepo.qtyOf(3627) != 6 || itemRepo.qtyOf(3677) != 2 {
		t.Fatalf("first-clear F1..F3 expected 6 Linh Vu + 2 Long Vu, got %d / %d", itemRepo.qtyOf(3627), itemRepo.qtyOf(3677))
	}

	feat.states[domainfeature.FeatureNineFloor].State["f"] = 9
	feat.states[domainfeature.FeatureNineFloor].State["digits"] = "2"
	feat.states[domainfeature.FeatureNineFloor].State["claimed"] = 0
	itemRepo.items = map[int64]*domainitem.Item{}
	_, _, msg, ok := svc.ClaimNineFloorAward(ctx, c.ID, 9, 2)
	if !ok || itemRepo.qtyOf(3627) != 2 || itemRepo.qtyOf(3677) != 0 || c.MoneyBind != 0 {
		t.Fatalf("normal claim with f=9 digits=2 must ignore client floorID=9 and give 2/0, got ok=%v 3627=%d 3677=%d silver=%d msg=%q", ok, itemRepo.qtyOf(3627), itemRepo.qtyOf(3677), c.MoneyBind, msg)
	}
	if _, _, _, ok := svc.ClaimNineFloorAward(ctx, c.ID, 10, 1); ok || c.Gold != 100 {
		t.Fatalf("direct claim after normal claim same day must fail without deducting gold")
	}

	now = now.AddDate(0, 0, 1)
	feat.states[domainfeature.FeatureNineFloor].State["f"] = 9
	feat.states[domainfeature.FeatureNineFloor].State["day"] = gametime.DayKey(now)
	feat.states[domainfeature.FeatureNineFloor].State["digits"] = ""
	feat.states[domainfeature.FeatureNineFloor].State["claimed"] = 0
	itemRepo.items = map[int64]*domainitem.Item{}
	_, _, msg, ok = svc.ClaimNineFloorAward(ctx, c.ID, 10, 1)
	if !ok || c.Gold != 80 || itemRepo.qtyOf(3627) != 9 || itemRepo.qtyOf(3677) != 3 {
		t.Fatalf("direct claim f=9 expected 9/3 and gold=80, got ok=%v 3627=%d 3677=%d gold=%d msg=%q", ok, itemRepo.qtyOf(3627), itemRepo.qtyOf(3677), c.Gold, msg)
	}

	feat.states[domainfeature.FeatureNineFloor].State["claimed"] = 0
	feat.saveErr = errors.New("save err")
	if _, _, _, ok := svc.ClaimNineFloorAward(ctx, c.ID, 10, 1); ok || c.Gold != 80 {
		t.Fatalf("save failure must refund gold: ok=%v gold=%d", ok, c.Gold)
	}
	feat.saveErr = nil

	c.Level = 129
	if _, msg, _ := svc.ValidateNineFloorChallenge(ctx, []*domainchar.Character{c}, 9, 0, 1, func(int64) bool { return false }); msg == "" {
		t.Fatal("level 129 must be rejected")
	}
	c.Level = 140
	if _, msg, _ := svc.ValidateNineFloorChallenge(ctx, []*domainchar.Character{c}, 69, 0, 1, func(int64) bool { return false }); msg == "" {
		t.Fatal("map 69 (Quy Hut Mau) must be rejected for NineFloor challenge")
	}
	feat.states[domainfeature.FeatureNineFloor].State["f"] = 3
	if _, msg, _ := svc.ValidateNineFloorChallenge(ctx, []*domainchar.Character{c}, 9, 0, 5, func(int64) bool { return false }); msg == "" {
		t.Fatal("floor 5 when f=3 must be rejected")
	}
	feat.states[domainfeature.FeatureNineFloor].State["f"] = 3
	feat.failLeft = 1
	svc.OnNineFloorBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "nr1", StageKey: stagerun.StageNineFloor, StageFloor: 4, PlayerIDs: []int64{c.ID}, Won: true, EndedAt: now})
	if got := svc.InitNineFloorPanel(ctx, c.ID)["f"]; got != 4 {
		t.Fatalf("expected NineFloor OnStageBattleEnd retry to persist f=4, got %v", got)
	}
}

func TestFIX79C_NineFloorD9MigrationWipesLegacyStateOnce(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "LegacyNine", 1, 0)
	c.ID, c.Level = 51, 140
	feat := &instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{
		domainfeature.FeatureNineFloor: {
			CharacterID: c.ID,
			FeatureKey:  domainfeature.FeatureNineFloor,
			State:       map[string]interface{}{"f": 7, "digits": "1234567", "claimed": 2},
		},
	}}
	svc := NewService(feat, &instCharRepo{c: c}, nil, zap.NewNop())
	p1 := svc.InitNineFloorPanel(ctx, c.ID)
	df1 := p1["df"].(map[string]interface{})
	if p1["f"] != 0 || df1["1"] != 0 || df1["2"] != "" {
		t.Fatalf("D9 migration must wipe legacy state: %#v", p1)
	}
	feat.states[domainfeature.FeatureNineFloor].State["f"] = 2
	p2 := svc.InitNineFloorPanel(ctx, c.ID)
	if p2["f"] != 2 {
		t.Fatalf("second load with v=2 must NOT wipe f=2, got %#v", p2)
	}
}
