// FIX_35 RTMP handler tests for Pet Evolution, Feather, Contract Pet, and ActivePet live onRefreshPetProp pushes.
package pet

import (
	"encoding/json"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFIX35_EvolutionFeatherAndContractHandlersFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		char := domainchar.NewCharacter(uuid.New(), "EvoHero", 5, 0)
		char.ID = 20
		char.NpPoint = 5000
		char.Gold = 5000

		gd := gamedata.NewManager(nil, zap.NewNop())
		hbRaw, _ := json.Marshal(models.CreatureHandbookTemplate{ID: 1, RelateID: 19, EvolutionID: 1407, ClassID: 5, PropType: 1, PropNum: 500, ActiveNum1: 100})
		_ = gd.GetCache().LoadTable(models.TableCreatureHandbook, []json.RawMessage{hbRaw})
		creRaw, _ := json.Marshal(models.CreatureTemplate{
			ID: 1407, Name: "Evolved", AttStrength: 10, AttStamina: 10,
			AptStrength: 1000, AptAgility: 1000, AptStamina: 1000, AptIntelligence: 1000, AptEnergy: 1000, GrowBase: 1.5,
		})
		_ = gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{creRaw})
		conRaw, _ := json.Marshal(models.PetContractTemplate{
			ID: 1, ReqExp: 60, ReqNum: 1,
			Prop1: 1, PropNum1: 0.27, ExtraNum1: 0.13,
		})
		_ = gd.GetCache().LoadTable(models.TablePetContract, []json.RawMessage{conRaw})

		p := &domainpet.Pet{
			ID: 601, CharacterID: 20, TemplateID: 19, Name: "Angel", Level: 50,
			AptStrength: 1000, AptAgility: 1000, AptStamina: 1000, AptIntelligence: 1000, AptEnergy: 1000,
			GrowRate: 1.5, Life: 10000, Property: map[string]interface{}{"state": 1, "binded": 1},
		}
		petRepo := &fix35MemPetRepo{pets: map[int64]*domainpet.Pet{601: p}}
		svc := apppet.NewService(petRepo, zap.NewNop())
		svc.SetCharacterRepository(&petHBCharRepo{char: char})
		svc.SetStatFeatureRepository(&petHBFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{
			domainfeature.FeatureActivePet: {CharacterID: 20, FeatureKey: domainfeature.FeatureActivePet, State: map[string]interface{}{"1": map[string]interface{}{"activedNum": 100, "actived": true}}},
		}})
		svc.SetFusionRollFunc(func(int) int { return 0 })
		svc.SetGameDataManager(gd)

		h := NewHandler(svc, nil, zap.NewNop())
		d := rtmp.NewRPCDispatcher(zap.NewNop())
		h.RegisterHandlers(d)

		tr := &petHBTransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetTransport(tr)
		conn.SetCharacter("20")
		conn.SetSceneInfo(1, 20)

		evoRaw, err := d.Dispatch(conn, "toPetEnvolution", []interface{}{float64(601)})
		if err != nil {
			t.Fatalf("ws=%v toPetEnvolution err=%v", ws, err)
		}
		evoMap := evoRaw.(map[string]interface{})
		if evoMap["tid"] != 1407 || !tr.has("onUpdatePet") || !tr.has("onRefreshPetProp") {
			t.Fatalf("ws=%v unexpected evolution resp=%+v cmds=%v", ws, evoMap, tr.cmds)
		}

		tr.cmds = nil
		fRaw, err := d.Dispatch(conn, "toPetFeather", []interface{}{float64(601), false})
		if err != nil {
			t.Fatalf("ws=%v toPetFeather err=%v", ws, err)
		}
		if fRaw.(map[string]interface{})["stage"] != 1 || !tr.has("onRefreshPetProp") || !tr.has("onUPP") {
			t.Fatalf("ws=%v unexpected feather resp=%+v cmds=%v", ws, fRaw, tr.cmds)
		}

		tr.cmds = nil
		if _, err := d.Dispatch(conn, "contractPet", []interface{}{float64(1), false}); err != nil {
			t.Fatalf("ws=%v contractPet confirm err=%v", ws, err)
		}
		if !tr.has("onEnsureBuyContract") {
			t.Fatalf("ws=%v expected onEnsureBuyContract when missing stones, cmds=%v", ws, tr.cmds)
		}

		tr.cmds = nil
		cRaw, err := d.Dispatch(conn, "contractPet", []interface{}{float64(1), true})
		if err != nil {
			t.Fatalf("ws=%v contractPet autoBuy err=%v", ws, err)
		}
		if cRaw.(map[string]interface{})["newLvl"] != 1 || !tr.has("onRefreshPetProp") || !tr.has("onUPP") {
			t.Fatalf("ws=%v unexpected contractPet resp=%+v cmds=%v", ws, cRaw, tr.cmds)
		}
	}
}
