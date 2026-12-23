// FIX_42 regressions: skill kept through inlay, stack split on refine, inlay rules, empty equipment reply and fee order.
package petstone

import (
	"context"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
)

func fix42Service(t *testing.T, char *domainchar.Character, entries map[int]*BagEntry) (*Service, *fakeCharRepo) {
	t.Helper()
	svc, repo := newTestService(t, char)
	if err := svc.saveBag(context.Background(), char.ID, &BagState{Slots: entries}); err != nil {
		t.Fatalf("seed bag: %v", err)
	}
	return svc, repo
}

func TestFIX42_RefineSplitsOneStoneFromStack(t *testing.T) {
	svc, _ := fix42Service(t, &domainchar.Character{ID: 1, EnergyStone: 500}, map[int]*BagEntry{0: {Giid: 18, StackNum: 5}})
	res, err := svc.ChangeEnergy(context.Background(), 1, 0, skillTypePassive)
	if err != nil {
		t.Fatalf("ChangeEnergy: %v", err)
	}
	bag, _ := svc.loadBag(context.Background(), 1)
	if e := bag.Slots[0]; e == nil || e.StackNum != 4 || e.SkillID != 0 {
		t.Fatalf("source stack = %+v, want 4 plain stones", e)
	}
	if e := bag.Slots[res.NewSid]; res.NewSid == 0 || e == nil || e.StackNum != 1 || e.SkillID != res.SkillID {
		t.Fatalf("refined stone = %+v at %d", e, res.NewSid)
	}
}

func TestFIX42_InlayKeepsSkillAndReportsIt(t *testing.T) {
	ctx := context.Background()
	svc, _ := fix42Service(t, &domainchar.Character{ID: 1}, map[int]*BagEntry{0: {Giid: 18, StackNum: 1, SkillID: 3303}})
	if _, err := svc.Set(ctx, 1, 90001, EnergySlot, 0); err != nil {
		t.Fatalf("Set: %v", err)
	}
	raw, err := svc.GetByEid(ctx, 1, 90001)
	if err != nil {
		t.Fatalf("GetByEid: %v", err)
	}
	row, ok := raw.(map[string]interface{})["1"].([]interface{})
	if !ok || row[0] != 18 || row[2] != 3303 {
		t.Fatalf("getPetStoneByEid = %v, want slot 1 [18 0 3303]", raw)
	}
}

func TestFIX42_EmptyPetEquipmentIsNotMinusOne(t *testing.T) {
	svc, _ := fix42Service(t, &domainchar.Character{ID: 1}, map[int]*BagEntry{})
	raw, err := svc.GetByEid(context.Background(), 1, 90001)
	if m, ok := raw.(map[string]interface{}); err != nil || !ok || len(m) != 0 {
		t.Fatalf("pet equipment without stones must answer {}, got %v err=%v", raw, err)
	}
	if raw, _ := svc.GetByEid(context.Background(), 1, 90003); raw != -1 {
		t.Fatalf("non-pet equipment must answer -1, got %v", raw)
	}
}

func TestFIX42_SetRules(t *testing.T) {
	ctx := context.Background()
	svc, _ := fix42Service(t, &domainchar.Character{ID: 1}, map[int]*BagEntry{0: {Giid: 16, StackNum: 3}, 1: {Giid: 18, StackNum: 1}, 2: {Giid: 24, StackNum: 1}})
	if _, err := svc.Set(ctx, 1, 90003, 2, 0); !errors.Is(err, ErrNotPetEquipment) {
		t.Fatalf("hero equipment: %v", err)
	}
	if _, err := svc.Set(ctx, 1, 555, 2, 0); !errors.Is(err, ErrNotPetEquipment) {
		t.Fatalf("unknown equipment: %v", err)
	}
	if _, err := svc.Set(ctx, 1, 90001, EnergySlot, 0); !errors.Is(err, ErrEnergySlotOnly) {
		t.Fatalf("plain stone in energy slot: %v", err)
	}
	if _, err := svc.Set(ctx, 1, 90001, 2, 0); err != nil {
		t.Fatalf("plain stone: %v", err)
	}
	if _, err := svc.Set(ctx, 1, 90001, EnergySlot, 1); !errors.Is(err, ErrDuplicateProp) {
		t.Fatalf("same prop twice on one equipment: %v", err)
	}
	if _, err := svc.Set(ctx, 1, 90001, EnergySlot, 2); err != nil {
		t.Fatalf("other prop: %v", err)
	}
	if _, err := svc.Set(ctx, 1, 90002, 2, 0); err != nil {
		t.Fatalf("same prop on another equipment: %v", err)
	}
}

func TestFIX42_ComposePaysMoneyBindFirst(t *testing.T) {
	svc, repo := fix42Service(t, &domainchar.Character{ID: 1, MoneyBind: 300000, Money: 300000}, map[int]*BagEntry{0: {Giid: 16, StackNum: 4}})
	if _, err := svc.Compose(context.Background(), 1, 0, 2); err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if c := repo.chars[1]; c.MoneyBind != 0 || c.Money != 100000 {
		t.Fatalf("moneyBind=%d money=%d, want 0 / 100000", c.MoneyBind, c.Money)
	}
	if _, err := svc.Compose(context.Background(), 1, 0, 1); !errors.Is(err, ErrInsufficientSil) {
		t.Fatalf("want ErrInsufficientSil, got %v", err)
	}
}

func TestFIX42_GrantStone(t *testing.T) {
	svc, _ := fix42Service(t, &domainchar.Character{ID: 1}, map[int]*BagEntry{0: {Giid: 17, StackNum: 1}})
	if _, bag, err := svc.GrantStone(context.Background(), 1, 5, 4); err != nil || len(bag) != 1 {
		t.Fatalf("grant: bag=%v err=%v", bag, err)
	}
	got, _ := svc.loadBag(context.Background(), 1)
	if got.Slots[0].StackNum != 2 {
		t.Fatalf("stone not stacked: %+v", got.Slots[0])
	}
	if _, _, err := svc.GrantStone(context.Background(), 1, 5, 99); !errors.Is(err, ErrStoneNotFound) {
		t.Fatalf("unknown prop: %v", err)
	}
}
