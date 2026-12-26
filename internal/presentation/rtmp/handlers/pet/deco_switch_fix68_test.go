// FIX_68: changePetState moves the Hồn Khí bonuses with the battle state and pushes the new sheet of both pets.
package pet

import (
	"context"
	"reflect"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX68_SwitchingPetsMovesTheBonus(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			features := memrepo.NewStatFeatures()
			stats := appstatfeature.NewService(features, zap.NewNop())
			data := memrepo.DecoGameData(t)
			stats.SetGameDataManager(data)
			pet := func(id int64, state int) *domainpet.Pet {
				return &domainpet.Pet{ID: id, CharacterID: 20, Level: 50, GrowRate: 1, Life: 10000, CurrentHP: 100, Property: map[string]interface{}{"state": state}}
			}
			svc := apppet.NewService(memrepo.NewPets(pet(1, 1), pet(2, 3), pet(3, 3)), zap.NewNop())
			svc.SetGameDataManager(data)
			svc.SetFeatureBonusProvider(stats)
			bare, err := svc.GetPetDetail(ctx, 20, 1)
			if err != nil {
				t.Fatal(err)
			}
			hp, speed := bare.MaxHP, bare.Property["finalSpeed"].(int)
			if err := features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
				CharacterID: 20, FeatureKey: domainfeature.FeatureDecoHole,
				State: map[string]interface{}{"positions": map[string]interface{}{"2": map[string]interface{}{"hid": 104}}},
			}); err != nil {
				t.Fatal(err)
			}

			tr := &fix67Transport{}
			conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
			conn.SetProtocol(kind)
			conn.SetTransport(tr)
			conn.SetCharacter("20")
			d := rtmp.NewRPCDispatcher(zap.NewNop())
			NewHandler(svc, nil, zap.NewNop()).RegisterHandlers(d)
			change := func(petID, state float64, want map[int64]int) {
				t.Helper()
				tr.calls = nil
				if _, err := d.Dispatch(conn, "changePetState", []interface{}{petID, state}); err != nil {
					t.Fatal(err)
				}
				got := map[int64]int{}
				for _, call := range tr.find("onRefreshPetProp") {
					payload := call.args[0].(map[string]interface{})
					prop := payload["s"].(map[string]interface{})
					got[payload["id"].(int64)] = prop["finalHp"].(int) - hp
					if (prop["finalSpeed"].(int)-speed)*10 != prop["finalHp"].(int)-hp {
						t.Fatalf("speed %v does not follow HP %v", prop["finalSpeed"], prop["finalHp"])
					}
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("pushed HP bonuses %v, want %v", got, want)
				}
				updated := map[interface{}]bool{}
				for _, call := range tr.find("onUpdatePet") {
					if call.args[1] == "currentHp" {
						updated[call.args[0]] = true
					}
				}
				if len(updated) != len(want) {
					t.Fatalf("onUpdatePet currentHp for %v, want %v", updated, want)
				}
				for id, bonus := range want {
					p, err := svc.GetPetDetail(ctx, 20, id)
					if err != nil || p.MaxHP != hp+bonus {
						t.Fatalf("pet %d max HP %d, want %d (%v)", id, p.MaxHP, hp+bonus, err)
					}
				}
			}
			change(2, 1, map[int64]int{1: 0, 2: 7500})
			change(2, 3, map[int64]int{2: 0})
			change(1, 1, map[int64]int{1: 7500})
		})
	}
}
