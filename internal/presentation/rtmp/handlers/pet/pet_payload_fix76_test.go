// FIX_76 on Flash and H5: the pet list of the panel and the onUpdatePet pushes carry stats, life, loyalty and skills.
package pet

import (
	"context"
	"fmt"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix76Wire struct {
	kind string
	sent [][]interface{}
}

func (w *fix76Wire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.sent = append(w.sent, append([]interface{}{method}, args...))
	return nil
}
func (w *fix76Wire) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return w.WriteCommand(ctx, m, a)
}
func (w *fix76Wire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *fix76Wire) WriteError(context.Context, int64, error) error        { return nil }
func (w *fix76Wire) Kind() string                                          { return w.kind }
func (w *fix76Wire) Close() error                                          { return nil }

func TestFIX76_PetListAndPushesOnBothClients(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		pets := memrepo.NewPets(&domainpet.Pet{
			ID: 10, CharacterID: 1, TemplateID: 2246, Name: "Võ Sĩ Shiba", Level: 60, GrowRate: 2.2, Life: 4321, AttrPoints: 17,
			AptStrength: 1500, AptAgility: 3600, AptStamina: 4000, AptIntelligence: 4800, AptEnergy: 3000, AptStrengthEx: 9,
			Property:     map[string]interface{}{"skill1": 2001, "state": int(domainpet.PetStateBattle)},
			CreatureData: map[string]interface{}{"id": 2246, "classId": 2, "qLevel": 3},
		})
		h := NewHandler(apppet.NewService(pets, zap.NewNop()), nil, zap.NewNop())
		wire := &fix76Wire{kind: kind}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		conn.SetProtocol(kind)
		conn.SetTransport(wire)
		conn.SetCharacter("1")
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, Connection: conn, CharacterID: "1"}
		answer, err := h.InitViewPetMngP(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		entry := answer.(map[string]interface{})["10"].(map[string]interface{})
		data := entry["data"].(map[string]interface{})
		for key, want := range map[string]string{"close": "100", "life": "4321", "skill1": "2001", "skill2": "0", "aptEnergy": "3000", "attLastPoint": "17", "petName": "Võ Sĩ Shiba"} {
			if fmt.Sprint(data[key]) != want {
				t.Errorf("%s: %s = %v, want %s", kind, key, data[key], want)
			}
		}
		property := data["property"].(map[string]interface{})
		for _, name := range []string{"Strength", "Agility", "Stamina", "Intelligence", "Energy"} {
			if fmt.Sprint(data["att"+name]) == "0" || data["att"+name] == nil || property["final"+name] == nil {
				t.Errorf("%s: %s = %v / %v", kind, name, data["att"+name], property["final"+name])
			}
		}

		wire.sent = nil
		pet, _ := pets.FindByID(context.Background(), 10)
		sendPetAttributeRefresh(ctx, pet)
		seen := map[string]string{}
		refreshed := false
		for _, push := range wire.sent {
			switch push[0] {
			case "onUpdatePet":
				seen[fmt.Sprint(push[2])] = fmt.Sprint(push[3])
			case "onRefreshPetProp":
				refreshed = push[1].(map[string]interface{})["s"] != nil
			}
		}
		if seen["attLastPoint"] != "17" || seen["aptStrengthEx"] != "9" || !refreshed {
			t.Errorf("%s: pushes %v, prop %v", kind, seen, refreshed)
		}
	}
}
