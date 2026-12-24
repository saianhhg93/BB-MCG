// FIX_47 regression tests: attribute gear (Bụi Thường Thế, Đỉnh Thường Thế) enhances the pet's Trảm Linh while worn,
// and Mệnh Hồn gems add their stats. The rows are the real ones of the database.
package pet

import (
	"context"
	"sync"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/testsupport/petseed"

	"go.uber.org/zap"
)

const (
	fix47Dust = 2240
	fix47Peak = 2239
)

func newFix47GearEnv(t *testing.T, colors map[int64][2]int, skill int) *fix41Env {
	t.Helper()
	pet := fix41Pet()
	pet.Property["skill1"], pet.Property["skill2"] = skill, 5551
	pet.CreatureData["classId"] = 1
	var gear []*domainitem.Item
	for id, spec := range colors {
		item := fix41Gear(id, spec[0], int(id))
		item.Properties = map[string]interface{}{"color": spec[1]}
		gear = append(gear, item)
	}
	env := newFix41Env(t, pet, gear...)
	env.svc.SetGameDataManager(petseed.Manager(t))
	return env
}

func (e *fix41Env) skillOnRelog(t *testing.T) (*domainpet.Pet, int) {
	t.Helper()
	e.svc = relogged(e)
	pet, err := e.svc.GetPetDetail(context.Background(), 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	stored := petSkillSlotValue(pet, 1)
	return pet, pet.EffectiveSkillID(stored)
}

func relogged(e *fix41Env) *Service {
	svc := NewService(e.pets, zap.NewNop())
	svc.SetItemRepository(e.items)
	svc.SetCharacterRepository(e.chars)
	svc.SetItemService(e.svc.itemService)
	svc.SetGameDataManager(e.svc.gameDataManager)
	return svc
}

func TestFix47_AttributeGearEnhancesTheSkillWhileWorn(t *testing.T) {
	for _, gear := range []int{fix47Dust, fix47Peak} {
		for level := 0; level < 3; level++ {
			for color, want := range map[int]int{0: 6903, 2: 6903, 3: 6906, 4: 6909} {
				ctx, base := context.Background(), 6903+level
				env := newFix47GearEnv(t, map[int64][2]int{100: {gear, color}}, base)
				res, err := env.svc.EquipPetItem(ctx, 1, 10, 100)
				if err != nil {
					t.Fatalf("equip %d: %v", gear, err)
				}
				if got := res.Pet.EffectiveSkillID(base); got != want+level {
					t.Fatalf("gear %d colour %d: skill %d becomes %d, want %d", gear, color, base, got, want+level)
				}
				pet, got := env.skillOnRelog(t)
				if got != want+level || petSkillSlotValue(pet, 1) != base || pet.BattleSkillIDs()[got] != got || pet.BattleSkillIDs()[base] != got {
					t.Fatalf("after relog: stored %d, effective %d, battle %v", petSkillSlotValue(pet, 1), got, pet.BattleSkillIDs())
				}
				if pet.EffectiveSkillID(5551) != 5551 {
					t.Fatal("gear changed a skill of another set")
				}
				if _, err := env.svc.UnequipPetItem(ctx, 1, 10, 100); err != nil {
					t.Fatalf("unequip: %v", err)
				}
				if _, got := env.skillOnRelog(t); got != base {
					t.Fatalf("after unequip the skill is %d, want %d", got, base)
				}
			}
		}
	}
}

func TestFix47_EnhancedNamesCarryTheirMarks(t *testing.T) {
	data := petseed.Manager(t)
	for id, want := range map[int]string{6903: "Trảm Linh", 6906: "◆Trảm Linh◆", 6909: "★Trảm Linh★"} {
		if got := data.GetSkill(id).Name; got != want {
			t.Fatalf("skill %d = %q, want %q", id, got, want)
		}
	}
}

func TestFix47_BetterAttributeGearWins(t *testing.T) {
	ctx := context.Background()
	env := newFix47GearEnv(t, map[int64][2]int{100: {fix47Dust, 4}, 101: {fix47Peak, 3}}, 6903)
	for _, step := range []struct {
		id    int64
		equip bool
		want  int
	}{{101, true, 6906}, {100, true, 6909}, {100, false, 6906}, {101, false, 6903}} {
		var err error
		if step.equip {
			_, err = env.svc.EquipPetItem(ctx, 1, 10, step.id)
		} else {
			_, err = env.svc.UnequipPetItem(ctx, 1, 10, step.id)
		}
		if _, got := env.skillOnRelog(t); err != nil || got != step.want {
			t.Fatalf("step %+v: skill %d, err %v", step, got, err)
		}
	}
}

type fix47Souls struct {
	mu   sync.Mutex
	gems map[string]interface{}
}

func (s *fix47Souls) PetSoulInfo(context.Context, int64) map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	return map[string]interface{}{"openNum": 0, "openNum2": 0, "data": s.gems}
}

func TestFix47_SoulGemsRaiseThePetsStats(t *testing.T) {
	ctx := context.Background()
	env := newFix47GearEnv(t, nil, 6903)
	souls := &fix47Souls{}
	env.svc.SetSoulProvider(souls)
	bare, err := env.svc.GetPetDetail(ctx, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	attack, hp := bare.GetCombatStats()["attack"], bare.MaxHP
	souls.gems = map[string]interface{}{"1": map[string]interface{}{"sid": 51}, "2": map[string]interface{}{"sid": 1}}
	gemmed, _ := env.svc.GetPetDetail(ctx, 1, 10)
	if got := gemmed.GetCombatStats()["attack"]; got != attack+500 || gemmed.MaxHP != hp+2000 {
		t.Fatalf("attack %d -> %d, hp %d -> %d, want +500 and +2000", attack, got, hp, gemmed.MaxHP)
	}
	souls.gems = nil
	if again, _ := env.svc.GetPetDetail(ctx, 1, 10); again.GetCombatStats()["attack"] != attack || again.MaxHP != hp {
		t.Fatal("taking the gems out did not take their stats back")
	}
}

func TestFix47_SoulSlotsFollowThePetLevel(t *testing.T) {
	for level, want := range map[int]int{1: 0, 79: 0, 80: 5, 99: 5, 100: 6, 119: 6, 120: 7, 139: 7, 140: 8, 160: 8} {
		pet := fix41Pet()
		pet.Level = level
		pet.SoulInfo = map[string]interface{}{"openNum": 0}
		data := pet.ToDTO()["data"].(map[string]interface{})
		info, _ := data["soulInfo"].(map[string]interface{})
		if got := pet.SoulOpenSlots(); got != want || info["openNum"] != want {
			t.Fatalf("level %d opens %d (sent %v), want %d", level, got, info["openNum"], want)
		}
	}
}
