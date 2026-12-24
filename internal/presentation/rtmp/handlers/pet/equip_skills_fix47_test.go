// FIX_47 contract test for Flash and H5: putting attribute gear on or taking it off pushes the pet's skill slots with
// the enhanced or the plain skill id, and the pet data sent to the client agrees with them.
package pet

import (
	"context"
	"strconv"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/petseed"

	"go.uber.org/zap"
)

type fix47Transport struct {
	petHBTransport
	mu     sync.Mutex
	skills []interface{}
}

func (t *fix47Transport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if method == "onUpdatePet" && len(args) == 3 && args[1] == "skill1" {
		t.skills = append(t.skills, args[2])
	}
	return nil
}

func (t *fix47Transport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *fix47Transport) last() interface{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.skills) == 0 {
		return nil
	}
	return t.skills[len(t.skills)-1]
}

func TestFix47_AttributeGearPushesTheEnhancedSkill(t *testing.T) {
	for _, ws := range []bool{false, true} {
		for color, want := range map[int]float64{3: 6906, 4: 6909} {
			items := &fix41ItemRepo{items: map[int64]*domainitem.Item{5: {
				ID: 5, CharacterID: 20, TemplateID: 2240, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag,
				SlotIndex: 5, StackCount: 1, Properties: map[string]interface{}{"color": color},
			}}}
			pets := &fix35MemPetRepo{pets: map[int64]*domainpet.Pet{601: {
				ID: 601, CharacterID: 20, TemplateID: 2246, Level: 60, GrowRate: 2.2, AptStrength: 1500,
				Property: map[string]interface{}{"skill1": 6903}, CreatureData: map[string]interface{}{"id": 1, "classId": 1, "qLevel": 3},
			}}}
			svc := apppet.NewService(pets, zap.NewNop())
			svc.SetCharacterRepository(&petHBCharRepo{char: &domainchar.Character{ID: 20}})
			svc.SetItemRepository(items)
			svc.SetItemService(appitem.NewService(items, zap.NewNop()))
			svc.SetGameDataManager(petseed.Manager(t))
			d := rtmp.NewRPCDispatcher(zap.NewNop())
			NewHandler(svc, nil, zap.NewNop()).RegisterHandlers(d)
			conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
			if ws {
				conn.SetProtocol("ws")
			}
			tr := &fix47Transport{}
			conn.SetTransport(tr)
			conn.SetCharacter("20")

			for _, step := range []struct {
				method string
				want   float64
			}{{"petEquipOn", want}, {"petEquipOff", 6903}} {
				if _, err := d.Dispatch(conn, step.method, []interface{}{float64(601), float64(5)}); err != nil {
					t.Fatal(err)
				}
				if got := tr.last(); got != step.want {
					t.Fatalf("ws=%v colour %d %s pushed skill1 = %v, want %v", ws, color, step.method, got, step.want)
				}
				pet, err := svc.GetPetDetail(context.Background(), 20, 601)
				if err != nil {
					t.Fatal(err)
				}
				data := pet.ToDTO()["data"].(map[string]interface{})
				if sent := domainNumber(data["skill1"]); sent != step.want {
					t.Fatalf("ws=%v colour %d %s: pet data holds skill1 = %v", ws, color, step.method, data["skill1"])
				}
			}
		}
	}
}

func domainNumber(value interface{}) float64 {
	switch v := value.(type) {
	case int:
		return float64(v)
	case float64:
		return v
	case string:
		parsed, _ := strconv.ParseFloat(v, 64)
		return parsed
	}
	return -1
}
