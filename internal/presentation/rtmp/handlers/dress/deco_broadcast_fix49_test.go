// FIX_49 regression tests: every change of a Hồn Khí slot reaches the player and the others on the map with the whole
// decoInfo, on Flash and H5, and enhancing a worn one refreshes what they see.
package dress

import (
	"context"
	"fmt"
	"testing"

	appdress "mcgame-server/internal/application/dress"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type fix49Wire struct {
	kind  string
	calls []string
	last  map[string]interface{}
}

func (w *fix49Wire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	if payload, ok := args[0].(map[string]interface{}); ok && payload["decoInfo"] != nil {
		w.calls, w.last = append(w.calls, method), payload
	}
	return nil
}

func (w *fix49Wire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *fix49Wire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *fix49Wire) WriteError(context.Context, int64, error) error        { return nil }
func (w *fix49Wire) Kind() string                                          { return w.kind }
func (w *fix49Wire) Close() error                                          { return nil }

type fix49Holes struct{}

func (fix49Holes) GetDecoHole(id int) *models.DecoHoleTemplate {
	return &models.DecoHoleTemplate{ID: int64(id), Level: float64(id - 1), NextID: float64(id + 1)}
}

type fix49Chars struct{ char *domainchar.Character }

func (r fix49Chars) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r fix49Chars) Update(context.Context, *domainchar.Character) error { return nil }

func TestFix49_DecoChangesReachTheWholeMap(t *testing.T) {
	names := map[int]string{1: "Head", 2: "Light", 3: "Foot", 4: "Bottom"}
	for _, kind := range []string{"rtmp", "ws"} {
		for pos, name := range names {
			repo := &decoEquipMemRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
			h := NewHandler(nil, nil, nil, rtmp.NewSceneManager(), zap.NewNop())
			h.SetDecoHoleService(appdress.NewDecoHoleService(repo, fix49Chars{&domainchar.Character{ID: 10}}, fix49Holes{}, zap.NewNop()))
			dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
			h.RegisterHandlers(dispatcher)

			self, other := &fix49Wire{kind: kind}, &fix49Wire{kind: kind}
			join := func(id uint32, charID int64, wire *fix49Wire) *rtmp.Connection {
				conn := rtmp.NewConnection(id, nil, nil, zap.NewNop())
				conn.SetProtocol(kind)
				conn.SetTransport(wire)
				conn.SetCharacter(fmt.Sprint(charID))
				conn.SetSceneInfo(1, charID)
				h.sceneManager.AddToScene(conn.GetChannelID(), 1, conn)
				return conn
			}
			conn := join(1, 10, self)
			join(2, 11, other)

			slot, show := float64(pos), float64(9)
			steps := []struct {
				rpc    string
				args   []interface{}
				want   string
				did    string
				isShow string
			}{
				{"activeDecoShow", []interface{}{show, slot}, "On", "9", "1"},
				{"hideDecoShow", []interface{}{slot}, "Off", "9", "0"},
				{"showDecoShow", []interface{}{slot}, "On", "9", "1"},
				{"addDecoHoleLevel", []interface{}{slot}, "On", "9", "1"},
				{"addDecoHoleLevelTenTimes", []interface{}{slot}, "On", "9", "1"},
				{"changeShowLvl", []interface{}{float64(1), slot}, "On", "9", "1"},
				{"equipOffDecoShow", []interface{}{show, slot}, "Off", "0", "1"},
				{"equipDecoShow", []interface{}{show, slot}, "On", "9", "1"},
			}
			for index, step := range steps {
				if _, err := dispatcher.Dispatch(conn, step.rpc, step.args); err != nil {
					t.Fatalf("%s %s: %v", kind, step.rpc, err)
				}
				for who, wire := range map[string]*fix49Wire{"player": self, "neighbour": other} {
					if len(wire.calls) != index+1 || wire.calls[index] != "onDeco"+name+step.want {
						t.Fatalf("%s %s: %s got %v", kind, step.rpc, who, wire.calls)
					}
					info := wire.last["decoInfo"].(map[string]interface{})
					row := info[fmt.Sprint(pos)].(map[string]interface{})
					if len(info) != 4 || row["did"] != step.did || row["isShow"] != step.isShow || row["showLvl"] != "1" || wire.last["cid"] != float64(10) {
						t.Fatalf("%s %s: %s got slot %v of %v", kind, step.rpc, who, row, wire.last["cid"])
					}
				}
			}
			if _, err := dispatcher.Dispatch(conn, "equipOffDecoShow", []interface{}{float64(8), slot}); err != nil || len(other.calls) != len(steps) {
				t.Fatalf("%s: taking off a decoration that is not worn told the map %v (err %v)", kind, other.calls, err)
			}
		}
	}
}
