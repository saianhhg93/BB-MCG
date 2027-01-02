// FIX_118 Part D service tests: group pools, eligibility, locks, auto-buy, stat/Effective() folding, and concurrency.
package item

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/gamedata"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func newFIX118QiLingManager(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	rawEq := []json.RawMessage{
		json.RawMessage(`{"id":1001,"name":"Weapon160","kind":1,"type":100,"position":6,"req_level":160}`),
		json.RawMessage(`{"id":1002,"name":"Neck160","kind":4,"type":400,"position":5,"req_level":160}`),
		json.RawMessage(`{"id":1003,"name":"Jewelry160","kind":4,"type":402,"position":9,"req_level":160}`),
		json.RawMessage(`{"id":1004,"name":"Hat160","kind":3,"type":300,"position":0,"req_level":160}`),
		json.RawMessage(`{"id":1005,"name":"Pants160","kind":3,"type":302,"position":2,"req_level":160}`),
		json.RawMessage(`{"id":1006,"name":"Shoe160","kind":3,"type":304,"position":4,"req_level":160}`),
		json.RawMessage(`{"id":1007,"name":"SubHand160","kind":2,"type":200,"position":7,"req_level":160}`),
		json.RawMessage(`{"id":1008,"name":"Ring160","kind":4,"type":401,"position":7,"req_level":160}`),
		json.RawMessage(`{"id":1009,"name":"Jewel2_160","kind":4,"type":403,"position":10,"req_level":160}`),
		json.RawMessage(`{"id":1010,"name":"Cloth160","kind":3,"type":301,"position":1,"req_level":160}`),
		json.RawMessage(`{"id":1011,"name":"Belt160","kind":3,"type":303,"position":3,"req_level":160}`),
		json.RawMessage(`{"id":1012,"name":"Shoulder160","kind":3,"type":305,"position":12,"req_level":160}`),
		json.RawMessage(`{"id":1050,"name":"Low150","kind":1,"type":100,"position":6,"req_level":150}`),
		json.RawMessage(`{"id":1051,"name":"PetGear160","kind":6,"type":600,"position":1,"req_level":160}`),
	}
	if err := mgr.GetCache().LoadTable("TBL_EQUIPT_TEMPLATE", rawEq); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	return mgr
}

func TestFIX118_QiLingPoolByGroup2000Rolls(t *testing.T) {
	groups := []struct {
		group   int
		tplID   int
		allowed map[int]bool
	}{
		{0, 1001, map[int]bool{32: true, 71: true, 62: true, 63: true, 1: true, 58: true, 9: true, 6: true, 7: true}},
		{1, 1002, map[int]bool{62: true, 63: true, 11: true, 72: true, 59: true, 60: true, 31: true, 9: true, 6: true, 7: true}},
		{2, 1003, map[int]bool{32: true, 13: true, 4: true, 5: true, 72: true, 58: true, 6: true, 7: true}},
		{3, 1004, map[int]bool{14: true, 32: true, 4: true, 5: true, 8: true, 59: true, 60: true, 6: true, 7: true}},
		{4, 1005, map[int]bool{14: true, 32: true, 4: true, 5: true, 8: true, 58: true, 61: true, 31: true, 6: true, 7: true}},
		{5, 1006, map[int]bool{71: true, 13: true, 11: true, 1: true, 58: true, 61: true, 6: true, 7: true}},
	}
	mgr := newFIX118QiLingManager(t)

	for _, g := range groups {
		t.Run(fmt.Sprintf("group_%d", g.group), func(t *testing.T) {
			ctx := context.Background()
			char := domainchar.NewCharacter(uuid.New(), "ql", 160, 0)
			char.ID = 1
			char.Gold = 1_000_000
			repo := newItemServiceTestRepo()
			eq := &domainitem.Item{
				ID: int64(g.tplID), CharacterID: 1, TemplateID: g.tplID,
				ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag,
				SlotIndex: 0, StackCount: 1, Properties: map[string]interface{}{},
			}
			_ = repo.Create(ctx, eq)
			svc := NewService(repo, zap.NewNop())
			svc.SetCharacterRepository(newBankTestCharRepo(char))
			svc.SetGameDataManager(mgr)

			for roll := 0; roll < 2000; roll++ {
				res, err := svc.UpdateQiLingProp(ctx, 1, eq.ID, true)
				if err != nil {
					t.Fatalf("roll %d failed: %v", roll, err)
				}
				seen := make(map[int]bool, 3)
				for i := 0; i < 3; i++ {
					slot, ok := res.Props[fmt.Sprint(i)].(map[string]interface{})
					if !ok {
						t.Fatalf("roll %d missing slot %d: %+v", roll, i, res.Props)
					}
					propID := equipPropertyInt(slot, "t")
					if propID == 2 || propID == 34 {
						t.Fatalf("roll %d produced unapproved prop %d", roll, propID)
					}
					if !g.allowed[propID] {
						t.Fatalf("roll %d group %d produced prop %d outside group", roll, g.group, propID)
					}
					if seen[propID] {
						t.Fatalf("roll %d produced duplicate prop %d in %+v", roll, propID, res.Props)
					}
					seen[propID] = true
					val, okV := floatFromAny(slot["v"])
					maxV, okM := floatFromAny(slot["max"])
					if !okV || !okM || maxV <= 0 || val < maxV/10.0-1e-9 || val > maxV+1e-9 {
						t.Fatalf("roll %d prop %d val=%v outside [%v, %v]", roll, propID, val, maxV/10.0, maxV)
					}
				}
			}
		})
	}
}

func TestFIX118_QiLingEligibilityMatrix(t *testing.T) {
	mgr := newFIX118QiLingManager(t)
	ctx := context.Background()
	for _, tplID := range []int{1001, 1002, 1003, 1004, 1005, 1006, 1007, 1008, 1009, 1010, 1011, 1012} {
		char := domainchar.NewCharacter(uuid.New(), "ql", 160, 0)
		char.ID = 1
		repo := newItemServiceTestRepo()
		_ = repo.Create(ctx, &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: tplID, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, StackCount: 1})
		_ = repo.Create(ctx, &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: QiLingStoneTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 4})
		svc := NewService(repo, zap.NewNop())
		svc.SetCharacterRepository(newBankTestCharRepo(char))
		svc.SetGameDataManager(mgr)
		if _, err := svc.UpdateQiLingProp(ctx, 1, 1, false); err != nil {
			t.Fatalf("eligible tpl %d rejected: %v", tplID, err)
		}
	}

	for _, badTpl := range []int{1050, 1051} {
		char := domainchar.NewCharacter(uuid.New(), "ql", 160, 0)
		char.ID = 1
		repo := newItemServiceTestRepo()
		_ = repo.Create(ctx, &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: badTpl, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, StackCount: 1})
		_ = repo.Create(ctx, &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: QiLingStoneTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 10})
		svc := NewService(repo, zap.NewNop())
		svc.SetCharacterRepository(newBankTestCharRepo(char))
		svc.SetGameDataManager(mgr)
		if _, err := svc.UpdateQiLingProp(ctx, 1, 1, false); err == nil {
			t.Fatalf("ineligible tpl %d should be rejected", badTpl)
		}
		if st, _ := svc.GetItemByID(ctx, 1, 2); st == nil || st.StackCount != 10 {
			t.Fatalf("ineligible tpl %d spent stones: %+v", badTpl, st)
		}
	}
}

func TestFIX118_ChongZhuLocksAndAutoBuy(t *testing.T) {
	mgr := newFIX118QiLingManager(t)
	ctx := context.Background()

	legacyFlag2 := `{"0":{"t":13,"v":5.5,"max":10},"1":{"t":1,"v":1000,"max":3000},"2":{"t":6,"v":200,"max":600}}`
	for _, tc := range []struct {
		name     string
		locks    [3]bool
		wantCost int
		wantErr  bool
	}{
		{"lock_0", [3]bool{false, false, false}, 6, false},
		{"lock_1_legacy", [3]bool{true, false, false}, 11, false},
		{"lock_2", [3]bool{true, true, false}, 16, false},
		{"lock_3_refused", [3]bool{true, true, true}, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			char := domainchar.NewCharacter(uuid.New(), "ql", 160, 0)
			char.ID = 1
			repo := newItemServiceTestRepo()
			_ = repo.Create(ctx, &domainitem.Item{
				ID: 1, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeEquipment,
				SlotType: domainitem.SlotTypeBag, StackCount: 1, Properties: map[string]interface{}{"flag2": legacyFlag2},
			})
			_ = repo.Create(ctx, &domainitem.Item{
				ID: 2, CharacterID: 1, TemplateID: QiLingStoneTID, ItemType: domainitem.ItemTypeMaterial,
				SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 20,
			})
			svc := NewService(repo, zap.NewNop())
			svc.SetCharacterRepository(newBankTestCharRepo(char))
			svc.SetGameDataManager(mgr)
			res, err := svc.UpdateChongZhu(ctx, 1, 1, tc.locks, false)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error for 3 locked slots")
				}
				if st, _ := svc.GetItemByID(ctx, 1, 2); st.StackCount != 20 {
					t.Fatalf("stones spent on refused 3-lock: %d", st.StackCount)
				}
				return
			}
			if err != nil {
				t.Fatalf("UpdateChongZhu err = %v", err)
			}
			if tc.locks[0] {
				slot0 := res.Props["0"].(map[string]interface{})
				if equipPropertyInt(slot0, "t") != 13 {
					t.Fatalf("legacy out-of-group locked slot 0 changed: %+v", slot0)
				}
			}
			if st, _ := svc.GetItemByID(ctx, 1, 2); st.StackCount != 20-tc.wantCost {
				t.Fatalf("stones left=%d, want %d", st.StackCount, 20-tc.wantCost)
			}
		})
	}

	autoCases := []struct {
		name     string
		stones   int
		gold     int64
		autoBuy  bool
		wantErr  bool
		wantGold int64
	}{
		{"enough_no_gold_spent", 4, 100, true, false, 100},
		{"partial_missing_auto", 2, 100, true, false, 88},
		{"all_missing_auto", 0, 100, true, false, 76},
		{"insufficient_gold", 1, 10, true, true, 10},
		{"no_auto_refused", 3, 100, false, true, 100},
	}
	for _, tc := range autoCases {
		t.Run("autobuy_"+tc.name, func(t *testing.T) {
			char := domainchar.NewCharacter(uuid.New(), "ql", 160, 0)
			char.ID = 1
			char.Gold = tc.gold
			charRepo := newBankTestCharRepo(char)
			repo := newItemServiceTestRepo()
			_ = repo.Create(ctx, &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, StackCount: 1})
			if tc.stones > 0 {
				_ = repo.Create(ctx, &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: QiLingStoneTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: tc.stones})
			}
			svc := NewService(repo, zap.NewNop())
			svc.SetCharacterRepository(charRepo)
			svc.SetGameDataManager(mgr)
			_, err := svc.UpdateQiLingProp(ctx, 1, 1, tc.autoBuy)
			if tc.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if charRepo.chars[1].Gold != tc.wantGold {
				t.Fatalf("gold=%d, want %d", charRepo.chars[1].Gold, tc.wantGold)
			}
		})
	}
}

func TestFIX118_QiLingEquipStatsAndEffective(t *testing.T) {
	mgr := newFIX118QiLingManager(t)
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "ql", 160, 0)
	char.ID = 1
	char.RecalculateStats()
	base := char.Clone()
	baseEff := base.Effective()

	eq := &domainitem.Item{
		ID: 1, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeEquipped, SlotIndex: 6, StackCount: 1,
		Properties: map[string]interface{}{
			"flag2": `{"0":{"t":8,"v":12.34,"max":20},"1":{"t":62,"v":0.05,"max":0.05},"2":{"t":71,"v":15.5,"max":20}}`,
		},
	}
	repo := newItemServiceTestRepo()
	_ = repo.Create(ctx, eq)
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)

	bonuses := svc.AggregateEquipmentStats(ctx, 1)
	worn := char.Clone()
	worn.ApplyEquipmentBonuses(bonuses)
	wornEff := worn.Effective()

	if math.Abs((worn.ExactHit()-base.ExactHit())-12.34) > 1e-6 {
		t.Fatalf("hit delta=%v, want 12.34", worn.ExactHit()-base.ExactHit())
	}
	if math.Abs((worn.FinalEnhPhyHurt-base.FinalEnhPhyHurt)-5.0) > 1e-6 {
		t.Fatalf("FinalEnhPhyHurt delta=%v, want 5.0", worn.FinalEnhPhyHurt-base.FinalEnhPhyHurt)
	}
	if wornEff.Get(stats.PropFinalPhysDmgUp)-baseEff.Get(stats.PropFinalPhysDmgUp) != 50 {
		t.Fatalf("Effective PropFinalPhysDmgUp delta=%d, want 50", wornEff.Get(stats.PropFinalPhysDmgUp)-baseEff.Get(stats.PropFinalPhysDmgUp))
	}
	if worn.CriticalDmg-base.CriticalDmg != 16 {
		t.Fatalf("CriticalDmg delta=%d, want 16", worn.CriticalDmg-base.CriticalDmg)
	}
	if math.Abs((worn.FinalCriticalDamage-base.FinalCriticalDamage)-16.0) > 1e-6 {
		t.Fatalf("FinalCriticalDamage delta=%v, want 16.0", worn.FinalCriticalDamage-base.FinalCriticalDamage)
	}

	if err := repo.MoveItem(ctx, eq.ID, domainitem.SlotTypeBag, 0); err != nil {
		t.Fatalf("MoveItem to bag err = %v", err)
	}
	bonusesOff := svc.AggregateEquipmentStats(ctx, 1)
	unworn := char.Clone()
	unworn.ApplyEquipmentBonuses(bonusesOff)
	if unworn.ExactHit() != base.ExactHit() || unworn.FinalEnhPhyHurt != base.FinalEnhPhyHurt {
		t.Fatalf("unequipped item still applied stats: hit=%v dmg=%v", unworn.ExactHit(), unworn.FinalEnhPhyHurt)
	}

	rawSaved, err := repo.FindByID(ctx, eq.ID)
	if err != nil {
		t.Fatalf("FindByID reload err = %v", err)
	}
	reloadedSvc := NewService(repo, zap.NewNop())
	reloadedSvc.SetGameDataManager(mgr)
	props, err := reloadedSvc.GetQiLingProp(ctx, 1, rawSaved.ID)
	if err != nil || !isValidQiLingProps(props) {
		t.Fatalf("GetQiLingProp after reload = (%+v, %v), want valid 3 slots", props, err)
	}
}

func TestFIX118_ConcurrentQiLingSameItemRace(t *testing.T) {
	mgr := newFIX118QiLingManager(t)
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "ql", 160, 0)
	char.ID = 1
	charRepo := newBankTestCharRepo(char)
	repo := newItemServiceTestRepo()
	_ = repo.Create(ctx, &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, StackCount: 1})
	_ = repo.Create(ctx, &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: QiLingStoneTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 8})
	svc := NewService(repo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)
	svc.SetGameDataManager(mgr)

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = svc.UpdateQiLingProp(ctx, 1, 1, false)
		}(i)
	}
	wg.Wait()

	okCount := 0
	for _, e := range errs {
		if e == nil {
			okCount++
		}
	}
	if okCount != 2 && okCount != 1 {
		t.Fatalf("expected 1 or 2 successes, got %d errs=%v", okCount, errs)
	}
	st, _ := svc.GetItemByID(ctx, 1, 2)
	wantLeft := 8 - 4*okCount
	if wantLeft == 0 && st != nil {
		t.Fatalf("expected 0 stones left, got %d", st.StackCount)
	}
	if wantLeft > 0 && (st == nil || st.StackCount != wantLeft) {
		t.Fatalf("expected %d stones left, got %+v", wantLeft, st)
	}
}
