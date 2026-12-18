// Unit tests for FIX_22 GetMysTreBuffByKind and GetMysTreBuffSimpleData using st.MysBook and MystreTemplate.
package mysterytreasure

import (
	"context"
	"encoding/json"
	"testing"

	appmystre "mcgame-server/internal/application/mysterytreasure"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type stubMysFeatRepo struct {
	state map[string]interface{}
}

func (r *stubMysFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	if r.state == nil {
		return nil, nil
	}
	return []*domainfeature.CharacterFeatureState{{CharacterID: 7, FeatureKey: domainfeature.FeatureMysteryTreasure, State: r.state}}, nil
}
func (r *stubMysFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.state = st.State
	return nil
}
func (r *stubMysFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *stubMysFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *stubMysFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *stubMysFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *stubMysFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *stubMysFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestMysteryTreasure_BuffByKindAndSimpleData(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	b1, _ := json.Marshal(models.MystreTemplate{ID: 101, Kind: 1, PropType: 4, PropNum: 25, MysSil: 15})
	b2, _ := json.Marshal(models.MystreTemplate{ID: 102, Kind: 2, PropType: 58, PropNum: 12, MysSil: 30})
	_ = gd.GetCache().LoadTable(models.TableMystre, []json.RawMessage{b1, b2})

	featRepo := &stubMysFeatRepo{
		state: map[string]interface{}{
			"mysBook": map[string]interface{}{
				"1": map[string]interface{}{"101": 101},
				"2": map[string]interface{}{"102": 102},
			},
		},
	}
	mysSvc := appmystre.NewService(featRepo, zap.NewNop())
	h := NewHandler(mysSvc, nil, zap.NewNop())
	h.SetGameDataManager(gd)

	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "7", ConnID: 1}
	byKind, err := h.GetMysTreBuffByKind(ctx, []interface{}{float64(1)})
	if err != nil {
		t.Fatalf("GetMysTreBuffByKind failed: %v", err)
	}
	byKindMap := byKind.(map[string]interface{})
	entry := byKindMap["0"].(map[string]interface{})
	if entry["t"] != 4 || entry["propVal"] != float64(25) {
		t.Fatalf("unexpected GetMysTreBuffByKind output: %#v", byKindMap)
	}

	simple, err := h.GetMysTreBuffSimpleData(ctx, nil)
	if err != nil {
		t.Fatalf("GetMysTreBuffSimpleData failed: %v", err)
	}
	simpleMap := simple.(map[string]interface{})
	if simpleMap["attack"] != float64(25) || simpleMap["resiDizzy2"] != float64(12) {
		t.Fatalf("unexpected simple buff totals: %#v", simpleMap)
	}
}
