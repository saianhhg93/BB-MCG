// Unit tests verifying periodic walk report RPC handler (udcw), SceneChange gate fallback, and CanEnterWbMap auth.
package scene

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestUpdatePositionWalkUDCW(t *testing.T) {
	h, conn, _ := createTestSceneHandler(t, 3, 3)
	d := infrartmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)

	conn.SetCharacter("1")
	conn.SetSceneInfo(3, 1)

	res, err := d.Dispatch(conn, "udcw", []interface{}{float64(766), float64(1074), float64(766), float64(1074), float64(6)})
	if err != nil {
		t.Fatalf("Dispatch(udcw) unexpected error: %v", err)
	}
	if res != nil {
		t.Fatalf("Dispatch(udcw) expected nil result, got %#v", res)
	}

	char, err := h.charService.GetByID(context.Background(), 1)
	if err != nil || char == nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if char.PosX != 766 || char.PosY != 1074 || char.Direction != 6 {
		t.Fatalf("expected pos (766,1074,6), got (%d,%d,%d)", char.PosX, char.PosY, char.Direction)
	}
}

func TestSceneChangeFallbackGate757AndStringGateID(t *testing.T) {
	h, conn, _ := createTestSceneHandler(t, 3, 1)
	h.sceneManager = infrartmp.NewSceneManager()

	rawMap1 := mustJSON(t, models.MapTemplate{ID: 1, Name: "Xuất Vân Thôn", SafeX: 1000, SafeY: 1000, Width: 2000, Height: 1500})
	rawMap3 := mustJSON(t, models.MapTemplate{ID: 3, Name: "Vân Đài", SafeX: 1000, SafeY: 1000, Width: 2500, Height: 1800})
	if err := h.gameData.GetCache().LoadTable(models.TableMap, []json.RawMessage{rawMap1, rawMap3}); err != nil {
		t.Fatalf("load maps: %v", err)
	}
	rawGate757 := mustJSON(t, models.SceneitemInstanceTemplate{ID: 757, Name: "Xuất Vân Thôn", PosMapID: 3, From: 0, PosX: 53, PosY: 1094, Tid: 38})
	if err := h.gameData.GetCache().LoadTable(models.TableSceneitemInstance, []json.RawMessage{rawGate757}); err != nil {
		t.Fatalf("load sceneitem: %v", err)
	}

	d := infrartmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)
	conn.SetCharacter("1")
	conn.SetSceneInfo(3, 1)

	if res, err := d.Dispatch(conn, "sceneChange", []interface{}{float64(757)}); err != nil || res != nil {
		t.Fatalf("Dispatch(sceneChange, 757) failed: res=%v err=%v", res, err)
	}
	if mapID, _ := conn.GetSceneInfo(); mapID != 1 {
		t.Fatalf("expected connection scene map 1 after float64(757), got %d", mapID)
	}

	conn.SetSceneInfo(3, 1)
	if res, err := d.Dispatch(conn, "sceneChange", []interface{}{"757"}); err != nil || res != nil {
		t.Fatalf("Dispatch(sceneChange, '757') failed: res=%v err=%v", res, err)
	}
	if mapID, _ := conn.GetSceneInfo(); mapID != 1 {
		t.Fatalf("expected connection scene map 1 after '757', got %d", mapID)
	}
}

type wbMapTestCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *wbMapTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	c, ok := r.chars[id]
	if !ok {
		return nil, pkgerrors.ErrCharacterNotFound
	}
	return c, nil
}
func (r *wbMapTestCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *wbMapTestCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *wbMapTestCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *wbMapTestCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *wbMapTestCharRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (r *wbMapTestCharRepo) Delete(context.Context, int64) error                 { return nil }
func (r *wbMapTestCharRepo) ExistsByName(context.Context, string) (bool, error) {
	return false, nil
}
func (r *wbMapTestCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *wbMapTestCharRepo) UpdateStats(context.Context, int64, int, int, int) error {
	return nil
}

func TestCanEnterWbMap_IgnoresClientCharacterIDArg(t *testing.T) {
	h, conn, _ := createTestSceneHandler(t, 3, 1)
	h.charService = appchar.NewService(&wbMapTestCharRepo{
		chars: map[int64]*domainchar.Character{
			1: {ID: 1, Name: "Lowbie", Level: 10, MapID: 3},
			2: {ID: 2, Name: "HighLvl", Level: 80, MapID: 3},
		},
	}, zap.NewNop())

	conn.SetCharacter("1")
	res, err := h.CanEnterWbMap(&infrartmp.RPCContext{
		Connection:  conn,
		Context:     context.Background(),
		CharacterID: "1",
	}, []interface{}{float64(2)})
	if err != nil {
		t.Fatalf("CanEnterWbMap error: %v", err)
	}
	m, ok := res.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map response, got %T", res)
	}
	if canEnter, _ := m["canEnter"].(bool); canEnter {
		t.Fatalf("IDOR vulnerability: low-level ctx char 1 spoofed high-level arg 2")
	}

	resHigh, err := h.CanEnterWbMap(&infrartmp.RPCContext{
		Connection:  conn,
		Context:     context.Background(),
		CharacterID: "2",
	}, []interface{}{float64(1)})
	if err != nil {
		t.Fatalf("CanEnterWbMap char 2 error: %v", err)
	}
	mHigh := resHigh.(map[string]interface{})
	if canEnter, _ := mHigh["canEnter"].(bool); !canEnter {
		t.Fatalf("expected level 80 ctx char 2 to enter despite low-level arg 1, got %#v", mHigh)
	}
}
