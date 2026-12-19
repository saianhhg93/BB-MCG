// FIX_35 RTMP handler tests for Pet Guard on Flash and H5: getPetGuardData, movePetToPetGuardSid, upGuardSid, and live stat pushes.
package pet

import (
	"context"
	"encoding/json"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix35MemPetRepo struct {
	pets map[int64]*domainpet.Pet
}

func (r *fix35MemPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	r.pets[p.ID] = p.Clone()
	return nil
}
func (r *fix35MemPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	if p, ok := r.pets[id]; ok {
		return p.Clone(), nil
	}
	return nil, pkgerrors.ErrNotFound
}
func (r *fix35MemPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	out := make([]*domainpet.Pet, 0)
	for _, p := range r.pets {
		if p.CharacterID == charID {
			out = append(out, p.Clone())
		}
	}
	return out, nil
}
func (r *fix35MemPetRepo) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (r *fix35MemPetRepo) Delete(_ context.Context, id int64) error {
	delete(r.pets, id)
	return nil
}
func (r *fix35MemPetRepo) Count(_ context.Context, charID int64) (int, error) {
	n := 0
	for _, p := range r.pets {
		if p.CharacterID == charID {
			n++
		}
	}
	return n, nil
}
func (r *fix35MemPetRepo) UpdateFollowState(context.Context, int64, bool) error { return nil }
func (r *fix35MemPetRepo) ClearFollowing(context.Context, int64) error         { return nil }

func TestFIX35_PetGuardHandlerFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		char := domainchar.NewCharacter(uuid.New(), "GuardHero", 1, 0)
		char.ID = 20
		char.Gold = 50000
		char.PetGuardOut = 500
		char.PetGuardIn = 500

		gd := gamedata.NewManager(nil, zap.NewNop())
		r1, _ := json.Marshal(models.PetGuardTemplate{ID: 1, Sid: 1, Lev: 1, Prop1: 6, PropVal1: 0, Prop2: 7, PropVal2: 0, Prop3: 59, PropVal3: 0, Prop4: 60, PropVal4: 0, Num: 120, Gold: 120})
		r2, _ := json.Marshal(models.PetGuardTemplate{ID: 2, Sid: 1, Lev: 2, Prop1: 6, PropVal1: 2990000, Prop2: 7, PropVal2: 2990000, Prop3: 59, PropVal3: 6, Prop4: 60, PropVal4: 6, Num: 120, Gold: 120})
		_ = gd.GetCache().LoadTable(models.TablePetGuard, []json.RawMessage{r1, r2})
		cre, _ := json.Marshal(models.CreatureTemplate{ID: 2001, Name: "Shiba", ClassIds: 10, UseLv: 50, GrowBase: 2.0})
		_ = gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{cre})

		p := &domainpet.Pet{
			ID: 501, CharacterID: 20, TemplateID: 2001, Name: "Shiba", Level: 60, GrowRate: 2.0, Life: 10000,
			Property:     map[string]interface{}{"state": 1},
			CreatureData: map[string]interface{}{"classIds": "10", "useLv": "50"},
		}
		petRepo := &fix35MemPetRepo{pets: map[int64]*domainpet.Pet{501: p}}
		charRepo := &petHBCharRepo{char: char}

		svc := apppet.NewService(petRepo, zap.NewNop())
		svc.SetCharacterRepository(charRepo)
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

		res, err := d.Dispatch(conn, "getPetGuardData", nil)
		if err != nil {
			t.Fatalf("ws=%v getPetGuardData err=%v", ws, err)
		}
		lv := res.(map[string]interface{})["lvData"].(map[string]interface{})
		if lv["0"] != 1 || lv["1"] != 1 {
			t.Fatalf("ws=%v expected 1-based lvData, got %+v", ws, lv)
		}
		if !tr.has("onUpdatePetGuardData") {
			t.Fatalf("ws=%v expected onUpdatePetGuardData push", ws)
		}

		if _, err := d.Dispatch(conn, "movePetToPetGuardSid", []interface{}{float64(501), float64(1)}); err != nil {
			t.Fatalf("ws=%v movePetToPetGuardSid err=%v", ws, err)
		}
		if _, err := d.Dispatch(conn, "upGuardSid", []interface{}{float64(1), float64(2)}); err != nil {
			t.Fatalf("ws=%v upGuardSid token err=%v", ws, err)
		}
		if char.PetGuardIn != 380 {
			t.Fatalf("ws=%v expected PetGuardIn=380 after token upgrade, got %d", ws, char.PetGuardIn)
		}
		if !tr.has("onMinusMoney") || !tr.has("onUPP") || !tr.has("onRefreshPetProp") {
			t.Fatalf("ws=%v expected onMinusMoney + onUPP + onRefreshPetProp, got %v", ws, tr.cmds)
		}

		if _, err := d.Dispatch(conn, "upGuardSid", []interface{}{float64(0), float64(1)}); err != nil {
			t.Fatalf("ws=%v upGuardSid gold err=%v", ws, err)
		}
		if char.Gold != 42500 {
			t.Fatalf("ws=%v expected Gold=42500 after outer lv1->2 gold upgrade (7500), got %d", ws, char.Gold)
		}
	}
}
