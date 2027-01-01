// FIX_115 Track B Part C/D tests verifying character element, pet element, and sublimation mods enter battle properly.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func setupFIX115BEncounterDeps(t *testing.T) (*Service, *memrepo.Characters, *memrepo.Items, *memrepo.Pets) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	subRow, _ := json.Marshal(map[string]interface{}{"id": 50, "element_num": 0.10})
	subPetRow, _ := json.Marshal(map[string]interface{}{"id": 50, "element_num": 0.15})
	atkTpl, _ := json.Marshal(map[string]interface{}{"id": 8001, "kind": 1, "position": 6, "name": "Vu Khi"})
	defTpl, _ := json.Marshal(map[string]interface{}{"id": 8002, "kind": 1, "position": 2, "name": "Ao Giap"})
	petAtkTpl, _ := json.Marshal(map[string]interface{}{"id": 8003, "kind": 9, "position": 50, "name": "Vu Khi Pet"})
	_ = mgr.GetCache().LoadTable(models.TableSublimation, []json.RawMessage{subRow})
	_ = mgr.GetCache().LoadTable(models.TableSublimationPet, []json.RawMessage{subPetRow})
	_ = mgr.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{atkTpl, defTpl, petAtkTpl})

	char1 := &domainchar.Character{ID: 1, Name: "P1", Level: 50, CurrentHP: 1000, MaxHP: 1000, Ee: "0"}
	char2 := &domainchar.Character{ID: 2, Name: "P2", Level: 50, CurrentHP: 1000, MaxHP: 1000, Ee: "0"}
	chars := memrepo.NewCharacters(char1, char2)
	items := memrepo.NewItems(
		&domainitem.Item{
			ID: 11, CharacterID: 1, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeEquipped, SlotIndex: 5, StackCount: 1,
			Properties: map[string]interface{}{"element": 6, "flag": `{"sublimeId":50,"sublimeElement":6}`},
		},
		&domainitem.Item{
			ID: 12, CharacterID: 1, TemplateID: 8002, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeEquipped, SlotIndex: 1, StackCount: 1,
			Properties: map[string]interface{}{"element": 6, "flag": `{"sublimeId":50,"sublimeElement":5}`},
		},
		&domainitem.Item{
			ID: 13, CharacterID: 1, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeEquipped, SlotIndex: 6, StackCount: 1,
			Properties: map[string]interface{}{"element": 6, "flag": `{"sublimeId":0,"sublimeElement":6}`},
		},
		&domainitem.Item{
			ID: 14, CharacterID: 1, TemplateID: 8002, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeEquipped, SlotIndex: 2, StackCount: 1,
			Properties: map[string]interface{}{"element": 3, "flag": `{"sublimeId":999,"sublimeElement":4}`},
		},
		&domainitem.Item{
			ID: 21, CharacterID: 1, TemplateID: 8003, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypePetEquipped, SlotIndex: 0, StackCount: 1,
			Properties: map[string]interface{}{"flag": `{"sublimeId":50,"sublimeElement":6}`},
		},
	)
	pet := &domainpet.Pet{
		ID:          501,
		CharacterID: 1,
		Name:        "FirePet",
		Level:       50,
		Element:     6,
		CurrentHP:   500,
		MaxHP:       500,
		IsFollowing: true,
	}
	pet.SetEquipmentItemID(1, 21)
	pets := memrepo.NewPets(pet)

	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetGameDataManager(mgr)
	petSvc := apppet.NewService(pets, zap.NewNop())
	petSvc.SetGameDataManager(mgr)
	petSvc.SetItemRepository(items)

	svc := NewService(nil, nil, nil, chars, nil, pets, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetItemService(itemSvc)
	svc.SetEquipmentStatsProvider(itemSvc)
	svc.SetPetService(petSvc)

	return svc, chars, items, pets
}

func TestFIX115B_CharacterElementAndSublimationEnterBattle(t *testing.T) {
	svc, _, _, _ := setupFIX115BEncounterDeps(t)
	ctx := context.Background()

	p, err := svc.buildPlayerParticipant(ctx, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if p.Element != 6 {
		t.Fatalf("player.Element = %d, want 6", p.Element)
	}
	dto := p.ToDTO()
	if _, hasElem := dto["element"]; hasElem {
		t.Fatalf("character battle DTO must not expose element key, got %v", dto["element"])
	}
	if dto["ee"] != "6" {
		t.Fatalf("character battle DTO ee = %v, want \"6\"", dto["ee"])
	}
	if p.SublimeElemBonus[6] != 0.10 {
		t.Fatalf("SublimeElemBonus[6] = %v, want 0.10", p.SublimeElemBonus[6])
	}
	if p.SublimeElemReduce[5] != 0.10 {
		t.Fatalf("SublimeElemReduce[5] = %v, want 0.10", p.SublimeElemReduce[5])
	}
	if p.SublimeElemReduce[4] != 0 {
		t.Fatalf("invalid sublimeId=999 should be ignored, got %v", p.SublimeElemReduce[4])
	}
}

func TestFIX115B_PetElementAndSublimationEnterBattle(t *testing.T) {
	svc, _, _, pets := setupFIX115BEncounterDeps(t)
	pet, _ := pets.FindByID(context.Background(), 501)
	p := svc.buildPetParticipantFromPet(context.Background(), pet, 1, 1)
	if p == nil {
		t.Fatal("expected pet participant")
	}
	if p.Element != 6 {
		t.Fatalf("pet.Element = %d, want 6", p.Element)
	}
	if p.EntityType != domaincombat.ParticipantTypePet {
		t.Fatalf("pet entityType = %v, want pet", p.EntityType)
	}
	if p.SublimeElemBonus[6] != 0.15 {
		t.Fatalf("pet SublimeElemBonus[6] = %v, want 0.15", p.SublimeElemBonus[6])
	}
}

func TestFIX115B_CharacterElementEntersBattle_PVP_And_Party(t *testing.T) {
	svc, _, _, _ := setupFIX115BEncounterDeps(t)
	battleRepo := &stubBattleRepo{}
	svc.battleRepo = battleRepo
	ctx := context.Background()

	pvpBattle, err := svc.StartPVPBattle(ctx, 1, 2, 1, 1)
	if err != nil {
		t.Fatalf("StartPVPBattle failed: %v", err)
	}
	var pvpChar1 *domaincombat.Participant
	for _, p := range pvpBattle.Participants {
		if p != nil && p.EntityType == domaincombat.ParticipantTypeCharacter && p.EntityID == 1 {
			pvpChar1 = p
		}
	}
	if pvpChar1 == nil || pvpChar1.Element != 6 {
		t.Fatalf("PvP char 1 element = %v, want 6", pvpChar1)
	}

	partyBattle, err := svc.StartPVEBattleWithRoster(ctx, []int64{1, 2}, 1, 1, []NPCTemplateData{{ID: 99, Name: "Slime", Level: 10, Life: 100}}, false)
	if err != nil {
		t.Fatalf("StartPVEBattleWithRoster failed: %v", err)
	}
	var partyChar1 *domaincombat.Participant
	for _, p := range partyBattle.Participants {
		if p != nil && p.EntityType == domaincombat.ParticipantTypeCharacter && p.EntityID == 1 {
			partyChar1 = p
		}
	}
	if partyChar1 == nil || partyChar1.Element != 6 {
		t.Fatalf("Party PvE char 1 element = %v, want 6", partyChar1)
	}
}

type stubBattleRepo struct {
	domaincombat.BattleRepository
}

func (stubBattleRepo) GetByParticipant(string) (*domaincombat.Battle, error) { return nil, nil }
func (stubBattleRepo) Store(*domaincombat.Battle) error                      { return nil }
