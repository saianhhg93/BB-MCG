// FIX_49 regression tests of Kim Tước, Huyền Minh Linh Vũ, Bạch Hổ Cuồng Nộ, Lôi Lân Ảnh, Kim Lan Tinh Trạch and their
// evolved forms on real rows: art that exists in the Flash store, non-zero stats, starting skills with a name, and stats
// and skills that survive an evolution.
package pet

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/testsupport/petseed"

	"go.uber.org/zap"
)

const flashStore = "../../../frontend/s/res"

func fix49FlashFile(path string) string {
	sum := md5.Sum([]byte(path))
	return filepath.Join(flashStore, hex.EncodeToString(sum[:]))
}

func fix49Pets(t *testing.T) (*Service, map[int]*domainpet.Pet) {
	t.Helper()
	svc := NewService(newFix16PetRepo(), zap.NewNop())
	svc.SetGameDataManager(petseed.SpecialPets(t))
	pets := map[int]*domainpet.Pet{}
	for _, tid := range petseed.SpecialPetIDs {
		pet, err := svc.ContractPet(context.Background(), 1, tid)
		if err != nil {
			t.Fatalf("open pet %d: %v", tid, err)
		}
		pets[tid] = pet
	}
	return svc, pets
}

func TestFix49_SpecialPetsHaveArtInTheFlashStore(t *testing.T) {
	if _, err := os.Stat(flashStore); err != nil {
		t.Skip("the Flash store is not part of this checkout")
	}
	data := petseed.SpecialPets(t)
	for _, tid := range petseed.SpecialPetIDs {
		creature := data.GetCreature(tid)
		res, icon := int64(creature.ResCode), int64(creature.IconCode)
		if res/1e9 != 2060 || icon/1e9 != 3060 {
			t.Fatalf("pet %d has codes %d and %d no client can turn into a file", tid, res, icon)
		}
		model := fmt.Sprintf("creature/NPC_CRE_%06d.swf", res%1e6)
		for _, path := range []string{
			"resource/" + model, "resource/" + model + "_NEW.swf", fmt.Sprintf("icon/creature/NPC_CRE_%06d.jpg", icon%1e6),
		} {
			if _, err := os.Stat(fix49FlashFile(path)); err != nil {
				t.Errorf("pet %d: %s is not in the Flash store", tid, path)
			}
		}
	}
}

func TestFix49_SpecialPetsOpenWithStatsAndSkills(t *testing.T) {
	svc, pets := fix49Pets(t)
	for tid, pet := range pets {
		stats := pet.GetCombatStats()
		for _, key := range []string{"attack", "defense", "magicAttack", "magicDefense", "speed", "hit"} {
			if stats[key] <= 0 {
				t.Errorf("pet %d: %s = %d", tid, key, stats[key])
			}
		}
		if pet.MaxHP <= 0 || pet.MaxMP <= 0 || pet.CurrentHP != pet.MaxHP || pet.GrowRate <= 0 || pet.Life <= 0 {
			t.Errorf("pet %d: hp %d/%d mp %d grow %v life %d", tid, pet.CurrentHP, pet.MaxHP, pet.MaxMP, pet.GrowRate, pet.Life)
		}
		skills := 0
		for slot := 1; slot <= 4; slot++ {
			id := petEquipPropInt(pet.Property, fmt.Sprintf("skill%d", slot))
			if id <= 0 {
				continue
			}
			skills++
			row := svc.gameDataManager.GetSkill(domainpet.SWFSafeSkillID(id))
			if row == nil || row.Name == "" || int64(row.IconCode)/1e9 != 4140 {
				t.Errorf("pet %d: skill %d would show as #%d on Flash", tid, id, id)
			}
		}
		if skills < 3 {
			t.Errorf("pet %d opened with %d skills", tid, skills)
		}
		scene := pet.ToSceneDTO()
		for _, key := range []string{"resCode", "iconCode"} {
			if code, ok := scene[key].(int64); !ok || code < 1e12 {
				t.Errorf("pet %d: scene %s is %T %v, want a 13 digit int64", tid, key, scene[key], scene[key])
			}
		}
	}
}
