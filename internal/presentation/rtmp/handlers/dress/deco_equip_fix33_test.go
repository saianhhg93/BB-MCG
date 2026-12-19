// FIX_33 Bug 5 tests verifying equipDecoShow, equipOffDecoShow, hideDecoShow, and showDecoShow on Flash and H5.
package dress

import (
	"context"
	"testing"

	appdress "mcgame-server/internal/application/dress"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type decoEquipMemRepo struct {
	domainfeature.Repository
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *decoEquipMemRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	out := make([]*domainfeature.CharacterFeatureState, 0, len(r.states))
	for _, s := range r.states {
		out = append(out, s)
	}
	return out, nil
}
func (r *decoEquipMemRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.states[st.FeatureKey] = st
	return nil
}

func TestFIX33_DecoEquipShowLifecycleFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		repo := &decoEquipMemRepo{
			states: map[string]*domainfeature.CharacterFeatureState{
				domainfeature.FeatureDecoHole: {
					CharacterID: 10,
					FeatureKey:  domainfeature.FeatureDecoHole,
					State: map[string]interface{}{
						"positions": map[string]interface{}{
							"1": map[string]interface{}{
								"did":        0,
								"isShow":     0,
								"lvl":        1,
								"showLvl":    1,
								"activeFlag": `{"r":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],"s":{"101":1}}`,
							},
						},
					},
				},
			},
		}
		decoSvc := appdress.NewDecoHoleService(repo, nil, nil, nil)
		h := NewHandler(nil, nil, nil, nil, zap.NewNop())
		h.SetDecoHoleService(decoSvc)
		d := rtmp.NewRPCDispatcher(zap.NewNop())
		h.RegisterHandlers(d)

		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetCharacter("10")
		conn.SetSceneInfo(1, 10)

		for _, tc := range []struct {
			rpc  string
			args []interface{}
		}{
			{"equipDecoShow", []interface{}{float64(101), float64(1)}},
			{"hideDecoShow", []interface{}{float64(1)}},
			{"showDecoShow", []interface{}{float64(1)}},
			{"equipOffDecoShow", []interface{}{float64(101), float64(1)}},
		} {
			res, err := d.Dispatch(conn, tc.rpc, tc.args)
			if err != nil {
				t.Fatalf("ws=%v %s err=%v", ws, tc.rpc, err)
			}
			if _, ok := res.(map[string]interface{}); !ok {
				t.Fatalf("ws=%v %s expected decoInfo map, got %#v", ws, tc.rpc, res)
			}
		}
	}
}
