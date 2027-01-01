// FIX_49 regression tests of what a battle row carries: the special pets with a model both clients can load and skills
// that do something visible, and characters with the right body, wing, dress and Hồn Khí for either client.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/petseed"

	"go.uber.org/zap"
)

const fix49Wing = int64(2070390001001)

type fix49Equipment struct{ EquipmentStatsProvider }

func (fix49Equipment) AggregateEquipmentStats(context.Context, int64) domainchar.EquipmentStatBonuses {
	return domainchar.EquipmentStatBonuses{}
}

func (fix49Equipment) ResolveBattleAppearance(context.Context, *domainchar.Character) appitem.CharacterAppearance {
	return appitem.CharacterAppearance{WeaponResCode: 2070030001001, Star: 7, WingResCode: fix49Wing}
}

type fix49Visuals map[string]interface{}

func (v fix49Visuals) VisualState(context.Context, int64) (map[string]interface{}, int) {
	return v, 8001
}

func fix49Service(t *testing.T, data *gamedata.Manager, chars ...*domainchar.Character) *Service {
	t.Helper()
	repo := &expBookCharRepo{chars: map[int64]*domainchar.Character{}}
	for _, char := range chars {
		repo.chars[char.ID] = char
	}
	svc := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, repo, nil, &testPetRepo{}, zap.NewNop())
	svc.SetGameDataManager(data)
	svc.SetEquipmentStatsProvider(fix49Equipment{})
	svc.SetVisualStateProvider(fix49Visuals{"1": map[string]interface{}{"did": "9", "isShow": "1", "showLvl": "1"}})
	return svc
}

func TestFix49_SpecialPetsStandInBattleWithTheirModel(t *testing.T) {
	data := petseed.SpecialPets(t)
	svc := fix49Service(t, data)
	for _, tid := range petseed.SpecialPetIDs {
		pet := &domainpet.Pet{ID: 9, TemplateID: tid, Name: "Pet", Level: 60, GrowRate: 1.5, CurrentHP: 100, MaxHP: 100, Property: map[string]interface{}{}}
		svc.populateBattlePetCreatureData(pet)
		dto := svc.buildPetParticipantFromPet(context.Background(), pet, 1, 15).ToDTO()
		if want := int(data.GetCreature(tid).ResCode); dto["resCode"] != want || want/1e9 != 2060 {
			t.Fatalf("pet %d: battle resCode %v, want %d", tid, dto["resCode"], want)
		}
		if dto["iconCode"] == nil || dto["cid"] != int64(1) {
			t.Fatalf("pet %d: battle row %v", tid, dto)
		}
		if _, sent := dto["isShowPSV"]; sent {
			t.Fatalf("pet %d has no special form on", tid)
		}
		pet.Property["isShowPSV"] = int64(2060100100063)
		if got := svc.buildPetParticipantFromPet(context.Background(), pet, 1, 15).ToDTO()["isShowPSV"]; got != int64(2060100100063) {
			t.Fatalf("pet %d: battle isShowPSV = %T %v", tid, got, got)
		}
	}
}

func TestFix49_SpecialPetSkillsDoSomethingInBattle(t *testing.T) {
	data := petseed.SpecialPets(t)
	adapter := NewGamedataSkillAdapter(data)
	for _, tid := range petseed.SpecialPetIDs {
		book := data.GetCreatureHandbookByCreatureID(tid)
		if book == nil {
			book = data.GetCreatureHandbookByEvolvedID(tid)
		}
		if book == nil {
			t.Fatalf("pet %d is in no handbook row", tid)
		}
		for _, id := range []int{int(book.SkillId1), int(book.SkillId2), int(book.SkillId3), int(book.SkillId4)} {
			info := adapter.GetSkillInfo(id)
			if id <= 0 || info != nil && info.Kind == 2 {
				continue
			}
			if info == nil || info.Pet == nil {
				t.Fatalf("pet %d: skill %d cannot be used", tid, id)
			}
			seen := false
			for try := 0; try < 200 && !seen; try++ {
				f := newFix47Fight(adapter)
				f.curse(f.owner)
				before := f.state()
				f.turn.SetCommand(&combat.BattleCommand{ActorID: f.pet.ID, TargetID: f.foes[0].ID, ActionType: combat.ClientActionSkill, SkillID: id})
				f.turn.ProcessNextActor()
				after := f.state()
				for who := range before {
					seen = seen || who != f.pet.ID && before[who] != after[who]
				}
			}
			if !seen {
				t.Errorf("pet %d: skill %d (%s) changed nothing in 200 tries", tid, id, info.Template.Name)
			}
		}
	}
}

func TestFix49_CharacterRowCarriesWholeLook(t *testing.T) {
	class := `{"id":1,"res_code_male":2050070000001,"res_code_female":2050080000001,"icon_code_male":3050070000001,"icon_code_female":3050080000001}`
	data := petseed.SpecialPets(t)
	fix49LoadClass(t, data, class)
	for gender, body := range map[int]string{0: "2050070000001", 1: "2050080000001"} {
		svc := fix49Service(t, data, &domainchar.Character{ID: 1, ClassID: 1, Gender: gender, Level: 50})
		player, err := svc.buildPlayerParticipant(context.Background(), 1, 10)
		if err != nil {
			t.Fatal(err)
		}
		dto := player.ToDTO()
		if dto["resCode"] != body || dto["gender"] != gender {
			t.Fatalf("gender %d stands in battle as %v (gender %v), want %s", gender, dto["resCode"], dto["gender"], body)
		}
		if dto["wingResCode"] != fix49Wing || dto["dressResCode"] != noDressResCode || dto["wp"] != "2070030001001" || dto["star"] != "7" {
			t.Fatalf("battle look %v", dto)
		}
		if deco, ok := dto["decoInfo"].(map[string]interface{}); !ok || deco["1"] == nil || dto["prsUseId"] != 8001 {
			t.Fatalf("battle Hồn Khí %v form %v", dto["decoInfo"], dto["prsUseId"])
		}
	}
}

func TestFix49_CharacterSkillsNameTheBuffIcon(t *testing.T) {
	adapter := NewGamedataSkillAdapter(petseed.SpecialPets(t))
	for skill, icon := range map[int]int{1767: 14, 1778: 162, 7059: 0, 7074: 0} {
		if got := adapter.GetSkillInfo(skill).BuffIconID; got != icon {
			t.Errorf("skill %d shows buff %d, want %d (Flash has no rows 3441 to 3999)", skill, got, icon)
		}
	}
}

func fix49LoadClass(t *testing.T, data *gamedata.Manager, row string) {
	t.Helper()
	if err := data.GetCache().LoadTable(models.TableClass, []json.RawMessage{json.RawMessage(row)}); err != nil {
		t.Fatal(err)
	}
}
