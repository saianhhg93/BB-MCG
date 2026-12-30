// FIX_103 Part C RED tests for Angel Blessing dynamic rewards, moneyBind override, bag/pet safety, rollback and concurrency.
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type angelRewardPetRepo struct {
	domainpet.Repository
	mu   sync.Mutex
	pets map[int64]*domainpet.Pet
}

func (r *angelRewardPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.pets[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *p
	return &cp, nil
}
func (r *angelRewardPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainpet.Pet, 0)
	for _, p := range r.pets {
		if p.CharacterID == charID {
			cp := *p
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *angelRewardPetRepo) FindActiveByCharacterID(_ context.Context, charID int64) (*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.pets {
		if p.CharacterID == charID && p.ClientState() == int(domainpet.PetStateBattle) {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}
func (r *angelRewardPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *p
	r.pets[p.ID] = &cp
	return nil
}
func (r *angelRewardPetRepo) Update(_ context.Context, p *domainpet.Pet) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *p
	r.pets[p.ID] = &cp
	return nil
}
func (r *angelRewardPetRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.pets, id)
	return nil
}

type angelFailCharRepo struct {
	domainchar.Repository
	mu         sync.Mutex
	c          *domainchar.Character
	failUpdate bool
}

func (r *angelFailCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *r.c
	return &cp, nil
}
func (r *angelFailCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failUpdate {
		return errors.New("char update failed")
	}
	cp := *c
	r.c = &cp
	return nil
}

func setupAngelRewardEnv(t *testing.T, level int) (*Service, *angelMemQuestRepo, *b3ItemRepo, *angelFailCharRepo, *angelRewardPetRepo) {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	var rawQ []json.RawMessage
	for _, q := range []models.QuestTemplate{
		{ID: 9012, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-1", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 272, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all"},
		{ID: 9006, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-2", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 304, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all"},
		{ID: 9000, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-3", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 304, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all"},
		{ID: 1234, Name: "Regular Quest", Type: 1, SubType: "1-1", MinLevel: 1, MaxLevel: 160, StartNPC: 1, FinishNPC: 1, AwardExpRe: 500, MoneyNum: 200, MoneyType: 2, Gender: 2, ReqClass: "all"},
	} {
		b, _ := json.Marshal(q)
		rawQ = append(rawQ, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuest, rawQ)

	var rawItems []json.RawMessage
	for _, it := range []models.ItemTemplateTemplate{
		{ID: 5, Name: "Thăng Tinh Thạch", Kind: 5, StackMax: 99999},
		{ID: 16, Name: "Kim Cương", Kind: 6, StackMax: 99999},
		{ID: 49, Name: "Liệt Văn Xảo Thạch", Kind: 5, StackMax: 99999},
		{ID: 4673, Name: "Mảnh Vụn Ấn Thạch", Kind: 5, StackMax: 99999},
	} {
		b, _ := json.Marshal(it)
		rawItems = append(rawItems, b)
	}
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, rawItems)

	rawCreature, _ := json.Marshal(models.CreatureTemplate{ID: 7, Name: "Slime", UseLv: 1})
	_ = gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{rawCreature})

	c := domainchar.NewCharacter(uuid.New(), "AngelRewardHero", 1, 0)
	c.ID = 10
	c.Level = level
	c.BagSlotNum = 20
	c.PetMaxNum = 5
	charRepo := &angelFailCharRepo{c: c}
	itemRepo := &b3ItemRepo{nextID: 1, items: make(map[int64]*domainitem.Item)}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)

	pet := &domainpet.Pet{
		ID: 101, CharacterID: 10, TemplateID: 7, Name: "Slime", Level: level, GrowRate: 1.2,
		Property: map[string]interface{}{"state": int(domainpet.PetStateBattle)},
	}
	petRepo := &angelRewardPetRepo{pets: map[int64]*domainpet.Pet{101: pet}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	petSvc.SetGameDataManager(gd)

	qRepo := newAngelMemQuestRepo()
	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(charRepo)
	svc.SetItemService(itemSvc)
	svc.SetPetService(petSvc)
	return svc, qRepo, itemRepo, charRepo, petRepo
}

func TestFIX103C_TierRewardsLevelsAndMoneyBindOverride(t *testing.T) {
	tiers := []struct {
		qid      int
		expMul   float64
		moneyMul float64
		wantItem map[int]int
	}{
		{9012, 1.5, 0.5, map[int]int{}},
		{9006, 3.0, 1.0, map[int]int{16: 3}},
		{9000, 6.0, 2.0, map[int]int{16: 5, 4673: 2}},
	}
	for _, lv := range []int{20, 120, 160, 170} {
		clampLv := lv
		if clampLv > 160 {
			clampLv = 160
		}
		for _, tier := range tiers {
			svc, qRepo, itemRepo, charRepo, petRepo := setupAngelRewardEnv(t, lv)
			qp := domainquest.NewQuestProgress(10, tier.qid, []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 7, Required: 10, Current: 10}})
			_ = qRepo.Save(context.Background(), qp)

			_, rewards, err := svc.CompleteQuest(context.Background(), 10, tier.qid)
			if err != nil {
				t.Fatalf("lv=%d qid=%d CompleteQuest err: %v", lv, tier.qid, err)
			}
			wantExp := int64(math.Round(float64(predef.BasicGetExp[clampLv]) * tier.expMul))
			wantMoney := int64(math.Round(float64(predef.BasicGetMoney[clampLv]) * tier.moneyMul))

			gotExp, _ := rewards["exp"].(int64)
			if gotExp != wantExp || gotExp <= 0 {
				t.Fatalf("lv=%d qid=%d exp: got %d, want %d", lv, tier.qid, gotExp, wantExp)
			}
			changes, _ := rewards["currencyChanges"].(map[string]int64)
			if changes["moneyBind"] != wantMoney || changes["money"] != 0 {
				t.Fatalf("lv=%d qid=%d currencyChanges=%v, want moneyBind=%d money=0", lv, tier.qid, changes, wantMoney)
			}
			if charRepo.c.Money != 0 || charRepo.c.MoneyBind != wantMoney {
				t.Fatalf("lv=%d qid=%d char money=%d moneyBind=%d, want 0/%d", lv, tier.qid, charRepo.c.Money, charRepo.c.MoneyBind, wantMoney)
			}
			gotItems := map[int]int{}
			for _, it := range itemRepo.items {
				if it.IsBound {
					gotItems[it.TemplateID] += it.StackCount
				}
			}
			if len(gotItems) != len(tier.wantItem) {
				t.Fatalf("lv=%d qid=%d items=%v, want %v", lv, tier.qid, gotItems, tier.wantItem)
			}
			for tid, cnt := range tier.wantItem {
				if gotItems[tid] != cnt {
					t.Fatalf("lv=%d qid=%d item %d count=%d, want %d", lv, tier.qid, tid, gotItems[tid], cnt)
				}
			}
			if petRepo.pets[101].Experience == 0 && wantExp > 0 {
				t.Fatalf("lv=%d qid=%d active pet should receive quest EXP", lv, tier.qid)
			}
		}
	}
}

func TestFIX103C_LevelUpBetweenAcceptAndCompleteAndRegularRegression(t *testing.T) {
	svc, qRepo, _, charRepo, _ := setupAngelRewardEnv(t, 20)
	qp := domainquest.NewQuestProgress(10, 9012, []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 7, Required: 10, Current: 10}})
	_ = qRepo.Save(context.Background(), qp)

	charRepo.c.Level = 120
	_, rewards, err := svc.CompleteQuest(context.Background(), 10, 9012)
	if err != nil {
		t.Fatalf("CompleteQuest err: %v", err)
	}
	wantExp := int64(math.Round(float64(predef.BasicGetExp[120]) * 1.5))
	if got, _ := rewards["exp"].(int64); got != wantExp {
		t.Fatalf("level-up turn-in must pay lv120 EXP=%d, got %d", wantExp, got)
	}

	regQP := domainquest.NewQuestProgress(10, 1234, []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 7, Required: 1, Current: 1}})
	_ = qRepo.Save(context.Background(), regQP)
	_, regRewards, err := svc.CompleteQuest(context.Background(), 10, 1234)
	if err != nil {
		t.Fatalf("regular CompleteQuest err: %v", err)
	}
	regChanges, _ := regRewards["currencyChanges"].(map[string]int64)
	if regChanges["money"] != 200 || regRewards["exp"].(int64) != 500 {
		t.Fatalf("regular type-1 quest reward regressed: exp=%v changes=%v", regRewards["exp"], regChanges)
	}
}

func TestFIX103C_BagFullAndSaveErrorRollbackPreserveStonesAndPet(t *testing.T) {
	svc, qRepo, itemRepo, charRepo, petRepo := setupAngelRewardEnv(t, 50)
	ctx := context.Background()
	charRepo.c.BagSlotNum = 1
	maxSlots := charRepo.c.MaxBagSlots()
	stone := domainitem.NewItem(10, 49, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
	stone.StackCount = 2
	_ = itemRepo.Create(ctx, stone)
	for slot := 1; slot < maxSlots; slot++ {
		filler := domainitem.NewItem(10, 5, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, slot)
		filler.StackCount = 1
		_ = itemRepo.Create(ctx, filler)
	}

	qp := domainquest.NewQuestProgress(10, 9000, []domainquest.Objective{
		{Type: domainquest.ObjectiveCollectItem, Target: 49, ItemTableType: 29, Quality: -1, Required: 2},
		{Type: domainquest.ObjectiveSubmitPet, Target: 7, Quality: 1, Required: 1},
	})
	_ = qRepo.Save(ctx, qp)

	if _, _, err := svc.CompleteQuest(ctx, 10, 9000); RuleErrorMessage(err) != MsgBagFull {
		t.Fatalf("full bag must reject with MsgBagFull, got %v", err)
	}
	if _, ok := petRepo.pets[101]; !ok {
		t.Fatal("submitted pet must remain intact when bag is full")
	}
	stoneCount := 0
	for _, it := range itemRepo.items {
		if it.TemplateID == 49 {
			stoneCount += it.StackCount
		}
	}
	if stoneCount != 2 {
		t.Fatalf("submitted stones must remain intact (2) when bag is full, got %d", stoneCount)
	}

	charRepo.c.BagSlotNum = 10
	charRepo.c.BagSlots = 10
	charRepo.failUpdate = true
	if _, _, err := svc.CompleteQuest(ctx, 10, 9000); err == nil {
		t.Fatal("expected charRepo.Update error")
	}
	if _, ok := petRepo.pets[101]; !ok {
		t.Fatal("submitted pet must remain intact when charRepo.Update fails")
	}
	stoneCount = 0
	for _, it := range itemRepo.items {
		if it.TemplateID == 49 {
			stoneCount += it.StackCount
		}
	}
	if stoneCount != 2 {
		t.Fatalf("submitted stones must be rolled back (2) when charRepo.Update fails, got %d", stoneCount)
	}

	charRepo.failUpdate = false
	if _, _, err := svc.CompleteQuest(ctx, 10, 9000); err != nil {
		t.Fatalf("retry after DB recovers must succeed: %v", err)
	}
}

func TestFIX103C_ConcurrentCompletePaysOnce(t *testing.T) {
	svc, qRepo, _, charRepo, _ := setupAngelRewardEnv(t, 50)
	qp := domainquest.NewQuestProgress(10, 9012, []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 7, Required: 1, Current: 1}})
	_ = qRepo.Save(context.Background(), qp)

	var wg sync.WaitGroup
	var mu sync.Mutex
	okCount := 0
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := svc.CompleteQuest(context.Background(), 10, 9012); err == nil {
				mu.Lock()
				okCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	wantMoney := int64(math.Round(float64(predef.BasicGetMoney[50]) * 0.5))
	if okCount != 1 || charRepo.c.MoneyBind != wantMoney {
		t.Fatalf("concurrent CompleteQuest must pay once: ok=%d moneyBind=%d want=%d", okCount, charRepo.c.MoneyBind, wantMoney)
	}
}
