// FIX_76 on Flash and H5: gdc(39, petId) and getDataPackageClient(39, petId) answer with the pet the tooltip draws, and
// with its new skill right after the pet changed.
package gamedata

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix76Tables struct{ gamedata.Repository }

func (fix76Tables) GetByTableAndID(_ context.Context, table string, id int) (json.RawMessage, error) {
	if table != "TBL_CREATURE" || id != 2246 {
		return nil, fmt.Errorf("no row %s/%d", table, id)
	}
	return json.RawMessage(`{"id":2246,"name":"Võ Sĩ Shiba","class_id":2,"q_level":3}`), nil
}

func TestFIX76_PetTooltipOnBothClients(t *testing.T) {
	pets := memrepo.NewPets(&domainpet.Pet{
		ID: 10, CharacterID: 1, TemplateID: 2246, Name: "Võ Sĩ Shiba", Level: 60, GrowRate: 2.2, Life: 4321, AttrPoints: 17,
		AptStrength: 1500, AptAgility: 3600, AptStamina: 4000, AptIntelligence: 4800, AptEnergy: 3000,
		Property:     map[string]interface{}{"skill1": 2001},
		CreatureData: map[string]interface{}{"id": 2246, "classId": 2, "qLevel": 3},
	})
	svc := apppet.NewService(pets, zap.NewNop())
	h := NewHandler(gamedata.NewManager(fix76Tables{}, zap.NewNop()), nil, zap.NewNop())
	h.SetPetService(svc)
	for _, kind := range []string{"rtmp", "ws"} {
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		conn.SetProtocol(kind)
		conn.SetCharacter("2")
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, Connection: conn, CharacterID: "2"}
		read := func(rpc func(*rtmp.RPCContext, []interface{}) (interface{}, error), id float64) map[string]interface{} {
			t.Helper()
			answer, err := rpc(ctx, []interface{}{39.0, id})
			if err != nil {
				t.Fatalf("%s: %v", kind, err)
			}
			return answer.(map[string]interface{})
		}
		answer := read(h.GetDataConfig, 10)
		data, _ := answer["data"].(map[string]interface{})
		if answer["type"] != 39 || data["id"] != int64(10) || fmt.Sprint(data["close"]) != "100" || data["life"] != "4321" || data["petName"] != "Võ Sĩ Shiba" || fmt.Sprint(data["skill1"]) != "2001" {
			t.Fatalf("%s: %v", kind, answer)
		}
		for _, key := range []string{"attStrength", "attAgility", "attStamina", "attIntelligence", "attEnergy", "aptStrength", "aptEnergy", "attLastPoint"} {
			if safeInterfaceToInt(data[key]) <= 0 {
				t.Errorf("%s: %s = %v", kind, key, data[key])
			}
		}
		if _, ok := data["envo"]; ok {
			t.Errorf("%s: a pet that did not evolve carries envo", kind)
		}
		pack := read(h.GetDataPackageClient, 10)
		temp, _ := pack["temp"].(map[string]interface{})
		if pack["type"] != 39 || pack["index"] != 10 || pack["inst"].(map[string]interface{})["life"] != "4321" || temp["qLevel"] != 3.0 {
			t.Fatalf("%s package: %v", kind, pack)
		}
		if gone := read(h.GetDataConfig, 99); gone["data"] != nil {
			t.Errorf("%s: an unknown pet answers %v", kind, gone)
		}

		changed, _ := pets.FindByID(context.Background(), 10)
		changed.Property["skill2"], changed.Property["aptStrengthEvolution"], changed.Property["aptEnergyEvolution"] = 2002, 12, 7.0
		if err := pets.Save(context.Background(), changed); err != nil {
			t.Fatal(err)
		}
		data = read(h.GetDataConfig, 10)["data"].(map[string]interface{})
		if fmt.Sprint(data["skill2"]) != "2002" || data["envo"] != "aptStrengthEvolution:12,aptEnergyEvolution:7" {
			t.Errorf("%s after a change: %v %v", kind, data["skill2"], data["envo"])
		}
		delete(changed.Property, "skill2")
		delete(changed.Property, "aptStrengthEvolution")
		delete(changed.Property, "aptEnergyEvolution")
		if err := pets.Save(context.Background(), changed); err != nil {
			t.Fatal(err)
		}
	}
}
